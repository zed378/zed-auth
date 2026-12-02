//go:build integration

package webhook

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/management"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

func TestStoreCreatesEndpointAndRevealsSecretOnlyOnce(t *testing.T) {
	f := schemaSetup(t)
	box, err := NewSecretBox(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(f.db, box)
	if err != nil {
		t.Fatal(err)
	}

	created, secret, err := store.CreateEndpoint(context.Background(), f.orgA,
		"https://receiver.example.test/hooks", []string{"user.created"})
	if err != nil {
		t.Fatal(err)
	}
	if len(secret) != 32 {
		t.Fatalf("created secret has %d bytes; want 32", len(secret))
	}
	got, err := store.GetEndpoint(context.Background(), f.orgA, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != created.ID || got.URL != created.URL || got.Status != "active" {
		t.Fatalf("GetEndpoint returned unexpected record: %+v", got)
	}
	listed, err := store.ListEndpoints(context.Background(), f.orgA)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != created.ID {
		t.Fatalf("ListEndpoints returned %+v", listed)
	}
}

func TestStoreFailsClosedWithoutValidSecretBox(t *testing.T) {
	f := schemaSetup(t)
	if _, err := NewStore(f.db, nil); err == nil {
		t.Fatal("NewStore accepted a nil SecretBox")
	}
	if _, err := NewStore(f.db, &SecretBox{}); err == nil {
		t.Fatal("NewStore accepted an unusable SecretBox")
	}
	if _, err := NewStore(nil, &SecretBox{}); err == nil {
		t.Fatal("NewStore accepted a nil database")
	}
	store := &Store{db: f.db}
	if _, _, err := store.CreateEndpoint(context.Background(), f.orgA,
		"https://receiver.example.test/hooks", []string{"user.created"}); err == nil {
		t.Fatal("CreateEndpoint wrote without a SecretBox")
	}
}

func TestStoreEndpointAndDeliveryOperationsAreTenantScoped(t *testing.T) {
	f := schemaSetup(t)
	box, err := NewSecretBox(bytes.Repeat([]byte{8}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(f.db, box)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, _, err := store.CreateEndpoint(context.Background(), f.orgA,
		"https://receiver.example.test/a", []string{"user.created"})
	if err != nil {
		t.Fatal(err)
	}
	eventID, eventCreatedAt, err := f.event(f.orgA)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.EnqueueDeliveries(context.Background(), f.orgA, eventID, eventCreatedAt, "user.created"); err != nil {
		t.Fatal(err)
	}

	if _, err := store.GetEndpoint(context.Background(), f.orgB, endpoint.ID); err == nil {
		t.Fatal("organization B read organization A's endpoint")
	}
	if err := store.UpdateEndpoint(context.Background(), f.orgB, endpoint.ID,
		"https://receiver.example.test/changed", []string{"user.created"}, "disabled"); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteEndpoint(context.Background(), f.orgB, endpoint.ID); err != nil {
		t.Fatal(err)
	}
	deliveries, err := store.ListDeliveries(context.Background(), f.orgB, endpoint.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(deliveries) != 0 {
		t.Fatalf("organization B saw organization A's delivery: %+v", deliveries)
	}
	stillThere, err := store.GetEndpoint(context.Background(), f.orgA, endpoint.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stillThere.URL != "https://receiver.example.test/a" || stillThere.Status != "active" {
		t.Fatalf("cross-tenant writes changed endpoint: %+v", stillThere)
	}
}

func TestStoreEnqueueIsIdempotentAndSkipsDisabledEndpoints(t *testing.T) {
	f := schemaSetup(t)
	box, err := NewSecretBox(bytes.Repeat([]byte{9}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(f.db, box)
	if err != nil {
		t.Fatal(err)
	}
	active, activeSecret, err := store.CreateEndpoint(context.Background(), f.orgA,
		"https://receiver.example.test/active", []string{"user.created"})
	if err != nil {
		t.Fatal(err)
	}
	disabled, _, err := store.CreateEndpoint(context.Background(), f.orgA,
		"https://receiver.example.test/disabled", []string{"user.created"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.DisableEndpoint(context.Background(), f.orgA, disabled.ID); err != nil {
		t.Fatal(err)
	}
	eventID, eventCreatedAt, err := f.event(f.orgA)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := store.EnqueueDeliveries(context.Background(), f.orgA, eventID, eventCreatedAt, "user.created"); err != nil {
			t.Fatal(err)
		}
	}
	activeRows, err := store.ListDeliveries(context.Background(), f.orgA, active.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	disabledRows, err := store.ListDeliveries(context.Background(), f.orgA, disabled.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(activeRows) != 1 {
		t.Fatalf("duplicate enqueue created %d active deliveries; want 1", len(activeRows))
	}
	if len(disabledRows) != 0 {
		t.Fatalf("disabled endpoint received %d deliveries", len(disabledRows))
	}
	due, err := store.ListDueDeliveries(context.Background(), f.orgA, time.Now().Add(time.Minute), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(due) != 1 || !bytes.Equal(due[0].Endpoint.SigningKey, activeSecret) {
		t.Fatal("due delivery did not recover the active endpoint's signing key")
	}
}

func TestStoreDeliveryStatusTransitions(t *testing.T) {
	f := schemaSetup(t)
	box, err := NewSecretBox(bytes.Repeat([]byte{10}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(f.db, box)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, _, err := store.CreateEndpoint(context.Background(), f.orgA,
		"https://receiver.example.test/hooks", []string{"user.created"})
	if err != nil {
		t.Fatal(err)
	}
	eventID, eventCreatedAt, err := f.event(f.orgA)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.EnqueueDeliveries(context.Background(), f.orgA, eventID, eventCreatedAt, "user.created"); err != nil {
		t.Fatal(err)
	}
	rows, err := store.ListDeliveries(context.Background(), f.orgA, endpoint.ID, 10)
	if err != nil || len(rows) != 1 {
		t.Fatalf("ListDeliveries returned %d rows, err=%v", len(rows), err)
	}
	if err := store.MarkAttemptFailed(context.Background(), f.orgA, rows[0].ID, nil, time.Now().Add(time.Minute), 2); err != nil {
		t.Fatal(err)
	}
	rows, err = store.ListDeliveries(context.Background(), f.orgA, endpoint.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Status != "pending" || rows[0].AttemptCount != 1 {
		t.Fatalf("first failed attempt should remain pending: %+v", rows[0])
	}
	if err := store.MarkAttemptFailed(context.Background(), f.orgA, rows[0].ID, nil, time.Now().Add(time.Minute), 2); err != nil {
		t.Fatal(err)
	}
	rows, err = store.ListDeliveries(context.Background(), f.orgA, endpoint.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Status != "failed" || rows[0].AttemptCount != 2 {
		t.Fatalf("failed attempt transition returned %+v", rows[0])
	}

	eventID, eventCreatedAt, err = f.event(f.orgA)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.EnqueueDeliveries(context.Background(), f.orgA, eventID, eventCreatedAt, "user.created"); err != nil {
		t.Fatal(err)
	}
	rows, err = store.ListDeliveries(context.Background(), f.orgA, endpoint.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	var pendingID int64
	for _, row := range rows {
		if row.Status == "pending" {
			pendingID = row.ID
		}
	}
	if pendingID == 0 {
		t.Fatalf("no pending delivery found: %+v", rows)
	}
	if err := store.MarkDelivered(context.Background(), f.orgA, pendingID, 204); err != nil {
		t.Fatal(err)
	}
	rows, err = store.ListDeliveries(context.Background(), f.orgA, endpoint.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	var delivered *DeliveryRecord
	for i := range rows {
		if rows[i].ID == pendingID {
			delivered = &rows[i]
		}
	}
	if delivered == nil || delivered.Status != "delivered" || delivered.AttemptCount != 1 || delivered.LastResponseStatus == nil || *delivered.LastResponseStatus != 204 {
		t.Fatalf("delivered transition returned %+v", delivered)
	}
}

func TestAuditWriteAtomicallyEnqueuesMappedWebhookEvents(t *testing.T) {
	f := schemaSetup(t)
	box, err := NewSecretBox(bytes.Repeat([]byte{11}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(f.db, box)
	if err != nil {
		t.Fatal(err)
	}
	createdEndpoint, _, err := store.CreateEndpoint(context.Background(), f.orgA,
		"https://receiver.example.test/user-events", []string{"user.created"})
	if err != nil {
		t.Fatal(err)
	}
	loginEndpoint, _, err := store.CreateEndpoint(context.Background(), f.orgA,
		"https://receiver.example.test/login-events", []string{"login.success"})
	if err != nil {
		t.Fatal(err)
	}

	writer := audit.NewWriter(f.db, nil, nil)
	writer.WebhookHook = store.EnqueueAuditEvent
	ctx := context.Background()
	rollback := errors.New("force rollback")
	err = f.db.WithTenant(ctx, f.orgA, func(tx *postgres.Tx) error {
		if err := writer.Write(ctx, tx, audit.Event{OrgID: f.orgA, Type: audit.EventUserCreated}); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("transaction error = %v, want forced rollback", err)
	}
	for _, endpointID := range []string{createdEndpoint.ID, loginEndpoint.ID} {
		rows, err := store.ListDeliveries(ctx, f.orgA, endpointID, 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 0 {
			t.Fatalf("rolled-back audit write left %d deliveries for endpoint %s", len(rows), endpointID)
		}
	}

	err = f.db.WithTenant(ctx, f.orgA, func(tx *postgres.Tx) error {
		for _, eventType := range []audit.EventType{
			audit.EventUserCreated,
			audit.EventLoginSucceeded,
			audit.EventUserUpdated,
		} {
			if err := writer.Write(ctx, tx, audit.Event{OrgID: f.orgA, Type: eventType}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("write audit events: %v", err)
	}

	for _, endpointID := range []string{createdEndpoint.ID, loginEndpoint.ID} {
		rows, err := store.ListDeliveries(ctx, f.orgA, endpointID, 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 {
			t.Fatalf("endpoint %s has %d deliveries; want exactly one mapped event", endpointID, len(rows))
		}
	}
	due, err := store.ListDueDeliveries(ctx, f.orgA, time.Now().Add(time.Minute), 10)
	if err != nil {
		t.Fatal(err)
	}
	types := make(map[string]bool, len(due))
	for _, row := range due {
		types[row.Event.Type] = true
	}
	if len(due) != 2 || !types["user.created"] || !types["login.success"] {
		t.Fatalf("due webhook event types = %v, want user.created and login.success", types)
	}
}

// Dropping the SQL limit, id tiebreak, or tenant scope breaks this walk or exposes the foreign row.
func TestStoreEndpointPaginationAndForgedCursorIsolation(t *testing.T) {
	f := schemaSetup(t)
	box, err := NewSecretBox(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(f.db, box)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	stamp := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	ids := []string{
		"11111111-0000-0000-0000-000000000001",
		"11111111-0000-0000-0000-000000000002",
		"11111111-0000-0000-0000-000000000003",
		"11111111-0000-0000-0000-000000000004",
	}
	foreignID := "11111111-0000-0000-0000-000000000000"
	insert := func(org, id string) {
		t.Helper()
		err := f.db.WithTenant(ctx, org, func(tx *postgres.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO webhook_endpoints
                (id, org_id, url, event_types, secret_encrypted, created_at)
                VALUES ($1, $2, 'https://receiver.example.test/hooks',
                ARRAY['user.created'], $3, $4)`, id, org, []byte("encrypted"), stamp)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range ids {
		insert(f.orgA, id)
	}
	insert(f.orgB, foreignID)

	seen := map[string]bool{}
	cursor := management.Cursor{}
	for n := 0; n < 2; n++ {
		rows, err := store.ListEndpointsPage(ctx, f.orgA, cursor, 2)
		if err != nil {
			t.Fatal(err)
		}
		wantRows := 3
		if n == 1 {
			wantRows = 2
		}
		if len(rows) != wantRows {
			t.Fatalf("page %d: SQL returned %d rows, want %d including lookahead", n, len(rows), wantRows)
		}
		page, err := management.Paginate(rows, 2, func(e EndpointRecord) management.Cursor {
			return management.Cursor{After: e.CreatedAt, ID: e.ID}
		})
		if err != nil {
			t.Fatal(err)
		}
		for i, row := range page.Items {
			if row.ID != ids[n*2+i] || row.OrgID != f.orgA || seen[row.ID] {
				t.Fatalf("page %d: unexpected or repeated endpoint %+v", n, row)
			}
			seen[row.ID] = true
		}
		if n == 0 {
			if page.NextPageToken == "" {
				t.Fatal("missing next token")
			}
			cursor, err = management.DecodeCursor(page.NextPageToken)
			if err != nil {
				t.Fatal(err)
			}
		} else if page.NextPageToken != "" {
			t.Fatal("unexpected token after last page")
		}
	}
	if len(seen) != len(ids) {
		t.Fatalf("saw %d rows, want %d", len(seen), len(ids))
	}

	token, err := (management.Cursor{After: stamp, ID: foreignID}).Encode()
	if err != nil {
		t.Fatal(err)
	}
	forged, err := management.DecodeCursor(token)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := store.ListEndpointsPage(ctx, f.orgA, forged, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != len(ids) {
		t.Fatalf("forged cursor returned %d rows, want %d", len(rows), len(ids))
	}
	for _, row := range rows {
		if row.OrgID != f.orgA || row.ID == foreignID || !seen[row.ID] {
			t.Fatalf("forged cursor exposed endpoint %+v", row)
		}
	}
}
