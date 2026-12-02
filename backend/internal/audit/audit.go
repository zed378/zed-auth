// Package audit writes the append-only event log.
//
// docs/PLAN/09-SECURITY.md § Audit requires every identity- or permission-changing
// event to be recorded, and docs/PLAN/04 makes the table append-only at the
// database level — the application role has no UPDATE or DELETE privilege on
// it (docs/SECURITY/02 §19).
//
// One entry point exists so that no feature invents its own audit format. The
// value of an audit log is that an investigator can reason about it uniformly;
// six subtly different shapes for "a role was assigned" destroys that long
// before any single one of them is wrong.
package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/zed378/zed-auth/backend/internal/observability"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

// EventType names what happened, as noun.verb.outcome.
//
// Constants rather than free strings: the console filters on these
// (docs/UI-UX/08 Audit Log), alerting keys on them (docs/PLAN/13 § Alerting), and a
// typo in a literal produces an event that is silently never matched by either.
type EventType string

// Authentication (P1-12, P1-14).
const (
	EventLoginSucceeded EventType = "user.login.success"
	EventLoginFailed    EventType = "user.login.failed"
	EventLogout         EventType = "user.logout"
	EventUserLockedOut  EventType = "user.lockout"

	EventSessionCreated EventType = "session.created"
	EventSessionRevoked EventType = "session.revoked"

	// The second factor, recorded separately from the password (P3-03 step 7).
	//
	// Separate because the two answer different questions. `user.login.failed`
	// rising means somebody is guessing PASSWORDS, which is noise on any
	// service exposed to the internet. `user.mfa.failed` rising means somebody
	// is guessing CODES, which they can only be doing if they already have a
	// working password — so it is one of the few signals in the log that
	// indicates a credential is already lost rather than being hunted for.
	// Averaging them into one event would hide the second inside the first.
	//
	// The payload carries the factor TYPE and never the code, never the
	// factor's secret, and never the challenge handle.
	EventMFASucceeded EventType = "user.mfa.success"
	EventMFAFailed    EventType = "user.mfa.failed"

	// EventMFAChallenged is a password proven and a factor demanded.
	//
	// Beyond what P3-03 step 7 asks for, and worth the row: an attacker holding
	// a WORKING password who is stopped by the factor step leaves no trace at
	// all unless they also guess wrong at least once. This is the line that
	// says a credential is already lost, which is the most actionable thing the
	// login path can tell an operator.
	EventMFAChallenged EventType = "user.mfa.challenged"

	// Recovery (P3-04), at elevated visibility.
	//
	// These two and `user.mfa.challenged` are the rows an incident review looks
	// for first (`docs/SECURITY/04`), because each means somebody reached an
	// account without the factor protecting it — or removed that factor for
	// somebody else. Neither payload ever carries a code, a hash of one, or the
	// batch a code could be recovered from.
	EventMFARecoveryUsed EventType = "user.mfa.recovery_used"
	EventMFACodesIssued  EventType = "user.mfa.codes_generated"
	EventMFAResetByAdmin EventType = "user.mfa.reset_by_admin"

	// The organization-wide mandate (P3-07).
	//
	// **Disabling is at least as important as enabling.** Somebody removing a
	// security control is what `docs/SECURITY/04` has an incident reviewer
	// search for, and a generic "settings changed" cannot answer it — which is
	// why these are their own types rather than a field inside
	// `organization.updated`.
	EventMFAMandateEnabled  EventType = "organization.mfa_required.enabled"
	EventMFAMandateDisabled EventType = "organization.mfa_required.disabled"

	// EventMFAEnrolmentForced is a user routed into enrolment because the
	// mandate left them no way past it.
	EventMFAEnrolmentForced EventType = "user.mfa.enrolment_forced"

	// EventMFAEnrolled is a factor that became usable.
	EventMFAEnrolled EventType = "user.mfa.enrolled"

	// Self-service factor management (P3-10). Started is recorded even when the
	// enrolment is never confirmed: a run of starts with no completion is what
	// somebody probing a stolen session's limits looks like. Removal is the one
	// an incident review searches for, because taking a factor off an account is
	// a favourite step in a takeover (P3-01 step 6).
	EventMFAEnrolmentStarted EventType = "user.mfa.enrolment_started"
	EventMFARemoved          EventType = "user.mfa.removed"

	// Login anomalies (P3-08).
	//
	// EventLoginAnomaly records every detection, notified or not, so the
	// false-positive rate can be measured before notifications are turned on
	// broadly — the card's own precondition. The payload names which signals
	// fired and a coarse location, never the full IP.
	EventLoginAnomaly EventType = "user.login.anomaly"

	// EventLoginReportedNotMe is the owner confirming a sign-in was not theirs.
	// Among the highest-signal rows in the log: a user saying, in so many words,
	// that somebody else has their credentials.
	EventLoginReportedNotMe EventType = "user.login.reported_not_me"

	// EventTokenIssued records a successful exchange at the token endpoint
	// (P1-07). The payload names the client, the grant and the scope, and
	// never a token — the whole point of the event is to reconstruct who was
	// given what authority, which needs none of the credentials themselves.
	EventTokenIssued EventType = "token.issued"

	EventTokenRevoked EventType = "token.revoked"

	// EventRefreshReuseDetected is a rotated refresh token presented again
	// (P3-06).
	//
	// One of the strongest theft signals this service can emit: it means a
	// refresh token exists in two places. The payload names the family, the
	// client and how many tokens the kill revoked — never a token and never a
	// hash.
	EventRefreshReuseDetected EventType = "token.refresh.reuse_detected"
	EventTokenReuse           EventType = "token.reuse_detected"
)

// User lifecycle (P1-19).
const (
	EventUserCreated     EventType = "user.created"
	EventUserUpdated     EventType = "user.updated"
	EventUserDeactivated EventType = "user.deactivated"
	EventUserInvited     EventType = "user.invited"
	// P1-19 completes the lifecycle. Reactivation is its own event rather than
	// an update, for the reason suspension is one on an organization: "who let
	// this account back in, and when" is asked during an incident, and
	// answering it should not require diffing two updates.
	EventUserReactivated EventType = "user.reactivated"

	// EventUserInviteAccepted marks the transition from invited to active,
	// which is also the moment the address is proven reachable (PG-18).
	EventUserInviteAccepted EventType = "user.invite_accepted"

	// EventPasswordChanged and EventPasswordResetSent already existed for
	// P1-02's policy work, and P1-19 uses them rather than adding a second
	// spelling of the same fact. Two constants for one event is how a console
	// filter and an alert rule end up matching different halves of the log.
	//
	// EventPasswordResetSent is written ONLY when a user was found. Writing one
	// for an unknown address would put every probed address into the audit
	// log — the enumeration list the endpoint exists to withhold, stored
	// durably and searchably.
	EventPasswordChanged   EventType = "user.password.changed"
	EventPasswordResetSent EventType = "user.password.reset_requested"

	// EventPasswordRejected records a password refused by policy or by the
	// breach corpus (P1-02). The payload names the rules, never the password.
	EventPasswordRejected EventType = "user.password.rejected"

	// EventPasswordBreachCheckSkipped records a password accepted without a
	// corpus check because the corpus could not be reached.
	//
	// This is the audit half of ADR-015. Failing open is defensible because
	// each occurrence leaves a record naming the user whose password was not
	// checked — which is what makes a later re-check possible, and what makes
	// "the breach check has been down for three weeks" a finding rather than
	// an archaeology project.
	EventPasswordBreachCheckSkipped EventType = "user.password.breach_check_skipped"

	// Authenticated account linking (P4-11). Payloads name provider and
	// identity row id only — never provider subject, email, code, or tokens.
	EventIdentityLinked   EventType = "user.identity.linked"
	EventIdentityUnlinked EventType = "user.identity.unlinked"
)

// Authorization (P2-01, P2-03, P4-01, P4-02).
const (
	EventRoleCreated  EventType = "role.created"
	EventRoleUpdated  EventType = "role.updated"
	EventRoleDeleted  EventType = "role.deleted"
	EventRoleAssigned EventType = "role.assigned"
	EventRoleRevoked  EventType = "role.revoked"

	EventProjectGrantCreated EventType = "project_grant.created"
	EventProjectGrantRevoked EventType = "project_grant.revoked"

	// Delegated roles (P4-02), written in the RECEIVING organization's log. Each
	// payload names both organizations, the Project Grant and the exact roles,
	// because "who could give that partner user manager, and through what" is
	// the question an investigation of delegated access starts with.
	EventDelegatedRoleAssigned EventType = "delegated_role.assigned"
	EventDelegatedRoleReplaced EventType = "delegated_role.replaced"
	EventDelegatedRoleRemoved  EventType = "delegated_role.removed"

	EventManagerRoleAssigned EventType = "manager_role.assigned"
	EventManagerRoleRevoked  EventType = "manager_role.revoked"
)

// Configuration and instance-level (P1-05, P1-16, P1-03, P0-08).
const (
	EventOrganizationCreated   EventType = "organization.created"
	EventOrganizationSuspended EventType = "organization.suspended"

	// EventOrganizationUpdated records a change to a tenant's name, domain or
	// settings (P1-16).
	//
	// Its payload carries the settings that changed WITH their new values,
	// like EventApplicationUpdated and for the same reason: "settings changed"
	// cannot answer the question the log exists for. If somebody with admin
	// access turns mfa_required off, this is the only place that shows it.
	EventOrganizationUpdated EventType = "organization.updated"

	// EventOrganizationReactivated is the inverse of suspended. Recorded
	// separately rather than as an update, because "who un-suspended this
	// tenant, and when" is a question asked during an incident and answering
	// it should not require diffing two updates.
	EventOrganizationReactivated EventType = "organization.reactivated"

	// EventOrganizationDeleted records a soft delete (P1-16).
	//
	// The organization row survives and so does its audit history — events has
	// no foreign key on org_id, deliberately (P0-12) — so this event remains
	// readable through the instance audit log after the tenant is gone.
	EventOrganizationDeleted EventType = "organization.deleted"
	EventPolicyUpdated       EventType = "policy.updated"
	EventPolicyActivated     EventType = "policy.activated"

	// Projects (P1-17). A project is a container, so its lifecycle is short:
	// created, renamed, deleted. A rename to the same name writes nothing —
	// an audit log full of "renamed Billing to Billing" is one nobody reads.
	EventProjectCreated EventType = "project.created"
	EventProjectUpdated EventType = "project.updated"
	EventProjectDeleted EventType = "project.deleted"

	EventApplicationCreated       EventType = "application.created"
	EventApplicationSecretRotated EventType = "application.secret_rotated"
	EventApplicationDeleted       EventType = "application.deleted"

	// EventApplicationUpdated records a change to a registered client (P1-05).
	//
	// Its payload carries redirect URI changes WITH their values, unlike most
	// audit payloads. They are not secret, and an entry saying "redirect_uris
	// changed" without saying to what cannot answer the question it exists
	// for: if an attacker with admin access widens a redirect URI, this log is
	// the only place that shows it.
	EventApplicationUpdated EventType = "application.updated"

	EventSigningKeyRotated EventType = "signing_key.rotated"

	// EventInstanceScopedAccess records a use of the cross-tenant database
	// path. docs/PLAN/08 Part B requires that path to be auditable, not merely
	// possible.
	EventInstanceScopedAccess EventType = "instance.scoped_access"
)

// Event is one audit record.
type Event struct {
	// OrgID is the owning tenant. Empty means instance-level: an action that
	// belongs to no single organization, such as signing key rotation.
	OrgID string

	// ActorUserID is who did it. Empty is legitimate and common — a failed
	// login against an address that does not exist has no authenticated actor,
	// and neither does a scheduled job.
	ActorUserID string

	Type EventType

	// Payload carries the detail. It is redacted before storage using the same
	// rules as the logger (P0-09): an audit log that records a password
	// attempt is a credential store, and it is one with a longer retention
	// than the logs.
	Payload map[string]any

	// IP and RequestID tie the event to the request that caused it, which is
	// what makes an incident timeline reconstructable.
	IP        string
	RequestID string
}

// Observer receives maintenance outcomes, so the metrics package does not have
// to be imported here and this package stays usable without it.
type Observer interface {
	// PartitionRunway reports how many months of runway remain.
	PartitionRunway(months int)
	// PartitionMaintenanceFailed reports a failed run.
	PartitionMaintenanceFailed()
}

// Writer records events.
type Writer struct {
	db  *postgres.DB
	log *slog.Logger

	// observer is optional; nil means metrics are not wired.
	observer Observer

	// forwarder ships events to an external SIEM. docs/PLAN/09 § Audit says the log
	// should "ideally" be forwarded; this is the seam, a no-op until P5-08
	// wires a real one.
	forwarder Forwarder

	WebhookHook func(ctx context.Context, tx *postgres.Tx, orgID string, eventID int64, createdAt time.Time, eventType EventType) error
}

// Forwarder ships an event beyond this database.
//
// An audit log that lives only in the database it audits is one an attacker
// with database access can reason about. Forwarding puts a copy somewhere they
// would have to compromise separately (docs/SECURITY/02 §19).
type Forwarder interface {
	Forward(ctx context.Context, e Event) error
}

// NewWriter builds a Writer. Pass nil for forwarder until one exists.
func NewWriter(db *postgres.DB, log *slog.Logger, forwarder Forwarder) *Writer {
	return &Writer{db: db, log: log, forwarder: forwarder}
}

// SetObserver wires maintenance reporting. Set once at startup.
func (w *Writer) SetObserver(o Observer) { w.observer = o }

// Write records an event inside an existing transaction.
//
// This is the primary entry point, and taking a *postgres.Tx rather than
// opening its own transaction is the whole design decision (ADR-012):
//
// The event commits with the action that caused it. A role assignment that
// succeeds without its audit record, or an audit record for an assignment that
// rolled back, both produce a log that cannot be trusted — and a log that
// cannot be trusted is worse than no log, because decisions get made from it.
//
// The cost is real and accepted: if the audit write fails, the action fails.
// For an identity provider that is the right trade. docs/PLAN/09 requires every
// permission-changing event to be captured, and "captured unless the insert
// happened to fail" is not that.
func (w *Writer) Write(ctx context.Context, tx *postgres.Tx, e Event) error {
	if e.Type == "" {
		return errors.New("audit: event type is required")
	}

	// The tenant of the transaction wins over whatever the caller passed. A
	// mismatch would be refused by row-level security anyway, but failing here
	// gives an error that names the problem instead of a policy violation that
	// does not.
	if !tx.IsInstanceScoped() {
		if e.OrgID != "" && e.OrgID != tx.OrgID() {
			return fmt.Errorf("audit: event org %q does not match the transaction's tenant %q",
				e.OrgID, tx.OrgID())
		}
		e.OrgID = tx.OrgID()
	} else if e.OrgID != "" {
		return fmt.Errorf("audit: event carries org %q but the transaction is instance-scoped", e.OrgID)
	}

	payload, err := redactPayload(e.Payload)
	if err != nil {
		return fmt.Errorf("audit: encode payload: %w", err)
	}

	const q = `
		INSERT INTO events (org_id, actor_user_id, event_type, payload, ip, request_id)
		VALUES (NULLIF($1,'')::uuid, NULLIF($2,'')::uuid, $3, $4::jsonb, NULLIF($5,'')::inet, NULLIF($6,''))
		RETURNING id, created_at`

	requestID := e.RequestID
	if requestID == "" {
		requestID = observability.RequestIDFromContext(ctx)
	}

	var eventID int64
	var createdAt time.Time
	if err := tx.QueryRow(ctx, q, e.OrgID, e.ActorUserID, string(e.Type), payload, e.IP, requestID).Scan(&eventID, &createdAt); err != nil {
		return fmt.Errorf("audit: write %s: %w", e.Type, err)
	}
	if w.WebhookHook != nil && !tx.IsInstanceScoped() {
		if err := w.WebhookHook(ctx, tx, e.OrgID, eventID, createdAt, e.Type); err != nil {
			return fmt.Errorf("audit: enqueue webhook for %s: %w", e.Type, err)
		}
	}

	w.forward(ctx, e)
	return nil
}

// WriteStandalone records an event that has no surrounding transaction.
//
// A failed login is the motivating case: nothing else is being written, so
// there is no business transaction for the event to join. It still needs a
// transaction of its own, because the tenant context RLS reads is set with
// SET LOCAL (P0-08).
func (w *Writer) WriteStandalone(ctx context.Context, e Event) error {
	if e.OrgID == "" {
		return errors.New("audit: WriteStandalone requires an org; use WriteInstanceLevel for instance events")
	}
	return w.db.WithTenant(ctx, e.OrgID, func(tx *postgres.Tx) error {
		return w.Write(ctx, tx, e)
	})
}

// WriteInstanceLevel records an event belonging to no single organization.
//
// Signing key rotation and cross-tenant database access are the cases. These
// rows have a NULL org_id and are visible only from the instance-scoped path
// (migration 000008).
func (w *Writer) WriteInstanceLevel(ctx context.Context, reason string, e Event) error {
	e.OrgID = ""
	return w.db.WithInstanceScope(ctx, reason, func(tx *postgres.Tx) error {
		return w.Write(ctx, tx, e)
	})
}

// forward ships the event onward, without letting a forwarding failure fail
// the action.
//
// This is the opposite trade from the database write, deliberately. The
// database copy is the record of truth and must commit with the action; the
// forwarded copy is a convenience for an external system, and an unreachable
// SIEM must not be able to stop logins from working. The failure is logged so
// it is visible rather than silent.
func (w *Writer) forward(ctx context.Context, e Event) {
	if w.forwarder == nil {
		return
	}
	if err := w.forwarder.Forward(ctx, e); err != nil {
		w.log.LogAttrs(ctx, slog.LevelWarn, "audit forwarding failed",
			slog.String("event_type", string(e.Type)),
			slog.String("error", err.Error()),
		)
	}
}

// redactPayload applies the logger's rules to the payload before storage.
//
// Redaction happens here rather than at the call sites because a call site
// that forgets produces a credential sitting in an append-only table that
// nothing can delete — the append-only guarantee makes a mistake permanent.
func redactPayload(p map[string]any) ([]byte, error) {
	if p == nil {
		return []byte(`{}`), nil
	}

	clean := make(map[string]any, len(p))
	for k, v := range p {
		if observability.IsSensitiveKey(k) {
			clean[k] = observability.Redacted
			continue
		}
		if nested, ok := v.(map[string]any); ok {
			b, err := redactPayload(nested)
			if err != nil {
				return nil, err
			}
			var m map[string]any
			if err := json.Unmarshal(b, &m); err != nil {
				return nil, err
			}
			clean[k] = m
			continue
		}
		clean[k] = v
	}
	return json.Marshal(clean)
}

// --- Reading ----------------------------------------------------------------

// Record is a stored event, as read back.
type Record struct {
	ID          int64
	OrgID       string
	ActorUserID string
	Type        EventType
	Payload     map[string]any
	IP          string
	RequestID   string
	CreatedAt   time.Time
}

// Filter narrows a query. The zero value matches everything in the tenant.
type Filter struct {
	Types  []EventType
	Actor  string
	After  time.Time
	Before time.Time

	// Limit caps the page. Zero means DefaultLimit; anything above MaxLimit is
	// clamped, because an unbounded query against a table designed to grow
	// without bound is a denial of service against the database.
	Limit int

	// Cursor is the ID to read before, for descending pagination. Keyset
	// rather than OFFSET: OFFSET on a large table scans and discards, and it
	// skips or repeats rows when new events arrive mid-pagination — which they
	// constantly do here.
	Cursor int64
}

// Pagination bounds.
const (
	DefaultLimit = 50
	MaxLimit     = 500
)

// Query reads events for the transaction's tenant, newest first.
//
// Row-level security does the tenant filtering (P0-08), so this deliberately
// adds no org_id predicate: doing so would imply the filtering lives here,
// and someone would eventually remove it as redundant.
func (w *Writer) Query(ctx context.Context, tx *postgres.Tx, f Filter) ([]Record, int64, error) {
	limit := f.Limit
	if limit <= 0 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}

	q := `
		SELECT id, COALESCE(org_id::text,''), COALESCE(actor_user_id::text,''),
		       event_type, payload, COALESCE(host(ip),''), COALESCE(request_id,''), created_at
		FROM events
		WHERE ($1::bigint IS NULL OR id < $1)
		  AND ($2::text[] IS NULL OR event_type = ANY($2))
		  AND ($3::uuid IS NULL OR actor_user_id = $3)
		  AND ($4::timestamptz IS NULL OR created_at >= $4)
		  AND ($5::timestamptz IS NULL OR created_at < $5)
		ORDER BY created_at DESC, id DESC
		LIMIT $6`

	var cursor any
	if f.Cursor > 0 {
		cursor = f.Cursor
	}
	var types any
	if len(f.Types) > 0 {
		ts := make([]string, len(f.Types))
		for i, t := range f.Types {
			ts[i] = string(t)
		}
		types = ts
	}
	var actor, after, before any
	if f.Actor != "" {
		actor = f.Actor
	}
	if !f.After.IsZero() {
		after = f.After
	}
	if !f.Before.IsZero() {
		before = f.Before
	}

	rows, err := tx.Query(ctx, q, cursor, types, actor, after, before, limit+1)
	if err != nil {
		return nil, 0, fmt.Errorf("audit: query: %w", err)
	}
	defer rows.Close()

	out := make([]Record, 0, limit)
	for rows.Next() {
		var r Record
		var payload []byte
		if err := rows.Scan(&r.ID, &r.OrgID, &r.ActorUserID, &r.Type, &payload,
			&r.IP, &r.RequestID, &r.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("audit: scan: %w", err)
		}
		if len(payload) > 0 {
			_ = json.Unmarshal(payload, &r.Payload)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("audit: iterate: %w", err)
	}

	// One row beyond the limit was requested purely to detect a next page
	// without a second COUNT query.
	var next int64
	if len(out) > limit {
		out = out[:limit]
		next = out[len(out)-1].ID
	}

	return out, next, nil
}

// --- Partition maintenance --------------------------------------------------

// EnsurePartitions creates the events partitions for the coming months.
//
// This exists because its absence is a scheduled outage. When the last
// partition's range ends, every INSERT into events fails — and since every
// security-sensitive action writes an audit event (docs/PLAN/09 § Audit), every
// such action fails with it. At midnight on the first of a month, with no
// deploy and no code change to point at.
//
// Called at startup and daily by Run.
func (w *Writer) EnsurePartitions(ctx context.Context, monthsAhead int) error {
	return w.db.WithInstanceScope(ctx, "audit: ensure events partitions exist", func(tx *postgres.Tx) error {
		rows, err := tx.Query(ctx, `SELECT * FROM ensure_events_partitions_ahead($1)`, monthsAhead)
		if err != nil {
			return fmt.Errorf("ensure partitions: %w", err)
		}
		defer rows.Close()

		var created []string
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				return err
			}
			created = append(created, name)
		}
		if err := rows.Err(); err != nil {
			return err
		}

		w.log.LogAttrs(ctx, slog.LevelInfo, "events partitions ensured",
			slog.Int("months_ahead", monthsAhead),
			slog.Any("partitions", created),
		)

		// Report the runway actually present rather than the runway requested.
		// If partition creation silently stopped working, the gauge drifts
		// toward zero weeks before the month boundary where it becomes an
		// outage — which is the whole reason this metric exists (P0-12).
		if w.observer != nil {
			w.observer.PartitionRunway(len(created) - 1)
		}
		return nil
	})
}

// Run maintains partitions until ctx is cancelled.
//
// Daily rather than monthly: a monthly tick that fires while the service
// happens to be down has to wait a month for its next chance, and monthsAhead
// runway is what covers the gap. Daily makes a missed tick unremarkable.
func (w *Writer) Run(ctx context.Context, monthsAhead int) {
	if err := w.EnsurePartitions(ctx, monthsAhead); err != nil {
		// Not fatal at startup: the current month's partition already exists,
		// so the service works today. Failing to boot over a maintenance task
		// would turn a future problem into an immediate outage.
		w.log.LogAttrs(ctx, slog.LevelError, "initial partition maintenance failed",
			slog.String("error", err.Error()))
		if w.observer != nil {
			w.observer.PartitionMaintenanceFailed()
		}
	}

	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := w.EnsurePartitions(ctx, monthsAhead); err != nil {
				w.log.LogAttrs(ctx, slog.LevelError, "partition maintenance failed",
					slog.String("error", err.Error()))
				if w.observer != nil {
					w.observer.PartitionMaintenanceFailed()
				}
			}
		}
	}
}
