//go:build integration

package webhook

import (
	"context"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
	"slices"
	"testing"
)

func TestListActiveOrganizationsRLS(t *testing.T) {
	f := schemaSetup(t)
	ctx := context.Background()
	var visible int
	if err := f.db.WithInstanceScope(ctx, "prove RLS hides worker organizations", func(tx *postgres.Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM organizations WHERE status = 'active'").Scan(&visible)
	}); err != nil {
		t.Fatal(err)
	}
	if visible != 0 {
		t.Fatalf("RLS ineffective: saw %d", visible)
	}
	got, err := ListActiveOrganizations(ctx, f.db)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	want := []string{f.orgA, f.orgB}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("worker IDs = %v, want %v despite RLS", got, want)
	}
}

func TestListActiveOrganizationsPagesAndFilters(t *testing.T) {
	f := schemaSetup(t)
	if _, err := f.owner.Exec("UPDATE organizations SET status = 'suspended' WHERE id = $1", f.orgA); err != nil {
		t.Fatal(err)
	}
	if _, err := f.owner.Exec("UPDATE organizations SET deleted_at = now(), domain = NULL WHERE id = $1", f.orgB); err != nil {
		t.Fatal(err)
	}
	// A suspended page and tied timestamps exercise both filtering and the UUID cursor.
	if _, err := f.owner.Exec(`
 INSERT INTO organizations (id, instance_id, name, status, created_at)
 SELECT ('00000000-0000-4000-8000-' || lpad(n::text, 12, '0'))::uuid,
 (SELECT instance_id FROM organizations WHERE id = $1), 'worker-page-' || n,
 CASE WHEN n <= 100 THEN 'suspended' ELSE 'active' END, '2000-01-01'::timestamptz
 FROM generate_series(1, 201) AS n`, f.orgA); err != nil {
		t.Fatal(err)
	}
	got, err := ListActiveOrganizations(context.Background(), f.db)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := f.owner.Query("SELECT id::text FROM organizations WHERE status = 'active' AND deleted_at IS NULL ORDER BY created_at, id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var want []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		want = append(want, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(want) != 101 || !slices.Equal(got, want) {
		t.Fatalf("worker IDs = %v, want %d active non-deleted IDs", got, len(want))
	}
	if _, err := f.owner.Exec("UPDATE organizations SET status = 'suspended'"); err != nil {
		t.Fatal(err)
	}
	got, err = ListActiveOrganizations(context.Background(), f.db)
	if err != nil || len(got) != 0 {
		t.Fatalf("no active organizations: %v, %v", got, err)
	}
}
