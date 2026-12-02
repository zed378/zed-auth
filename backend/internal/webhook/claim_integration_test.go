//go:build integration

package webhook

import (
	"bytes"
	"context"
	"testing"
	"time"
)

func queuedDelivery(t *testing.T) (*schemaFixture, *Store, EndpointRecord) {
	t.Helper()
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
	enqueue(t, f, store)
	return f, store, endpoint
}

func enqueue(t *testing.T, f *schemaFixture, store *Store) {
	t.Helper()
	id, at, err := f.event(f.orgA)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.EnqueueDeliveries(context.Background(), f.orgA, id, at, "user.created"); err != nil {
		t.Fatal(err)
	}
}

func due(t *testing.T, store *Store, org string, now time.Time) []DueDelivery {
	t.Helper()
	rows, err := store.ListDueDeliveries(context.Background(), org, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestDueDeliveryIsClaimedOnceUntilTheLeaseExpires(t *testing.T) {
	f, store, _ := queuedDelivery(t)
	now := time.Now().Add(time.Minute)
	first := due(t, store, f.orgA, now)
	if len(first) != 1 {
		t.Fatalf("first reader got %d rows", len(first))
	}
	if second := due(t, store, f.orgA, now); len(second) != 0 {
		t.Fatalf("a claimed delivery was handed out again: %d rows", len(second))
	}
	if later := due(t, store, f.orgA, now.Add(deliveryLease+time.Second)); len(later) != 1 {
		t.Fatalf("an abandoned claim was not recovered: %d rows", len(later))
	}
	if err := store.DeferDelivery(context.Background(), f.orgA, first[0].ID, now); err != nil {
		t.Fatal(err)
	}
	if released := due(t, store, f.orgA, now); len(released) != 1 {
		t.Fatalf("a deferred delivery was not released: %d rows", len(released))
	}
}

func TestEndpointWithDeliveryHistoryCanBeDeletedOnlyByItsOwner(t *testing.T) {
	f, store, endpoint := queuedDelivery(t)
	if err := store.DeleteEndpoint(context.Background(), f.orgB, endpoint.ID); err != nil {
		t.Fatal(err)
	}
	if rows, err := store.ListDeliveries(context.Background(), f.orgA, endpoint.ID, 10); err != nil || len(rows) != 1 {
		t.Fatalf("another organization removed the delivery log: rows=%d err=%v", len(rows), err)
	}
	if err := store.DeleteEndpoint(context.Background(), f.orgA, endpoint.ID); err != nil {
		t.Fatalf("delete with history: %v", err)
	}
	if _, err := store.GetEndpoint(context.Background(), f.orgA, endpoint.ID); err == nil {
		t.Fatal("the endpoint is still there")
	}
}

func TestUnreadableSecretDoesNotBlockOtherEndpoints(t *testing.T) {
	f, store, _ := queuedDelivery(t)
	broken, _, err := store.CreateEndpoint(context.Background(), f.orgA,
		"https://receiver.example.test/b", []string{"user.created"})
	if err != nil {
		t.Fatal(err)
	}
	enqueue(t, f, store)
	if _, err := f.owner.Exec(`UPDATE webhook_endpoints SET secret_encrypted = '\x00' WHERE id = $1`, broken.ID); err != nil {
		t.Fatal(err)
	}
	var usable, unusable int
	for _, row := range due(t, store, f.orgA, time.Now().Add(time.Minute)) {
		if len(row.Endpoint.SigningKey) == 0 {
			unusable++
		} else {
			usable++
		}
	}
	if usable != 2 || unusable != 1 {
		t.Fatalf("usable=%d unusable=%d, want 2 and 1", usable, unusable)
	}
}
