//go:build integration

package webhook

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zed378/zed-auth/backend/internal/config"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
	"github.com/zed378/zed-auth/backend/internal/testsupport"
	"github.com/zed378/zed-auth/backend/migrations"
)

func TestMain(m *testing.M) { os.Exit(testsupport.StartForPackage(m)) }

type schemaFixture struct {
	db    *postgres.DB
	owner *sql.DB
	orgA  string
	orgB  string
}

func schemaSetup(t *testing.T) *schemaFixture {
	t.Helper()
	stack := testsupport.Start(t)
	testsupport.Truncate(t, stack)
	factory := testsupport.NewFactory(t, stack)
	orgA, orgB := factory.TwoOrganizations()
	db, err := postgres.Open(context.Background(), config.PostgresConfig{
		DSN: stack.AppDSN, MaxOpenConns: 4, MaxIdleConns: 2,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	owner, err := sql.Open("pgx", stack.OwnerDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = owner.Close() })
	return &schemaFixture{db: db, owner: owner, orgA: orgA, orgB: orgB}
}

func (f *schemaFixture) insertEndpoint(ctxOrg, rowOrg string, eventTypes []string) (string, error) {
	var id string
	err := f.db.WithTenant(context.Background(), ctxOrg, func(tx *postgres.Tx) error {
		return tx.QueryRow(context.Background(), `INSERT INTO webhook_endpoints
			(org_id, url, event_types, secret_encrypted)
			VALUES ($1, 'https://receiver.example.test/hooks', $2, $3)
			RETURNING id`, rowOrg, eventTypes, []byte("encrypted-test-secret")).Scan(&id)
	})
	return id, err
}

func (f *schemaFixture) endpoint(t *testing.T, org string) string {
	t.Helper()
	id, err := f.insertEndpoint(org, org, []string{"user.created"})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (f *schemaFixture) event(org string) (int64, time.Time, error) {
	var id int64
	var createdAt time.Time
	err := f.db.WithTenant(context.Background(), org, func(tx *postgres.Tx) error {
		return tx.QueryRow(context.Background(), `INSERT INTO events (org_id, event_type)
			VALUES ($1, 'user.created') RETURNING id, created_at`, org).Scan(&id, &createdAt)
	})
	return id, createdAt, err
}

func (f *schemaFixture) insertDelivery(ctxOrg, rowOrg string, endpointID string, eventID int64, eventCreatedAt time.Time, attempt int) (int64, error) {
	var id int64
	err := f.db.WithTenant(context.Background(), ctxOrg, func(tx *postgres.Tx) error {
		return tx.QueryRow(context.Background(), `INSERT INTO webhook_deliveries
			(org_id, endpoint_id, event_id, event_created_at, attempt_count, next_attempt_at)
			VALUES ($1, $2, $3, $4, $5, now()) RETURNING id`,
			rowOrg, endpointID, eventID, eventCreatedAt, attempt).Scan(&id)
	})
	return id, err
}

func requireSQLState(t *testing.T, err error, code string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != code {
		t.Fatalf("got %v, want SQLSTATE %s", err, code)
	}
}

func affected(t *testing.T, result sql.Result) int64 {
	t.Helper()
	n, err := result.RowsAffected()
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestWebhookTablesEnforceTenantIsolation(t *testing.T) {
	f := schemaSetup(t)
	endpointB := f.endpoint(t, f.orgB)
	eventB, createdAtB, err := f.event(f.orgB)
	if err != nil {
		t.Fatal(err)
	}
	deliveryB, err := f.insertDelivery(f.orgB, f.orgB, endpointB, eventB, createdAtB, 0)
	if err != nil {
		t.Fatal(err)
	}

	err = f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
		var endpoints, deliveries int
		if err := tx.QueryRow(context.Background(), `SELECT count(*) FROM webhook_endpoints`).Scan(&endpoints); err != nil {
			return err
		}
		if err := tx.QueryRow(context.Background(), `SELECT count(*) FROM webhook_deliveries`).Scan(&deliveries); err != nil {
			return err
		}
		if endpoints != 0 || deliveries != 0 {
			t.Fatalf("tenant A saw tenant B rows: endpoints=%d deliveries=%d", endpoints, deliveries)
		}
		updated, err := tx.Exec(context.Background(), `UPDATE webhook_endpoints SET status = 'disabled' WHERE id = $1`, endpointB)
		if err != nil {
			return err
		}
		if affected(t, updated) != 0 {
			t.Fatalf("cross-tenant endpoint update affected %d rows", affected(t, updated))
		}
		deleted, err := tx.Exec(context.Background(), `DELETE FROM webhook_endpoints WHERE id = $1`, endpointB)
		if err != nil {
			return err
		}
		if affected(t, deleted) != 0 {
			t.Fatalf("cross-tenant endpoint delete affected %d rows", affected(t, deleted))
		}
		updated, err = tx.Exec(context.Background(), `UPDATE webhook_deliveries SET attempt_count = 1 WHERE id = $1`, deliveryB)
		if err != nil {
			return err
		}
		if affected(t, updated) != 0 {
			t.Fatalf("cross-tenant delivery update affected %d rows", affected(t, updated))
		}
		deleted, err = tx.Exec(context.Background(), `DELETE FROM webhook_deliveries WHERE id = $1`, deliveryB)
		if err != nil {
			return err
		}
		if affected(t, deleted) != 0 {
			t.Fatalf("cross-tenant delivery delete affected %d rows", affected(t, deleted))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.insertEndpoint(f.orgA, f.orgB, []string{"user.created"}); err == nil {
		t.Fatal("cross-tenant endpoint insert succeeded")
	} else {
		requireSQLState(t, err, "42501")
	}
	eventA, createdAtA, err := f.event(f.orgA)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.insertDelivery(f.orgA, f.orgA, endpointB, eventA, createdAtA, 0); err == nil {
		t.Fatal("delivery referencing another organization's endpoint succeeded")
	} else {
		requireSQLState(t, err, "23503")
	}
	if _, err := f.insertDelivery(f.orgA, f.orgB, endpointB, eventB, createdAtB, 0); err == nil {
		t.Fatal("cross-tenant delivery row insert succeeded")
	} else {
		requireSQLState(t, err, "42501")
	}

	err = f.db.WithInstanceScope(context.Background(), "verify webhook RLS without tenant context", func(tx *postgres.Tx) error {
		var endpoints, deliveries int
		if err := tx.QueryRow(context.Background(), `SELECT count(*) FROM webhook_endpoints`).Scan(&endpoints); err != nil {
			return err
		}
		if err := tx.QueryRow(context.Background(), `SELECT count(*) FROM webhook_deliveries`).Scan(&deliveries); err != nil {
			return err
		}
		if endpoints != 0 || deliveries != 0 {
			t.Fatalf("unscoped query saw tenant rows: endpoints=%d deliveries=%d", endpoints, deliveries)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The foreign key to events proves only that the event exists, and foreign key
// checks ignore row-level security. Without its own rule, organization A could
// queue organization B's event for delivery to A's endpoint.
func TestWebhookDeliveryCannotReferenceAnotherOrganizationsEvent(t *testing.T) {
	f := schemaSetup(t)
	endpointA := f.endpoint(t, f.orgA)
	eventB, createdAtB, err := f.event(f.orgB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.insertDelivery(f.orgA, f.orgA, endpointA, eventB, createdAtB, 0); err == nil {
		t.Fatal("a delivery for another organization's event was accepted")
	} else {
		requireSQLState(t, err, "23503")
	}

	// And not by repointing a legitimate row afterwards.
	eventA, createdAtA, err := f.event(f.orgA)
	if err != nil {
		t.Fatal(err)
	}
	id, err := f.insertDelivery(f.orgA, f.orgA, endpointA, eventA, createdAtA, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = f.db.WithTenant(context.Background(), f.orgA, func(tx *postgres.Tx) error {
		_, err := tx.Exec(context.Background(),
			`UPDATE webhook_deliveries SET event_id = $1, event_created_at = $2 WHERE id = $3`,
			eventB, createdAtB, id)
		return err
	})
	if err == nil {
		t.Fatal("a delivery was repointed at another organization's event")
	}
	requireSQLState(t, err, "23503")

	// The owner bypasses row-level security; the rule must hold for it too.
	_, err = f.owner.Exec(`UPDATE webhook_deliveries SET event_id = $1, event_created_at = $2 WHERE id = $3`,
		eventB, createdAtB, id)
	if err == nil {
		t.Fatal("the schema owner repointed a delivery across organizations")
	}
	requireSQLState(t, err, "23503")
}

func TestWebhookEndpointEventTypesAreConstrained(t *testing.T) {
	f := schemaSetup(t)
	for _, types := range [][]string{{}, {"user.created", "user.updated"}} {
		if _, err := f.insertEndpoint(f.orgA, f.orgA, types); err == nil {
			t.Fatalf("event_types %v were accepted", types)
		} else {
			requireSQLState(t, err, "23514")
		}
	}
}

func TestWebhookDeliveryUniquenessAndAttemptBound(t *testing.T) {
	f := schemaSetup(t)
	endpoint := f.endpoint(t, f.orgA)
	eventID, eventCreatedAt, err := f.event(f.orgA)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.insertDelivery(f.orgA, f.orgA, endpoint, eventID, eventCreatedAt, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := f.insertDelivery(f.orgA, f.orgA, endpoint, eventID, eventCreatedAt, 0); err == nil {
		t.Fatal("duplicate endpoint/event delivery was accepted")
	} else {
		requireSQLState(t, err, "23505")
	}
	otherEventID, otherEventCreatedAt, err := f.event(f.orgA)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.insertDelivery(f.orgA, f.orgA, endpoint, otherEventID, otherEventCreatedAt, 11); err == nil {
		t.Fatal("delivery attempt above the bound was accepted")
	} else {
		requireSQLState(t, err, "23514")
	}
}

func TestWebhookMigrationCanBeRolledBackAndReapplied(t *testing.T) {
	f := schemaSetup(t)
	// The database is shared by the package: every later webhook migration has to
	// be put back, or the tests that run after this one see an older schema.
	for _, name := range []string{
		"20261202000048_webhooks.down.sql",
		"20261202000048_webhooks.up.sql",
		"20261202000049_webhook_user_deactivated.up.sql",
	} {
		migration, err := migrations.FS.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.owner.Exec(string(migration)); err != nil {
			t.Fatalf("migration %s: %v", name, err)
		}
	}
	f.endpoint(t, f.orgA)
}
