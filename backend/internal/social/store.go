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
// is idempotent for the same user, but a subject already owned by another user
// is refused explicitly so an email collision cannot become an account merge.
func (s *Store) Link(ctx context.Context, tx *postgres.Tx, userID string, provider Provider, subject string) (Identity, error) {
	if userID == "" {
		return Identity{}, ErrNotFound
	}
	if !provider.Valid() {
		return Identity{}, ErrInvalidProvider
	}
	if !validSubject(subject) {
		return Identity{}, ErrInvalidSubject
	}

	var identity Identity
	err := tx.QueryRow(ctx, `
		INSERT INTO user_identities (user_id, provider, provider_subject)
		VALUES ($1, $2, $3)
		ON CONFLICT (provider, provider_subject) DO NOTHING
		RETURNING id, user_id, provider, provider_subject, linked_at`,
		userID, string(provider), subject).Scan(&identity.ID, &identity.UserID,
		&identity.Provider, &identity.Subject, &identity.LinkedAt)
	if err == nil {
		return identity, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Identity{}, fmt.Errorf("social: linking identity: %w", err)
	}

	// The conflict path is deliberately read back instead of returning a
	// generic unique-constraint error. This lets the authenticated linking flow
	// distinguish an idempotent retry from a subject owned by another account.
	identity, err = s.BySubject(ctx, tx, provider, subject)
	if err != nil {
		return Identity{}, err
	}
	if identity.UserID != userID {
		return Identity{}, ErrIdentityOwned
	}
	return identity, nil
}

// Unlink removes one provider identity for the authenticated user. The user
// row is locked before counting alternatives, so two concurrent unlink
// requests cannot both remove the final sign-in method.
func (s *Store) Unlink(ctx context.Context, tx *postgres.Tx, userID, identityID string) error {
	if userID == "" || identityID == "" {
		return ErrNotFound
	}

	var exists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM user_identities WHERE id = $1 AND user_id = $2)
		`, identityID, userID).Scan(&exists); err != nil {
		return fmt.Errorf("social: checking identity: %w", err)
	}
	if !exists {
		return ErrNotFound
	}

	// Lock the account before checking alternatives. A password or an active
	// WebAuthn factor is a separate sign-in method; TOTP is MFA and does not
	// count as a primary method by itself.
	var alternative bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM users WHERE id = $1 AND password_hash IS NOT NULL
		) OR EXISTS (
			SELECT 1 FROM user_identities WHERE user_id = $1 AND id <> $2
		) OR EXISTS (
			SELECT 1 FROM user_mfa_factors
			 WHERE user_id = $1 AND type = 'webauthn' AND status = 'active'
		)
		FROM users WHERE id = $1 FOR UPDATE`, userID, identityID).Scan(&alternative); err != nil {
		return fmt.Errorf("social: checking alternate sign-in methods: %w", err)
	}
	if !alternative {
		return ErrLastIdentity
	}

	var deleted string
	if err := tx.QueryRow(ctx, `
		DELETE FROM user_identities WHERE id = $1 AND user_id = $2 RETURNING id`,
		identityID, userID).Scan(&deleted); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("social: unlinking identity: %w", err)
	}
	return nil
}
