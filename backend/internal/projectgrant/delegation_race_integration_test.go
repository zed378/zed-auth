//go:build integration

package projectgrant

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/lib/pq"

	"github.com/zed378/zed-auth/backend/internal/grantsql"
	"github.com/zed378/zed-auth/backend/internal/management"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

func (f *fixture) raceTransactions(t *testing.T, holderOrg, waiterOrg string,
	hold func(context.Context, *postgres.Tx, func() error) error,
	wait func(context.Context, *postgres.Tx) error,
) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	done := make(chan error, 1)
	var started bool
	err := f.db.WithTenant(ctx, holderOrg, func(tx *postgres.Tx) error {
		return hold(ctx, tx, func() error {
			started = true
			pid := make(chan int, 1)
			go func() {
				done <- f.db.WithTenant(ctx, waiterOrg, func(tx *postgres.Tx) error {
					var id int
					if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&id); err != nil {
						return err
					}
					pid <- id
					return wait(ctx, tx)
				})
			}()
			var waiter int
			tick := time.NewTicker(10 * time.Millisecond)
			defer tick.Stop()
			for {
				select {
				case waiter = <-pid:
				case err := <-done:
					started = false
					return fmt.Errorf("second transaction finished without waiting: %v", err)
				case <-ctx.Done():
					return ctx.Err()
				case <-tick.C:
					if waiter == 0 {
						continue
					}
				}
				var blocked bool
				if err := tx.QueryRow(ctx, `SELECT EXISTS (
					SELECT FROM pg_locks WHERE pid = $1 AND NOT granted AND pg_backend_pid() = ANY(pg_blocking_pids(pid))
				)`, waiter).Scan(&blocked); err != nil {
					return fmt.Errorf("checking lock wait: %w", err)
				}
				if blocked {
					return nil
				}
			}
		})
	})
	if err != nil {
		cancel()
		if started {
			<-done
		}
		t.Fatalf("holding transaction: %v", err)
	}
	if !started {
		t.Fatal("holding transaction did not start the waiter")
	}
	return <-done
}

func TestDelegationRaceRevocation(t *testing.T) {
	for _, op := range []string{"assign", "replace"} {
		for _, first := range []string{"revoke", "write"} {
			t.Run(op+"/"+first+"-first", func(t *testing.T) {
				f := setup(t)
				store := NewStore()
				id := f.activeGrant(t, "cashier", "manager")
				user := f.factory.User(f.orgB, "staff@bravo.test")
				var want []string
				if op == "replace" {
					want = []string{"cashier"}
					if w := f.assign(t, "admin-b", f.orgB, id, user, want...); w.Code != http.StatusCreated {
						t.Fatalf("initial assignment: %d %s", w.Code, w.Body.String())
					}
				}
				revoke := func(ctx context.Context, tx *postgres.Tx) error {
					_, _, err := store.Revoke(ctx, tx, f.orgA, f.projectA, id, time.Now())
					return err
				}
				keys := []string{"manager"}
				write := func(ctx context.Context, tx *postgres.Tx, startRevocation func() error) error {
					g, err := store.Received(ctx, tx, f.orgB, id)
					if err != nil {
						return err
					}
					// Prove the read itself holds the lock before any trigger can acquire it.
					if startRevocation != nil {
						if err := startRevocation(); err != nil {
							return err
						}
					}
					if err := requireAssignable(g, keys); err != nil {
						return err
					}
					if op == "replace" {
						_, _, err = store.ReplaceDelegated(ctx, tx, id, user, keys)
					} else {
						_, _, err = store.AssignDelegated(ctx, tx, g, user, keys)
					}
					return err
				}
				if first == "revoke" {
					err := f.raceTransactions(t, f.orgA, f.orgB, func(ctx context.Context, tx *postgres.Tx, start func() error) error {
						if err := revoke(ctx, tx); err != nil {
							return err
						}
						return start()
					}, func(ctx context.Context, tx *postgres.Tx) error { return write(ctx, tx, nil) })
					if !errors.Is(err, ErrRevoked) {
						t.Fatalf("write after revocation: got %v, want ErrRevoked", err)
					}
				} else {
					if err := f.raceTransactions(t, f.orgB, f.orgA, write, revoke); err != nil {
						t.Fatalf("revocation after write: %v", err)
					}
					want = keys
				}
				if want == nil {
					if n := f.count(t, `SELECT count(*) FROM user_grants WHERE user_id = $1`, user); n != 0 {
						t.Fatalf("refused assignment left %d rows", n)
					}
				} else {
					var stored []string
					f.factory.QueryRow(pq.Array(&stored), `SELECT role_keys FROM user_grants WHERE user_id = $1 AND project_grant_id = $2`, user, id)
					if !slices.Equal(stored, want) {
						t.Fatalf("stored roles %v, want %v", stored, want)
					}
				}
				ctx := t.Context()
				var effective []string
				err := f.db.WithTenant(ctx, f.orgA, func(tx *postgres.Tx) error {
					return tx.QueryRow(ctx, `SELECT coalesce((`+grantsql.EffectiveRoleKeys+`), '{}')`, user, f.projectA).Scan(pq.Array(&effective))
				})
				if err != nil || len(effective) != 0 {
					t.Fatalf("effective roles after revocation: %v, err %v", effective, err)
				}
			})
		}
	}
}

func TestDelegationRaceActiveGrantCreates(t *testing.T) {
	f := setup(t)
	create := func(ctx context.Context, tx *postgres.Tx) error {
		_, err := NewStore().Create(ctx, tx, f.orgA, f.projectA, f.orgB, []string{"cashier"})
		return err
	}
	err := f.raceTransactions(t, f.orgA, f.orgA, func(ctx context.Context, tx *postgres.Tx, start func() error) error {
		if err := create(ctx, tx); err != nil {
			return err
		}
		return start()
	}, create)
	var fault management.Fault
	if !errors.As(err, &fault) || fault.Class != management.Conflict {
		t.Fatalf("second create: got %T %v, want management.Conflict", err, err)
	}
	if n := f.count(t, `SELECT count(*) FROM project_grants WHERE project_id = $1 AND granted_org_id = $2 AND status = 'active'`, f.projectA, f.orgB); n != 1 {
		t.Fatalf("got %d active grants, want one", n)
	}
}
