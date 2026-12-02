//go:build integration

package social

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
	"github.com/zed378/zed-auth/backend/internal/user"
)

func TestStoreLinkIdempotentAndConflictWithoutDisclosure(t *testing.T) {
	f := identitySetup(t)
	store := NewStore()

	var first Identity
	var created bool
	if err := f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
		var err error
		first, created, err = store.Link(context.Background(), tx, f.userA, Google, "sub-1")
		return err
	}); err != nil || !created {
		t.Fatalf("initial link: created=%v err=%v", created, err)
	}

	// Idempotent retry for same user, provider, and subject.
	var retry Identity
	if err := f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
		var err error
		retry, created, err = store.Link(context.Background(), tx, f.userA, Google, "sub-1")
		return err
	}); err != nil || created || retry.ID != first.ID {
		t.Fatalf("idempotent retry: created=%v id=%q want=%q err=%v", created, retry.ID, first.ID, err)
	}

	// Same user trying to bind a different subject for the same provider is refused.
	err := f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
		_, _, err := store.Link(context.Background(), tx, f.userA, Google, "sub-2")
		return err
	})
	if !errors.Is(err, ErrIdentityOwned) {
		t.Fatalf("second subject for same provider: got %v, want ErrIdentityOwned", err)
	}

	// Another user in the same tenant cannot claim sub-1.
	colleague := f.factory.User(f.orgA)
	err = f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
		_, _, err := store.Link(context.Background(), tx, colleague, Google, "sub-1")
		return err
	})
	if !errors.Is(err, ErrIdentityOwned) {
		t.Fatalf("same-tenant collision: got %v, want ErrIdentityOwned", err)
	}

	// Another user in another tenant cannot claim sub-1; RLS hides the owner
	// while Store.Link still reports ErrIdentityOwned rather than ErrNotFound.
	err = f.db.WithTenant(context.Background(), f.orgB, func(tx *postgres.Tx) error {
		_, _, err := store.Link(context.Background(), tx, f.userB, Google, "sub-1")
		return err
	})
	if !errors.Is(err, ErrIdentityOwned) {
		t.Fatalf("cross-tenant collision: got %v, want ErrIdentityOwned", err)
	}
}

func TestStoreUnlinkDoesNotCountPasskeyAsPrimaryMethod(t *testing.T) {
	f := identitySetup(t)
	store := NewStore()

	// Clear password so userA has no local password.
	if _, err := f.owner.Exec(`UPDATE users SET password_hash = NULL WHERE id = $1`, f.userA); err != nil {
		t.Fatal(err)
	}
	id := f.link(t, f.orgA, f.userA, Google, "only-primary")

	// Insert an active WebAuthn passkey for userA.
	if _, err := f.owner.Exec(`
		INSERT INTO user_mfa_factors (user_id, org_id, type, status, credential_id, public_key, sign_count)
		VALUES ($1, $2, 'webauthn', 'active', 'cred-1', 'pub-1', 0)`,
		f.userA, f.orgA); err != nil {
		t.Fatal(err)
	}

	// Passkeys are NOT primary sign-in methods, so unlinking the only social identity
	// must be refused with ErrLastIdentity.
	err := f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
		_, err := store.UnlinkByProvider(context.Background(), tx, f.userA, Google)
		return err
	})
	if !errors.Is(err, ErrLastIdentity) {
		t.Fatalf("unlink with only passkey remaining: got %v, want ErrLastIdentity", err)
	}
	if err := f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
		return store.Unlink(context.Background(), tx, f.userA, id)
	}); !errors.Is(err, ErrLastIdentity) {
		t.Fatalf("Unlink by id with only passkey remaining: got %v, want ErrLastIdentity", err)
	}

	// Linking another social identity allows unlinking Google.
	f.link(t, f.orgA, f.userA, GitHub, "second-primary")
	deleted, err := func() (Identity, error) {
		var out Identity
		err := f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
			var err error
			out, err = store.UnlinkByProvider(context.Background(), tx, f.userA, Google)
			return err
		})
		return out, err
	}()
	if err != nil || deleted.ID != id || deleted.Provider != Google {
		t.Fatalf("unlink with second provider: deleted=%+v err=%v", deleted, err)
	}

	// Now GitHub is the sole primary method again and cannot be unlinked even with the passkey.
	err = f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
		_, err := store.UnlinkByProvider(context.Background(), tx, f.userA, GitHub)
		return err
	})
	if !errors.Is(err, ErrLastIdentity) {
		t.Fatalf("unlink last provider after passkey check: got %v, want ErrLastIdentity", err)
	}
}

// This test proves the two-statement lock-then-check guard serializes under
// PostgreSQL READ COMMITTED. Against the single-statement `SELECT EXISTS(...)
// FROM users ... FOR UPDATE` version, TX2 takes its snapshot BEFORE waiting on
// the users lock and its `EXISTS (SELECT 1 FROM user_identities ...)` subquery
// still sees TX1's already-deleted row after TX1 commits, allowing BOTH
// providers to be unlinked and leaving a passwordless user locked out.
func TestStoreUnlinkTwoStatementGuardPreventsReadCommittedDoubleUnlink(t *testing.T) {
	f := identitySetup(t)
	store := NewStore()

	if _, err := f.owner.Exec(`UPDATE users SET password_hash = NULL WHERE id = $1`, f.userA); err != nil {
		t.Fatal(err)
	}
	f.link(t, f.orgA, f.userA, Google, "race-google")
	f.link(t, f.orgA, f.userA, GitHub, "race-github")

	tx1Locked := make(chan struct{})
	tx2Blocked := make(chan struct{})
	tx1ErrCh := make(chan error, 1)
	tx2ErrCh := make(chan error, 1)

	var wg sync.WaitGroup
	wg.Add(2)

	// TX1 holds the users row lock, deletes GitHub, waits until TX2 is actively
	// blocked on the lock in Postgres, then commits.
	go func() {
		defer wg.Done()
		tx1ErrCh <- f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
			var locked int
			if err := tx.QueryRow(context.Background(), `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, f.userA).Scan(&locked); err != nil {
				return err
			}
			if _, err := store.UnlinkByProvider(context.Background(), tx, f.userA, GitHub); err != nil {
				return err
			}
			close(tx1Locked)
			<-tx2Blocked
			return nil
		})
	}()

	// Wait until TX1 holds the row lock, then launch TX2 and wait until Postgres
	// reports TX2 is blocked on a lock before releasing TX1 to commit.
	<-tx1Locked
	go func() {
		defer wg.Done()
		tx2ErrCh <- f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
			_, err := store.UnlinkByProvider(context.Background(), tx, f.userA, Google)
			return err
		})
	}()

	waitForLockWait(t, f.owner)
	close(tx2Blocked)
	wg.Wait()

	if err := <-tx1ErrCh; err != nil {
		t.Fatalf("tx1 failed: %v", err)
	}
	tx2Err := <-tx2ErrCh
	if !errors.Is(tx2Err, ErrLastIdentity) {
		t.Fatalf("tx2 unlinked the final identity under READ COMMITTED race: got %v, want ErrLastIdentity", tx2Err)
	}

	var remaining int
	if err := f.owner.QueryRow(`SELECT count(*) FROM user_identities WHERE user_id = $1`, f.userA).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 1 {
		t.Fatalf("user left with %d identities, want 1", remaining)
	}
}

// Same READ COMMITTED interleaving with user.Store.ClearPassword: TX1 clears the
// password while TX2 waits to unlink the only social identity. Because TX2 locks
// the user row in statement 1 and checks password_hash in statement 2, TX2
// observes the cleared password and refuses with ErrLastIdentity.
func TestStoreUnlinkSerializesWithConcurrentClearPassword(t *testing.T) {
	f := identitySetup(t)
	store := NewStore()
	users := user.NewStore()

	if _, err := f.owner.Exec(`UPDATE users SET password_hash = 'stored-hash' WHERE id = $1`, f.userA); err != nil {
		t.Fatal(err)
	}
	f.link(t, f.orgA, f.userA, Google, "only-social")

	tx1Locked := make(chan struct{})
	tx2Blocked := make(chan struct{})
	tx1ErrCh := make(chan error, 1)
	tx2ErrCh := make(chan error, 1)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		tx1ErrCh <- f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
			if err := users.ClearPassword(context.Background(), tx, f.userA); err != nil {
				return err
			}
			close(tx1Locked)
			<-tx2Blocked
			return nil
		})
	}()

	<-tx1Locked
	go func() {
		defer wg.Done()
		tx2ErrCh <- f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
			_, err := store.UnlinkByProvider(context.Background(), tx, f.userA, Google)
			return err
		})
	}()

	waitForLockWait(t, f.owner)
	close(tx2Blocked)
	wg.Wait()

	if err := <-tx1ErrCh; err != nil {
		t.Fatalf("ClearPassword tx failed: %v", err)
	}
	if err := <-tx2ErrCh; !errors.Is(err, ErrLastIdentity) {
		t.Fatalf("concurrent unlink succeeded after password cleared: got %v, want ErrLastIdentity", err)
	}

	var remaining int
	if err := f.owner.QueryRow(`SELECT count(*) FROM user_identities WHERE user_id = $1`, f.userA).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 1 {
		t.Fatalf("user lost final social identity after ClearPassword: remaining=%d", remaining)
	}
}

func waitForLockWait(t *testing.T, owner *sql.DB) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		var waiting int
		err := owner.QueryRow(`
			SELECT count(*) FROM pg_stat_activity
			 WHERE usename = 'auth_app' AND wait_event_type = 'Lock'`).Scan(&waiting)
		if err == nil && waiting > 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("timed out waiting for concurrent transaction to block on user row lock")
}
