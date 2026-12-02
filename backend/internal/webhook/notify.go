package webhook

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/zed378/zed-auth/backend/internal/mail"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

// AdminNotifier records that an endpoint was disabled and mails the
// organization's administrators about it (ADR-031).
type AdminNotifier struct {
	// Record writes the audit event. It is the record of truth and runs first.
	Record DisableNotifier
	DB     *postgres.DB
	// Mailer is nil where no outbound mail is configured; the audit event is
	// then the only notice.
	Mailer mail.Sender
}

var _ DisableNotifier = AdminNotifier{}

func (n AdminNotifier) NotifyEndpointDisabled(ctx context.Context, orgID, endpointID string) error {
	if n.Record == nil {
		return errors.New("webhook audit notifier is required")
	}
	if err := n.Record.NotifyEndpointDisabled(ctx, orgID, endpointID); err != nil {
		return err
	}
	if n.Mailer == nil {
		return nil
	}
	if n.DB == nil {
		return errors.New("webhook notifier database is required")
	}

	var host string
	var recipients []string
	err := n.DB.WithTenant(ctx, orgID, func(tx *postgres.Tx) error {
		var raw string
		if err := tx.QueryRow(ctx, "SELECT url FROM webhook_endpoints WHERE id = $1", endpointID).Scan(&raw); err != nil {
			return err
		}
		// The host only: a receiver URL can carry a token in its path or query.
		if u, err := url.Parse(raw); err == nil {
			host = u.Hostname()
		}
		rows, err := tx.Query(ctx, `SELECT DISTINCT u.email
			FROM manager_roles AS m
			JOIN users AS u ON u.id = m.user_id
			WHERE m.scope_id = $1 AND m.role IN ('ORG_OWNER', 'ORG_ADMIN')
			  AND u.org_id = $1 AND u.status = 'active'
			ORDER BY u.email`, orgID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var email string
			if err := rows.Scan(&email); err != nil {
				return err
			}
			recipients = append(recipients, email)
		}
		return rows.Err()
	})
	if err != nil {
		return fmt.Errorf("find webhook notice recipients: %w", err)
	}

	body := "A webhook endpoint of your organization was disabled because deliveries to it kept failing.\n\n" +
		"Endpoint ID: " + endpointID + "\n" +
		"Receiver host: " + host + "\n\n" +
		"No events are sent to it until it is set to active again through the Management API.\n"
	var failed int
	for _, to := range recipients {
		// One refused address must not keep the others from hearing.
		if err := n.Mailer.Send(ctx, mail.Message{To: to, Subject: "A webhook endpoint was disabled", Body: body}); err != nil {
			failed++
		}
	}
	if failed > 0 {
		return fmt.Errorf("webhook disable notice: %d of %d messages were not sent", failed, len(recipients))
	}
	return nil
}
