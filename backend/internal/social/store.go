package social

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

type Store struct{}

func NewStore() *Store { return &Store{} }

// BySubject reads only links visible in the transaction's organization. An
// unknown subject and another organization's link have the same result.
// It never provisions a user or falls back to matching an email (ADR-030).
func (s *Store) BySubject(ctx context.Context, tx *postgres.Tx, provider Provider, subject string) (Identity, error) {
	if !provider.Valid() {
		return Identity{}, ErrInvalidProvider
	}
	if !validSubject(subject) {
		return Identity{}, ErrInvalidSubject
	}

	var identity Identity
	err := tx.QueryRow(ctx, `
		SELECT id, user_id, provider, provider_subject, linked_at
		FROM user_identities WHERE provider = $1 AND provider_subject = $2`,
		string(provider), subject).Scan(&identity.ID, &identity.UserID,
		&identity.Provider, &identity.Subject, &identity.LinkedAt)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return Identity{}, ErrNotFound
	case err != nil:
		return Identity{}, fmt.Errorf("social: reading identity: %w", err)
	}
	return identity, nil
}

// ListForUser returns the provider identities linked to userID. The caller
// must already have an authenticated, tenant-scoped transaction; the database
// RLS policy is the second boundary that prevents cross-organization reads.
func (s *Store) ListForUser(ctx context.Context, tx *postgres.Tx, userID string) ([]Identity, error) {
	if userID == "" {
		return nil, ErrNotFound
	}
	rows, err := tx.Query(ctx, `
		SELECT id, user_id, provider, provider_subject, linked_at
		FROM user_identities WHERE user_id = $1 ORDER BY linked_at, id`, userID)
	if err != nil {
		return nil, fmt.Errorf("social: listing identities: %w", err)
	}
	defer rows.Close()

	identities := make([]Identity, 0)
	for rows.Next() {
		var identity Identity
		if err := rows.Scan(&identity.ID, &identity.UserID, &identity.Provider,
			&identity.Subject, &identity.LinkedAt); err != nil {
			return nil, fmt.Errorf("social: scanning identity: %w", err)
		}
		identities = append(identities, identity)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("social: listing identities: %w", err)
	}
	return identities, nil
}

// Link binds a verified provider subject to the authenticated user. Linking
// is idempotent for the same (user, provider, subject), returns
// ErrIdentityOwned when the subject belongs to another user (including across
// tenants via RLS) or the user already holds a different subject for that
// provider, and reports whether a new row was created.
func (s *Store) Link(ctx context.Context, tx *postgres.Tx, userID string, provider Provider, subject string) (Identity, bool, error) {
	if userID == "" {
		return Identity{}, false, ErrNotFound
	}
	if !provider.Valid() {
		return Identity{}, false, ErrInvalidProvider
	}
	if !validSubject(subject) {
		return Identity{}, false, ErrInvalidSubject
	}

	// Lock the target user row first so concurrent links for the same
	// (user_id, provider) serialize cleanly under READ COMMITTED.
	var locked int
	if err := tx.QueryRow(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&locked); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Identity{}, false, ErrNotFound
		}
		return Identity{}, false, fmt.Errorf("social: locking user for link: %w", err)
	}

	// Enforce at most one linked subject per (user, provider) while keeping
	// retries for the exact same subject idempotent.
	var existing Identity
	var existingProvider string
	err := tx.QueryRow(ctx, `
		SELECT id, user_id, provider, provider_subject, linked_at
		  FROM user_identities
		 WHERE user_id = $1 AND provider = $2
		 ORDER BY linked_at ASC
		 LIMIT 1`, userID, string(provider)).Scan(
		&existing.ID, &existing.UserID, &existingProvider, &existing.Subject, &existing.LinkedAt)
	switch {
	case err == nil:
		existing.Provider = Provider(existingProvider)
		if existing.Subject == subject {
			return existing, false, nil
		}
		return Identity{}, false, ErrIdentityOwned
	case !errors.Is(err, sql.ErrNoRows):
		return Identity{}, false, fmt.Errorf("social: checking existing provider link: %w", err)
	}

	var identity Identity
	var insertedProvider string
	err = tx.QueryRow(ctx, `
		INSERT INTO user_identities (user_id, provider, provider_subject)
		VALUES ($1, $2, $3)
		ON CONFLICT (provider, provider_subject) DO NOTHING
		RETURNING id, user_id, provider, provider_subject, linked_at`,
		userID, string(provider), subject).Scan(&identity.ID, &identity.UserID,
		&insertedProvider, &identity.Subject, &identity.LinkedAt)
	if err == nil {
		identity.Provider = Provider(insertedProvider)
		return identity, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Identity{}, false, fmt.Errorf("social: linking identity: %w", err)
	}

	// ON CONFLICT fired without returning a row. Reading via BySubject distinguishes
	// a same-user idempotent race from a subject owned by another user; when RLS
	// hides a cross-tenant owner, BySubject returns ErrNotFound, which still means
	// another account holds (provider, subject) -> ErrIdentityOwned without disclosure.
	identity, err = s.BySubject(ctx, tx, provider, subject)
	if err == nil {
		if identity.UserID == userID {
			return identity, false, nil
		}
		return Identity{}, false, ErrIdentityOwned
	}
	if errors.Is(err, ErrNotFound) {
		return Identity{}, false, ErrIdentityOwned
	}
	return Identity{}, false, err
}

// Unlink removes one provider identity by row ID for the authenticated user.
func (s *Store) Unlink(ctx context.Context, tx *postgres.Tx, userID, identityID string) error {
	if userID == "" || identityID == "" {
		return ErrNotFound
	}
	if err := lockUserRow(ctx, tx, userID); err != nil {
		return err
	}
	target, err := s.identityByID(ctx, tx, userID, identityID)
	if err != nil {
		return err
	}
	_, err = s.unlinkLocked(ctx, tx, userID, target)
	return err
}

// UnlinkByProvider removes the authenticated user's identity for provider.
func (s *Store) UnlinkByProvider(ctx context.Context, tx *postgres.Tx, userID string, provider Provider) (Identity, error) {
	if userID == "" {
		return Identity{}, ErrNotFound
	}
	if !provider.Valid() {
		return Identity{}, ErrInvalidProvider
	}
	if err := lockUserRow(ctx, tx, userID); err != nil {
		return Identity{}, err
	}
	target, err := s.identityByProvider(ctx, tx, userID, provider)
	if err != nil {
		return Identity{}, err
	}
	return s.unlinkLocked(ctx, tx, userID, target)
}

func lockUserRow(ctx context.Context, tx *postgres.Tx, userID string) error {
	var locked int
	if err := tx.QueryRow(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&locked); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("social: locking user: %w", err)
	}
	return nil
}

func (s *Store) identityByID(ctx context.Context, tx *postgres.Tx, userID, identityID string) (Identity, error) {
	return s.scanSingleIdentity(ctx, tx, `
		SELECT id, user_id, provider, provider_subject, linked_at
		  FROM user_identities
		 WHERE id = $1 AND user_id = $2`, identityID, userID)
}

func (s *Store) identityByProvider(ctx context.Context, tx *postgres.Tx, userID string, provider Provider) (Identity, error) {
	return s.scanSingleIdentity(ctx, tx, `
		SELECT id, user_id, provider, provider_subject, linked_at
		  FROM user_identities
		 WHERE user_id = $1 AND provider = $2
		 ORDER BY linked_at ASC
		 LIMIT 1`, userID, string(provider))
}

func (s *Store) scanSingleIdentity(ctx context.Context, tx *postgres.Tx, query string, args ...any) (Identity, error) {
	var identity Identity
	var provider string
	if err := tx.QueryRow(ctx, query, args...).Scan(
		&identity.ID, &identity.UserID, &provider, &identity.Subject, &identity.LinkedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Identity{}, ErrNotFound
		}
		return Identity{}, fmt.Errorf("social: reading identity: %w", err)
	}
	identity.Provider = Provider(provider)
	return identity, nil
}

// unlinkLocked checks remaining primary sign-in methods in a separate statement
// after the user row lock is held, so PostgreSQL READ COMMITTED acquires a
// fresh snapshot that observes concurrent unlinks or password clears. Passkeys
// are MFA and do not count as a primary sign-in method.
func (s *Store) unlinkLocked(ctx context.Context, tx *postgres.Tx, userID string, target Identity) (Identity, error) {
	var alternative bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM users WHERE id = $1 AND password_hash IS NOT NULL
		) OR EXISTS (
			SELECT 1 FROM user_identities WHERE user_id = $1 AND id <> $2
		)`, userID, target.ID).Scan(&alternative); err != nil {
		return Identity{}, fmt.Errorf("social: checking alternate sign-in methods: %w", err)
	}
	if !alternative {
		return Identity{}, ErrLastIdentity
	}

	var deleted Identity
	var provider string
	if err := tx.QueryRow(ctx, `
		DELETE FROM user_identities
		 WHERE id = $1 AND user_id = $2
		 RETURNING id, user_id, provider, provider_subject, linked_at`,
		target.ID, userID).Scan(
		&deleted.ID, &deleted.UserID, &provider, &deleted.Subject, &deleted.LinkedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Identity{}, ErrNotFound
		}
		return Identity{}, fmt.Errorf("social: unlinking identity: %w", err)
	}
	deleted.Provider = Provider(provider)
	return deleted, nil
}
