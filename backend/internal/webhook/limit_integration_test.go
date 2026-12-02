//go:build integration

package webhook

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"
)

func TestStoreEndpointLimitHoldsUnderConcurrentCreation(t *testing.T) {
	f := schemaSetup(t)
	box, err := NewSecretBox(bytes.Repeat([]byte{11}, 32))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(f.db, box)
	if err != nil {
		t.Fatal(err)
	}
	store.EndpointLimit = 3
	create := func(org string) (string, error) {
		row, _, err := store.CreateEndpoint(context.Background(), org,
			"https://receiver.example.test/limit", []string{"user.created"})
		return row.ID, err
	}

	var wg sync.WaitGroup
	results := make(chan error, 12)
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := create(f.orgA)
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	created := 0
	for err := range results {
		switch {
		case err == nil:
			created++
		case !errors.Is(err, ErrEndpointLimit):
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if created != 3 {
		t.Fatalf("created %d endpoints against a limit of 3", created)
	}

	if _, err := create(f.orgB); err != nil {
		t.Fatalf("another organization was blocked by a full one: %v", err)
	}
	rows, err := store.ListEndpoints(context.Background(), f.orgA)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteEndpoint(context.Background(), f.orgA, rows[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := create(f.orgA); err != nil {
		t.Fatalf("deleting an endpoint did not free its slot: %v", err)
	}
}
