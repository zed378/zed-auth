package webhook

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/management"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

var errStoreUnavailable = errors.New("webhook store is unavailable")

// deliveryLease is how long a claimed delivery stays invisible to other readers.
// A claim abandoned by a crash is picked up again when it expires.
const deliveryLease = 5 * time.Minute

// errAlreadyDisabled lets only the caller that disabled an endpoint announce it.
var errAlreadyDisabled = errors.New("webhook endpoint is already disabled")

type Store struct {
	db  *postgres.DB
	box *SecretBox
	tx  *postgres.Tx

	// EndpointLimit caps endpoints per organization; zero means DefaultEndpointLimit.
	EndpointLimit int
}

// DefaultEndpointLimit bounds how many deliveries one audit event can fan out to.
const DefaultEndpointLimit = 20

// ErrEndpointLimit reports that the organization already holds its limit of endpoints.
var ErrEndpointLimit = errors.New("webhook endpoint limit reached")

// EndpointRecord contains public endpoint configuration. Signing secrets are
// only returned by CreateEndpoint and are not part of any persisted record.
type EndpointRecord struct {
	ID         string
	OrgID      string
	URL        string
	EventTypes []string
	Status     string
	CreatedAt  time.Time
}

// DeliveryRecord contains the tenant-visible delivery log. It intentionally
// omits endpoint secrets and response bodies.
type DeliveryRecord struct {
	ID                 int64
	EndpointID         string
	EventID            int64
	EventCreatedAt     time.Time
	Status             string
	AttemptCount       int
	NextAttemptAt      time.Time
	LastResponseStatus *int
	CreatedAt          time.Time
}

// DueDelivery contains the worker-only endpoint material recovered for a due
// queue row. The signing key is decrypted only for this operation.
type DueDelivery struct {
	DeliveryRecord
	Endpoint Endpoint
	Event    Event
}

// WebhookEventType maps audit vocabulary to the supported public webhook events.
func WebhookEventType(eventType audit.EventType) (string, bool) {
	switch eventType {
	case audit.EventUserCreated:
		return "user.created", true
	case audit.EventUserDeactivated:
		return "user.deactivated", true
	case audit.EventRoleAssigned:
		return "role.assigned", true
	case audit.EventRoleRevoked:
		return "role.revoked", true
	case audit.EventLoginSucceeded:
		return "login.success", true
	case audit.EventLoginFailed:
		return "login.failed", true
	default:
		return "", false
	}
}

// AuditDisableNotifier records endpoint disablement without exposing endpoint data.
type AuditDisableNotifier struct {
	Writer *audit.Writer
}

func (n AuditDisableNotifier) NotifyEndpointDisabled(ctx context.Context, orgID, endpointID string) error {
	if n.Writer == nil {
		return errors.New("webhook audit writer is required")
	}
	return n.Writer.WriteStandalone(ctx, audit.Event{
		OrgID: orgID,
		Type:  audit.EventType("webhook.endpoint.disabled"),
		Payload: map[string]any{
			"endpoint_id": endpointID,
		},
	})
}

var _ DisableNotifier = AuditDisableNotifier{}

func NewStore(db *postgres.DB, box *SecretBox) (*Store, error) {
	if db == nil || box == nil || box.aead == nil {
		return nil, errStoreUnavailable
	}
	return &Store{db: db, box: box}, nil
}

func (s *Store) ready() error {
	if s == nil || s.db == nil || s.box == nil || s.box.aead == nil {
		return errStoreUnavailable
	}
	return nil
}

func (s *Store) CreateEndpoint(ctx context.Context, orgID, url string, eventTypes []string) (EndpointRecord, []byte, error) {
	if err := s.ready(); err != nil {
		return EndpointRecord{}, nil, err
	}
	endpointUUID, err := uuid.NewRandomFromReader(rand.Reader)
	if err != nil {
		return EndpointRecord{}, nil, errors.New("webhook endpoint could not be created")
	}
	endpointID := endpointUUID.String()
	secret := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, secret); err != nil {
		return EndpointRecord{}, nil, errors.New("webhook secret could not be generated")
	}
	ciphertext, err := s.box.Seal(endpointID, secret)
	if err != nil {
		return EndpointRecord{}, nil, errors.New("webhook secret could not be encrypted")
	}

	record := EndpointRecord{
		ID: endpointID, OrgID: orgID, URL: url,
		EventTypes: append([]string(nil), eventTypes...), Status: "active",
	}
	err = s.withTenant(ctx, orgID, func(tx *postgres.Tx) error {
		if err := s.reserveEndpointSlot(ctx, tx, orgID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO webhook_endpoints
			(id, org_id, url, event_types, secret_encrypted)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING created_at`,
			endpointID, orgID, url, eventTypes, ciphertext).Scan(&record.CreatedAt)
	})
	if err != nil {
		return EndpointRecord{}, nil, err
	}
	return record, secret, nil
}

func (s *Store) reserveEndpointSlot(ctx context.Context, tx *postgres.Tx, orgID string) error {
	// The count runs in its own statement after the lock, so it sees what the previous holder committed.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('webhook_endpoints:' || $1, 0))`, orgID); err != nil {
		return err
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM webhook_endpoints WHERE org_id = $1`, orgID).Scan(&count); err != nil {
		return err
	}
	limit := s.EndpointLimit
	if limit <= 0 {
		limit = DefaultEndpointLimit
	}
	if count >= limit {
		return ErrEndpointLimit
	}
	return nil
}

func (s *Store) GetEndpoint(ctx context.Context, orgID, endpointID string) (EndpointRecord, error) {
	if err := s.ready(); err != nil {
		return EndpointRecord{}, err
	}
	var record EndpointRecord
	var rawEventTypes []byte
	err := s.withTenant(ctx, orgID, func(tx *postgres.Tx) error {
		return tx.QueryRow(ctx, `SELECT id, org_id, url, to_jsonb(event_types), status, created_at
			FROM webhook_endpoints WHERE id = $1`, endpointID).
			Scan(&record.ID, &record.OrgID, &record.URL, &rawEventTypes, &record.Status, &record.CreatedAt)
	})
	if err != nil {
		return EndpointRecord{}, err
	}
	if err := json.Unmarshal(rawEventTypes, &record.EventTypes); err != nil {
		return EndpointRecord{}, err
	}
	return record, nil
}

func (s *Store) ListEndpoints(ctx context.Context, orgID string) ([]EndpointRecord, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	records := make([]EndpointRecord, 0)
	err := s.withTenant(ctx, orgID, func(tx *postgres.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, org_id, url, to_jsonb(event_types), status, created_at
			FROM webhook_endpoints ORDER BY created_at, id`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var record EndpointRecord
			var rawEventTypes []byte
			if err := rows.Scan(&record.ID, &record.OrgID, &record.URL, &rawEventTypes, &record.Status, &record.CreatedAt); err != nil {
				return err
			}
			if err := json.Unmarshal(rawEventTypes, &record.EventTypes); err != nil {
				return err
			}
			records = append(records, record)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return records, nil
}

func (s *Store) ListEndpointsPage(ctx context.Context, orgID string, after management.Cursor, size int) ([]EndpointRecord, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	size = management.PageSize(strconv.Itoa(size))
	var since any
	id := uuid.Nil.String()
	if !after.After.IsZero() {
		since, id = after.After, after.ID
	}
	records := make([]EndpointRecord, 0)
	err := s.withTenant(ctx, orgID, func(tx *postgres.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, org_id, url, to_jsonb(event_types), status, created_at
			FROM webhook_endpoints
            WHERE ($1::timestamptz IS NULL OR (created_at, id) > ($1, $2::uuid))
            ORDER BY created_at, id LIMIT $3`, since, id, size+1)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var record EndpointRecord
			var rawEventTypes []byte
			if err := rows.Scan(&record.ID, &record.OrgID, &record.URL, &rawEventTypes, &record.Status, &record.CreatedAt); err != nil {
				return err
			}
			if err := json.Unmarshal(rawEventTypes, &record.EventTypes); err != nil {
				return err
			}
			records = append(records, record)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return records, nil
}

func (s *Store) UpdateEndpoint(ctx context.Context, orgID, endpointID, url string, eventTypes []string, status string) error {
	if err := s.ready(); err != nil {
		return err
	}
	return s.withTenant(ctx, orgID, func(tx *postgres.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE webhook_endpoints
			SET url = $1, event_types = $2, status = $3
			WHERE id = $4`, url, eventTypes, status, endpointID)
		return err
	})
}

func (s *Store) DeleteEndpoint(ctx context.Context, orgID, endpointID string) error {
	if err := s.ready(); err != nil {
		return err
	}
	return s.withTenant(ctx, orgID, func(tx *postgres.Tx) error {
		// Lock the endpoint first so fan-out cannot add a delivery between the
		// two deletes. The delivery log goes with its endpoint; the audit trail
		// of the events and of this deletion stays in `events`.
		if _, err := tx.Exec(ctx, "SELECT 1 FROM webhook_endpoints WHERE id = $1 FOR UPDATE", endpointID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM webhook_deliveries WHERE endpoint_id = $1", endpointID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "DELETE FROM webhook_endpoints WHERE id = $1", endpointID)
		return err
	})
}

// EnqueueAuditEvent maps supported audit events to webhook delivery rows in the
// audit writer's transaction. Unmapped audit events require no webhook work.
func (s *Store) EnqueueAuditEvent(ctx context.Context, tx *postgres.Tx, orgID string, eventID int64, createdAt time.Time, eventType audit.EventType) error {
	webhookType, ok := WebhookEventType(eventType)
	if !ok {
		return nil
	}
	return s.EnqueueDeliveriesTx(ctx, tx, orgID, eventID, createdAt, webhookType)
}

// EnqueueDeliveries inserts the pending fan-out in its own tenant transaction.
// Call EnqueueDeliveriesTx when the event and fan-out must commit atomically.
func (s *Store) EnqueueDeliveries(ctx context.Context, orgID string, eventID int64, eventCreatedAt time.Time, eventType string) error {
	if err := s.ready(); err != nil {
		return err
	}
	return s.db.WithTenant(ctx, orgID, func(tx *postgres.Tx) error {
		return s.EnqueueDeliveriesTx(ctx, tx, orgID, eventID, eventCreatedAt, eventType)
	})
}

// EnqueueDeliveriesTx writes fan-out through the caller's existing tenant
// transaction so the event and its deliveries can commit or roll back together.
func (s *Store) EnqueueDeliveriesTx(ctx context.Context, tx *postgres.Tx, orgID string, eventID int64, eventCreatedAt time.Time, eventType string) error {
	if err := s.ready(); err != nil {
		return err
	}
	if tx == nil || tx.OrgID() == "" || tx.OrgID() != orgID {
		return errors.New("webhook enqueue transaction tenant does not match")
	}
	_, err := tx.Exec(ctx, `INSERT INTO webhook_deliveries
		(org_id, endpoint_id, event_id, event_created_at)
		SELECT $1, endpoint.id, $2, $3
		FROM webhook_endpoints AS endpoint
		WHERE endpoint.status = 'active'
		  AND $4 = ANY(endpoint.event_types)
		ON CONFLICT (endpoint_id, event_id, event_created_at) DO NOTHING`,
		orgID, eventID, eventCreatedAt, eventType)
	return err
}

func (s *Store) ListDueDeliveries(ctx context.Context, orgID string, now time.Time, limit int) ([]DueDelivery, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		return nil, errors.New("webhook delivery limit must be positive")
	}
	deliveries := make([]DueDelivery, 0)
	err := s.db.WithTenant(ctx, orgID, func(tx *postgres.Tx) error {
		// Reading is claiming: another replica skips locked rows now and sees the
		// lease afterwards, so one due delivery is handed to one worker.
		rows, err := tx.Query(ctx, `WITH due AS (
				SELECT d.id
				FROM webhook_deliveries AS d
				JOIN webhook_endpoints AS e ON e.id = d.endpoint_id AND e.org_id = d.org_id
				WHERE d.status = 'pending' AND d.next_attempt_at <= $1 AND e.status = 'active'
				ORDER BY d.next_attempt_at, d.id
				LIMIT $2
				FOR UPDATE OF d SKIP LOCKED
			), claimed AS (
				UPDATE webhook_deliveries AS d SET next_attempt_at = $3
				FROM due WHERE d.id = due.id
				RETURNING d.*
			)
			SELECT delivery.id, delivery.endpoint_id, delivery.event_id,
			delivery.event_created_at, delivery.status, delivery.attempt_count,
			delivery.next_attempt_at, delivery.last_response_status, delivery.created_at,
			endpoint.url, endpoint.secret_encrypted,
			COALESCE(event.actor_user_id::text, ''), event.event_type, event.payload
			FROM claimed AS delivery
			JOIN webhook_endpoints AS endpoint
			  ON endpoint.id = delivery.endpoint_id AND endpoint.org_id = delivery.org_id
			JOIN events AS event
			  ON event.id = delivery.event_id AND event.created_at = delivery.event_created_at AND event.org_id = delivery.org_id
			ORDER BY delivery.id`, now, limit, now.Add(deliveryLease))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var due DueDelivery
			var responseStatus sql.NullInt64
			var ciphertext []byte
			var actorID string
			var eventType string
			var rawPayload []byte
			if err := rows.Scan(
				&due.ID, &due.EndpointID, &due.EventID, &due.EventCreatedAt,
				&due.Status, &due.AttemptCount, &due.NextAttemptAt,
				&responseStatus, &due.CreatedAt, &due.Endpoint.URL, &ciphertext,
				&actorID, &eventType, &rawPayload,
			); err != nil {
				return err
			}
			if responseStatus.Valid {
				value := int(responseStatus.Int64)
				due.LastResponseStatus = &value
			}
			// An unreadable secret must fail that endpoint's own deliveries, not
			// the whole batch. With no key the sender refuses, the attempt is
			// counted and the endpoint is eventually disabled.
			if key, openErr := s.box.Open(due.EndpointID, ciphertext); openErr == nil {
				due.Endpoint.SigningKey = key
			}
			var data map[string]any
			if len(rawPayload) > 0 {
				if err := json.Unmarshal(rawPayload, &data); err != nil {
					return err
				}
			}
			if data == nil {
				data = map[string]any{}
			}
			if webhookType, ok := WebhookEventType(audit.EventType(eventType)); ok {
				eventType = webhookType
			}
			due.Event = Event{
				ID:        strconv.FormatInt(due.EventID, 10),
				OrgID:     orgID,
				Type:      eventType,
				ActorID:   actorID,
				CreatedAt: due.EventCreatedAt,
				Data:      data,
			}
			deliveries = append(deliveries, due)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return deliveries, nil
}

func (s *Store) MarkDelivered(ctx context.Context, orgID string, deliveryID int64, responseStatus int) error {
	if err := s.ready(); err != nil {
		return err
	}
	return s.db.WithTenant(ctx, orgID, func(tx *postgres.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE webhook_deliveries
			SET status = 'delivered',
			    attempt_count = LEAST(attempt_count + 1, 10),
			    last_response_status = $1
			WHERE id = $2`, responseStatus, deliveryID)
		return err
	})
}

func (s *Store) MarkAttemptFailed(ctx context.Context, orgID string, deliveryID int64, responseStatus *int, nextAttemptAt time.Time, maxAttempts int) error {
	if err := s.ready(); err != nil {
		return err
	}
	if maxAttempts > 10 {
		maxAttempts = 10
	}
	return s.db.WithTenant(ctx, orgID, func(tx *postgres.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE webhook_deliveries
			SET attempt_count = LEAST(attempt_count + 1, 10),
			    status = CASE WHEN LEAST(attempt_count + 1, 10) >= $1 THEN 'failed' ELSE 'pending' END,
			    next_attempt_at = CASE WHEN LEAST(attempt_count + 1, 10) >= $1 THEN next_attempt_at ELSE $2 END,
			    last_response_status = $3
			WHERE id = $4 AND status = 'pending'`,
			maxAttempts, nextAttemptAt, responseStatus, deliveryID)
		return err
	})
}

// DeferDelivery releases a claimed delivery until a later time without
// counting an attempt.
func (s *Store) DeferDelivery(ctx context.Context, orgID string, deliveryID int64, until time.Time) error {
	if err := s.ready(); err != nil {
		return err
	}
	return s.db.WithTenant(ctx, orgID, func(tx *postgres.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE webhook_deliveries SET next_attempt_at = $1
			WHERE id = $2 AND status = 'pending'`, until, deliveryID)
		return err
	})
}

func (s *Store) DisableEndpoint(ctx context.Context, orgID, endpointID string) error {
	if err := s.ready(); err != nil {
		return err
	}
	return s.db.WithTenant(ctx, orgID, func(tx *postgres.Tx) error {
		result, err := tx.Exec(ctx,
			"UPDATE webhook_endpoints SET status = 'disabled' WHERE id = $1 AND status = 'active'", endpointID)
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err == nil && changed == 0 {
			err = errAlreadyDisabled
		}
		return err
	})
}

func (s *Store) ListDeliveries(ctx context.Context, orgID, endpointID string, limit int) ([]DeliveryRecord, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		return nil, errors.New("webhook delivery limit must be positive")
	}
	deliveries := make([]DeliveryRecord, 0)
	err := s.withTenant(ctx, orgID, func(tx *postgres.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, endpoint_id, event_id, event_created_at,
			status, attempt_count, next_attempt_at, last_response_status, created_at
			FROM webhook_deliveries
			WHERE endpoint_id = $1
			ORDER BY created_at DESC, id DESC
			LIMIT $2`, endpointID, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var delivery DeliveryRecord
			var responseStatus sql.NullInt64
			if err := rows.Scan(&delivery.ID, &delivery.EndpointID, &delivery.EventID,
				&delivery.EventCreatedAt, &delivery.Status, &delivery.AttemptCount,
				&delivery.NextAttemptAt, &responseStatus, &delivery.CreatedAt); err != nil {
				return err
			}
			if responseStatus.Valid {
				value := int(responseStatus.Int64)
				delivery.LastResponseStatus = &value
			}
			deliveries = append(deliveries, delivery)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return deliveries, nil
}
