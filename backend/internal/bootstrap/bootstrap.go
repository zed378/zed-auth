// Package bootstrap provisions the first administrator through an owner-only
// operator command. It is never wired into the HTTP service.
package bootstrap

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/authn"
	"github.com/zed378/zed-auth/backend/internal/oauth/client"
	"github.com/zed378/zed-auth/backend/internal/organization"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
	"github.com/zed378/zed-auth/backend/internal/user"
)

// Options has no password input. RequireMFA is set true by the command default.
type Options struct {
	Email, Organization, DisplayName, ConsoleURL, Issuer, MFASealKeyRef string
	RequireMFA, ReissueLink                                             bool
}

// Result contains committed identifiers. The credential is private so normal
// formatting and JSON encoding cannot accidentally disclose it.
type Result struct {
	InstanceID, OrganizationID, UserID, ProjectID, ClientID string
	ExpiresAt                                               time.Time
	link                                                    string
}

func (r Result) Format(f fmt.State, verb rune) {
	fmt.Fprint(f, "bootstrap.Result{credential:[REDACTED]}")
}

// WriteOutput deliberately discloses the link once to the operator's stdout.
func (r Result) WriteOutput(w io.Writer) error {
	_, err := fmt.Fprintf(w, "instance_id: %s\norganization_id: %s\nuser_id: %s\nproject_id: %s\nconsole_client_id: %s\nexpires_at: %s\nset_password_url: %s\n", r.InstanceID, r.OrganizationID, r.UserID, r.ProjectID, r.ClientID, r.ExpiresAt.UTC().Format(time.RFC3339), r.link)
	return err
}

// Validate normalizes inputs before any database access. Errors never echo input.
func Validate(o Options) (Options, error) {
	if controls(o.Email) {
		return Options{}, errors.New("invalid email; supply an address without control characters")
	}
	email, err := user.ValidateEmail(o.Email)
	if err != nil {
		return Options{}, errors.New("invalid email; supply an invitation email address")
	}
	o.Email = authn.NormaliseEmail(email)
	o.Issuer, err = origin(o.Issuer)
	if err != nil {
		return Options{}, errors.New("invalid AUTH_ISSUER; use HTTPS or loopback HTTP without credentials, path, query or fragment")
	}
	if o.ReissueLink {
		return o, nil
	}
	for _, v := range []struct {
		value *string
		max   int
		label string
	}{{&o.Organization, organization.MaxNameLength, "organization"}, {&o.DisplayName, user.MaxDisplayNameLength, "display name"}} {
		if controls(*v.value) {
			return Options{}, fmt.Errorf("invalid %s; remove control characters", v.label)
		}
		*v.value = strings.TrimSpace(*v.value)
		if *v.value == "" || len(*v.value) > v.max {
			return Options{}, fmt.Errorf("invalid %s; supply a non-empty name of at most %d bytes", v.label, v.max)
		}
	}
	o.ConsoleURL, err = origin(o.ConsoleURL)
	if err != nil {
		return Options{}, errors.New("invalid console URL; use HTTPS or loopback HTTP without credentials, path, query or fragment")
	}
	if o.RequireMFA && strings.TrimSpace(o.MFASealKeyRef) == "" {
		return Options{}, errors.New("MFA requires AUTH_MFA_SEAL_KEY_REF; set the key or pass -require-mfa=false")
	}
	if err := consoleApplication(o.ConsoleURL).Validate(); err != nil {
		return Options{}, errors.New("invalid console registration; supply a supported console origin")
	}
	return o, nil
}

func controls(s string) bool { return strings.ContainsFunc(s, unicode.IsControl) }

func origin(raw string) (string, error) {
	if controls(raw) || strings.ContainsAny(raw, "?#*") {
		return "", errors.New("invalid origin")
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.RawPath != "" || (u.Path != "" && u.Path != "/") {
		return "", errors.New("invalid origin")
	}
	return client.ValidateAllowedOrigin(strings.TrimSuffix(raw, "/"))
}

func consoleApplication(base string) client.Application {
	return client.Application{Name: "console", Type: client.TypeSPA, RedirectURIs: []string{base + "/auth/callback", base + "/auth/silent"}, PostLogoutRedirectURIs: []string{base, base + "/"}, AllowedOrigins: []string{base}, GrantTypes: []string{client.GrantAuthorizationCode, client.GrantRefreshToken}}
}

// Run executes one atomic owner-only bootstrap or link reissue. On every error
// the result is empty; driver errors are intentionally not exposed to callers.
func Run(ctx context.Context, db *postgres.DB, options Options) (Result, error) {
	o, err := Validate(options)
	if err != nil {
		return Result{}, err
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	writer := audit.NewWriter(db, log, nil)
	var result Result
	err = db.WithInstanceScope(ctx, "operator bootstrap-admin", func(tx *postgres.Tx) error {
		// One key shared by bootstrap and reissue. READ COMMITTED gives a waiter a
		// fresh snapshot after the previous operator transaction commits.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(73462819522026)`); err != nil {
			return err
		}
		// Compare exact ownership, not superuser/BYPASSRLS/membership privileges.
		// Missing relations fail closed with a migration-specific next action.
		var owned bool
		err := tx.QueryRow(ctx, `SELECT count(*) = 8 AND coalesce(bool_and(c.relowner = (SELECT oid FROM pg_roles WHERE rolname = current_user)),false)
   FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
   WHERE n.nspname='public' AND c.relkind IN ('r','p')
   AND c.relname IN ('instances','organizations','users','manager_roles','projects','applications','user_tokens','events')`).Scan(&owned)
		if err != nil {
			return err
		}
		if !owned {
			return errors.New("schema owner required; apply migrations and use the table owner's AUTH_MIGRATE_DSN")
		}
		// Prevent concurrent ordinary inserts/updates from changing the emptiness or
		// reissue predicates while this owner transaction is running.
		if _, err := tx.Exec(ctx, `LOCK TABLE instances, organizations, users, manager_roles IN SHARE ROW EXCLUSIVE MODE`); err != nil {
			return err
		}
		var instances int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM instances`).Scan(&instances); err != nil {
			return err
		}
		if instances > 1 {
			return errors.New("multiple instances found; select a fresh single-instance database")
		}
		if o.ReissueLink {
			return reissue(ctx, tx, writer, o, &result)
		}
		var used bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users) OR EXISTS(SELECT 1 FROM organizations) OR EXISTS(SELECT 1 FROM manager_roles)`).Scan(&used); err != nil {
			return err
		}
		if used {
			return errors.New("deployment is already in use; bootstrap requires no users, organizations or manager roles")
		}
		if instances == 0 {
			if err := tx.QueryRow(ctx, `INSERT INTO instances(name) VALUES ('default') RETURNING id`).Scan(&result.InstanceID); err != nil {
				return err
			}
			if err := record(ctx, writer, tx, "instance.created", "instance_id", result.InstanceID); err != nil {
				return err
			}
		} else if err := tx.QueryRow(ctx, `SELECT id FROM instances`).Scan(&result.InstanceID); err != nil {
			return err
		}
		// Allocate the tenant ID before inserting its row so every tenant write
		// uses the same tenant view, without releasing the outer locks or commit.
		if err := tx.QueryRow(ctx, `SELECT gen_random_uuid()`).Scan(&result.OrganizationID); err != nil {
			return err
		}
		return tx.WithTenant(ctx, result.OrganizationID, func(tenant *postgres.Tx) error {
			if _, err := tenant.Exec(ctx, `INSERT INTO organizations(id,instance_id,name) VALUES ($1,$2,$3)`, result.OrganizationID, result.InstanceID, o.Organization); err != nil {
				return err
			}
			now := time.Now().UTC()
			if o.RequireMFA {
				// Bootstrap has no existing members to migrate: its first owner
				// must enrol immediately. Keep the ordinary stamping path, with
				// its grace already exhausted; API mandates retain their grace.
				patch, err := organization.StampMandate(nil, []byte(`{"mfa_required":true}`), now.Add(-authn.MFAGracePeriod))
				if err != nil {
					return err
				}
				if _, err := tenant.Exec(ctx, `UPDATE organizations SET settings=settings || $2::jsonb WHERE id=$1`, result.OrganizationID, string(patch)); err != nil {
					return err
				}
			}
			if err := record(ctx, writer, tenant, audit.EventOrganizationCreated, "organization_id", result.OrganizationID); err != nil {
				return err
			}
			if o.RequireMFA {
				if err := writer.Write(ctx, tenant, audit.Event{Type: audit.EventMFAMandateEnabled, Payload: map[string]any{"organization_id": result.OrganizationID, "initiator": "operator", "grace_ends_at": now.Format(time.RFC3339)}}); err != nil {
					return err
				}
			}
			users := user.NewStore()
			u, err := users.Create(ctx, tenant, o.Email, "", o.DisplayName)
			if err != nil {
				return err
			}
			result.UserID = u.ID
			if err := record(ctx, writer, tenant, audit.EventUserCreated, "user_id", u.ID); err != nil {
				return err
			}
			for _, role := range []struct{ name, scope string }{{"INSTANCE_OWNER", result.InstanceID}, {"ORG_OWNER", result.OrganizationID}} {
				var id string
				if err := tenant.QueryRow(ctx, `INSERT INTO manager_roles(user_id,role,scope_id) VALUES ($1,$2,$3) RETURNING id`, u.ID, role.name, role.scope).Scan(&id); err != nil {
					return err
				}
				if err := writer.Write(ctx, tenant, audit.Event{Type: "manager_role.assigned", Payload: map[string]any{"manager_role_id": id, "user_id": u.ID, "role": role.name, "scope_id": role.scope}}); err != nil {
					return err
				}
			}
			if err := tenant.QueryRow(ctx, `INSERT INTO projects(org_id,name) VALUES ($1,'console') RETURNING id`, result.OrganizationID).Scan(&result.ProjectID); err != nil {
				return err
			}
			if err := record(ctx, writer, tenant, audit.EventProjectCreated, "project_id", result.ProjectID); err != nil {
				return err
			}
			app := consoleApplication(o.ConsoleURL)
			app.OrgID = result.OrganizationID
			app.ProjectID = result.ProjectID
			rec, _, err := client.NewStore(writer).Create(ctx, tenant, app, "")
			if err != nil {
				return err
			}
			result.ClientID = rec.ID
			if err := issue(ctx, tenant, writer, o.Issuer, &result, now); err != nil {
				return err
			}
			return record(ctx, writer, tenant, "bootstrap.completed", "user_id", u.ID)
		})
	})
	if err != nil {
		// Only our fixed operator-facing refusals survive; never driver detail,
		// which may contain parameter values or connection credentials.
		switch err.Error() {
		case "schema owner required; apply migrations and use the table owner's AUTH_MIGRATE_DSN",
			"multiple instances found; select a fresh single-instance database",
			"deployment is already in use; bootstrap requires no users, organizations or manager roles",
			"reissue refused; use an invited INSTANCE_OWNER who has never set a password":
			return Result{}, err
		}
		return Result{}, errors.New("bootstrap transaction failed; verify migrations, owner credentials and database availability before retrying")
	}
	return result, nil
}

func record(ctx context.Context, w *audit.Writer, tx *postgres.Tx, kind audit.EventType, key, id string) error {
	return w.Write(ctx, tx, audit.Event{Type: kind, Payload: map[string]any{key: id, "initiator": "operator"}})
}

func issue(ctx context.Context, tx *postgres.Tx, w *audit.Writer, issuer string, r *Result, now time.Time) error {
	token, err := user.NewStore().IssueToken(ctx, tx, r.UserID, user.PurposeInvite, time.Hour, now)
	if err != nil {
		return err
	}
	r.ExpiresAt = token.ExpiresAt
	r.link = strings.TrimRight(issuer, "/") + "/password/set?token=" + url.QueryEscape(token.Plaintext)
	return record(ctx, w, tx, audit.EventUserInvited, "user_id", r.UserID)
}

func reissue(ctx context.Context, tx *postgres.Tx, w *audit.Writer, o Options, r *Result) error {
	// Email is unique only within a tenant. Never choose an arbitrary account
	// when the same address belongs to several organizations.
	var matches int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM users WHERE lower(email)=$1`, o.Email).Scan(&matches); err != nil {
		return err
	}
	if matches != 1 {
		return errors.New("reissue refused; use an invited INSTANCE_OWNER who has never set a password")
	}
	// Only resolve identity across tenants. The table locks keep this lookup
	// and the tenant-scoped eligibility check stable until the outer commit.
	if err := tx.QueryRow(ctx, `SELECT id,org_id FROM users WHERE lower(email)=$1`, o.Email).Scan(&r.UserID, &r.OrganizationID); err != nil {
		return err
	}
	return tx.WithTenant(ctx, r.OrganizationID, func(tenant *postgres.Tx) error {
		// password_changed_at remains set even when a password is cleared. NULL
		// hash alone would permit takeover of somebody who used to have one.
		err := tenant.QueryRow(ctx, `SELECT o.instance_id FROM users u
  JOIN organizations o ON o.id=u.org_id JOIN instances i ON i.id=o.instance_id
  WHERE u.id=$1 AND u.org_id=$2 AND u.password_hash IS NULL AND u.password_changed_at IS NULL
  AND u.status='invited' AND o.deleted_at IS NULL AND o.status='active'
  AND EXISTS(SELECT 1 FROM manager_roles m WHERE m.user_id=u.id AND m.role='INSTANCE_OWNER' AND m.scope_id=i.id)
  FOR UPDATE OF u`, r.UserID, r.OrganizationID).Scan(&r.InstanceID)
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("reissue refused; use an invited INSTANCE_OWNER who has never set a password")
		}
		if err != nil {
			return err
		}
		if err := issue(ctx, tenant, w, o.Issuer, r, time.Now().UTC()); err != nil {
			return err
		}
		return record(ctx, w, tenant, "bootstrap.link_reissued", "user_id", r.UserID)
	})
}
