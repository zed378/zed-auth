package webhook

import (
	"context"
	"fmt"
	"time"

	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

const organizationPageSize = 100

// ListActiveOrganizations supplies the organization IDs polled by the worker.
//
// It reads through organizations_page, a SECURITY DEFINER function: the table's
// row-level security matches no row under instance scope, so a plain SELECT
// returns nothing without any error and no webhook is ever delivered.
func ListActiveOrganizations(ctx context.Context, db *postgres.DB) ([]string, error) {
	var orgIDs []string
	err := db.WithInstanceScope(ctx, "listing active organizations for webhook delivery", func(tx *postgres.Tx) error {
		var (
			afterCreated *time.Time
			afterID      *string
		)
		for {
			seen, err := func() (int, error) {
				rows, err := tx.Query(ctx,
					`SELECT id::text, status, created_at FROM organizations_page($1, $2, $3)`,
					afterCreated, afterID, organizationPageSize)
				if err != nil {
					return 0, err
				}
				defer func() { _ = rows.Close() }()

				seen := 0
				for rows.Next() {
					var (
						id, status string
						created    time.Time
					)
					if err := rows.Scan(&id, &status, &created); err != nil {
						return 0, err
					}
					seen++
					afterCreated, afterID = &created, &id
					// The page holds every live organization; suspended ones
					// still move the cursor.
					if status == "active" {
						orgIDs = append(orgIDs, id)
					}
				}
				return seen, rows.Err()
			}()
			if err != nil {
				return fmt.Errorf("webhook: listing organizations: %w", err)
			}
			if seen < organizationPageSize {
				return nil
			}
		}
	})
	if err != nil {
		return nil, err
	}
	return orgIDs, nil
}
