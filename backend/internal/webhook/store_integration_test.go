//go:build integration

package webhook

import (
	"bytes"
	"context"
	"testing"
	"time"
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
