//go:build integration

package client

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/zed378/zed-auth/backend/internal/audit"
	"github.com/zed378/zed-auth/backend/internal/config"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
	"github.com/zed378/zed-auth/backend/internal/testsupport"
)

func TestMain(m *testing.M) { os.Exit(testsupport.StartForPackage(m)) }

func discard() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// openApp connects as the runtime role, not the owner.
//
// The service registers applications as auth_app, so the test does too. Run as
// the owner it would pass against a schema where the runtime role cannot touch
// `applications` at all, and the first symptom would be production.
func openApp(t *testing.T, stack *testsupport.Stack) *postgres.DB {
	t.Helper()

	db, err := postgres.Open(context.Background(), config.PostgresConfig{
		DSN:             stack.AppDSN,
		MaxOpenConns:    4,
		MaxIdleConns:    2,
		ConnMaxLifetime: time.Minute,
	}, discard())
	if err != nil {
		t.Fatalf("opening the app connection: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

type fixture struct {
	db      *postgres.DB
	store   *Store
	factory *testsupport.Factory
	orgID   string
	project string
}

func setup(t *testing.T) fixture {
	t.Helper()

	stack := testsupport.Start(t)
	testsupport.Truncate(t, stack)

	factory := testsupport.NewFactory(t, stack)
	orgID := factory.Organization(factory.Instance())

	var projectID string
	factory.QueryRow(&projectID,
		`INSERT INTO projects (org_id, name) VALUES ($1, $2) RETURNING id`, orgID, "billing")

	db := openApp(t, stack)

	return fixture{
		db:      db,
		store:   NewStore(audit.NewWriter(db, discard(), nil)),
		factory: factory,
		orgID:   orgID,
		project: projectID,
	}
}

func (f fixture) tx(t *testing.T, fn func(*postgres.Tx) error) error {
	t.Helper()
	return f.db.WithTenant(context.Background(), f.orgID, fn)
}

func (f fixture) webApp(name string) Application {
	return Application{
		OrgID:        f.orgID,
		ProjectID:    f.project,
		Name:         name,
		Type:         TypeWeb,
		GrantTypes:   []string{GrantAuthorizationCode, GrantRefreshToken},
		RedirectURIs: []string{"https://app.example.com/cb"},
	}
}

// --- the secret never reaches the row ---------------------------------------

// P1-05 DoD item 2: only the hash exists in the database, verified by direct
// inspection.
//
// The inspection is the point. Asserting that Get() does not return a secret
// only tests the read path; reading the raw column is what proves the
// plaintext was never written in the first place.
func TestOnlyTheHashIsStored(t *testing.T) {
	f := setup(t)

	var rec Record
	var secret Secret
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		rec, secret, err = f.store.Create(context.Background(), tx, f.webApp("billing"), "")
		return err
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	plaintext := secret.Reveal()
	if plaintext == "" {
		t.Fatal("no secret was issued for a confidential client")
	}

	// The whole row, as text. Not just the secret column: if the plaintext
	// ever leaked into `name`, or into a future column, this catches it.
	var dump string
	f.factory.QueryRow(&dump, `SELECT applications::text FROM applications WHERE id = $1`, rec.ID)

	if strings.Contains(dump, plaintext) {
		t.Error("the plaintext secret appears somewhere in the stored row")
	}
	if !strings.Contains(dump, Hash(plaintext)) {
		t.Error("the stored row does not contain the hash of the issued secret")
	}

	// And the audit event, which is the other place a secret classically ends
	// up — written by the same transaction, so it is on disk by now.
	var payloads string
	f.factory.QueryRow(&payloads,
		`SELECT COALESCE(string_agg(payload::text, ' '), '') FROM events WHERE org_id = $1`, f.orgID)

	if strings.Contains(payloads, plaintext) {
		t.Error("the plaintext secret appears in an audit payload")
	}
	if strings.Contains(payloads, Hash(plaintext)) {
		t.Error("the secret hash appears in an audit payload")
	}
}

// The control: the assertion above would pass if Create silently issued no
// secret, so the issued one must actually authenticate.
func TestTheIssuedSecretAuthenticates(t *testing.T) {
	f := setup(t)

	var rec Record
	var secret Secret
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		rec, secret, err = f.store.Create(context.Background(), tx, f.webApp("billing"), "")
		return err
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := f.tx(t, func(tx *postgres.Tx) error {
		_, err := f.store.Authenticate(context.Background(), tx, rec.ID, secret.Reveal(), time.Now())
		return err
	}); err != nil {
		t.Fatalf("the issued secret does not authenticate: %v", err)
	}

	// A wrong secret fails, so authentication is not simply returning success.
	other, _, _ := Generate()
	err := f.tx(t, func(tx *postgres.Tx) error {
		_, err := f.store.Authenticate(context.Background(), tx, rec.ID, other.Reveal(), time.Now())
		return err
	})
	if err == nil {
		t.Error("an unrelated secret authenticated")
	}
}

// --- public clients ---------------------------------------------------------

// P1-05 DoD item 4, and abuse case A-4. Belt and braces: the code refuses to
// issue one, and P0-07's CHECK constraint refuses to store one.
func TestPublicClientsGetNoSecret(t *testing.T) {
	f := setup(t)

	for _, typ := range []Type{TypeSPA, TypeNative} {
		t.Run(string(typ), func(t *testing.T) {
			app := f.webApp("public-" + string(typ))
			app.Type = typ
			if typ == TypeNative {
				app.RedirectURIs = []string{"http://127.0.0.1:8080/cb"}
			}

			var rec Record
			var secret Secret
			if err := f.tx(t, func(tx *postgres.Tx) error {
				var err error
				rec, secret, err = f.store.Create(context.Background(), tx, app, "")
				return err
			}); err != nil {
				t.Fatalf("Create: %v", err)
			}

			if !secret.IsZero() {
				t.Error("a secret was issued to a public client")
			}
			if rec.Credentials.HasSecret() {
				t.Error("a public client was stored with a secret hash")
			}

			// Rotation must refuse too, rather than quietly issuing the secret
			// the database would then reject.
			err := f.tx(t, func(tx *postgres.Tx) error {
				_, _, err := f.store.RotateSecret(
					context.Background(), tx, rec.ID, DefaultRotationOverlap, time.Now(), "")
				return err
			})
			if !errors.Is(err, ErrPublicClientSecret) {
				t.Errorf("rotating a public client's secret = %v, want ErrPublicClientSecret", err)
			}
		})
	}
}

// The database is the second line, and it must actually hold.
func TestTheDatabaseRefusesAPublicClientSecret(t *testing.T) {
	f := setup(t)

	_, hash, _ := Generate()
	err := f.tx(t, func(tx *postgres.Tx) error {
		_, err := tx.Exec(context.Background(), `
			INSERT INTO applications (org_id, project_id, name, type, client_secret_hash)
			VALUES ($1, $2, 'sneaky', 'spa', $3)`, f.orgID, f.project, hash)
		return err
	})
	if err == nil {
		t.Error("the database accepted a secret on an spa client; the CHECK constraint is not holding")
	}
}

// --- rotation through the database ------------------------------------------

func TestRotationThroughTheStore(t *testing.T) {
	f := setup(t)
	now := time.Now()

	var rec Record
	var first Secret
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		rec, first, err = f.store.Create(context.Background(), tx, f.webApp("billing"), "")
		return err
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	var second Secret
	var expires time.Time
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		second, expires, err = f.store.RotateSecret(
			context.Background(), tx, rec.ID, time.Hour, now, "")
		return err
	}); err != nil {
		t.Fatalf("RotateSecret: %v", err)
	}

	auth := func(secret string, at time.Time) error {
		return f.tx(t, func(tx *postgres.Tx) error {
			_, err := f.store.Authenticate(context.Background(), tx, rec.ID, secret, at)
			return err
		})
	}

	if err := auth(second.Reveal(), now); err != nil {
		t.Errorf("the new secret does not authenticate: %v", err)
	}
	if err := auth(first.Reveal(), now.Add(30*time.Minute)); err != nil {
		t.Errorf("the previous secret does not authenticate during its overlap: %v", err)
	}
	if err := auth(first.Reveal(), expires.Add(time.Second)); err == nil {
		t.Error("the previous secret still authenticates after the overlap expired")
	}
	if err := auth(second.Reveal(), expires.Add(time.Hour)); err != nil {
		t.Errorf("the new secret stopped working after the overlap: %v", err)
	}
}

// --- tenant isolation --------------------------------------------------------

// Abuse case A-11. Not-found rather than forbidden, because a "forbidden"
// confirms the row exists.
func TestApplicationsAreNotReadableAcrossTenants(t *testing.T) {
	f := setup(t)

	// A second tenant in the same instance, with its own application.
	var otherInstance string
	f.factory.QueryRow(&otherInstance, `SELECT instance_id FROM organizations WHERE id = $1`, f.orgID)
	otherOrg := f.factory.Organization(otherInstance)

	var otherProject string
	f.factory.QueryRow(&otherProject,
		`INSERT INTO projects (org_id, name) VALUES ($1, $2) RETURNING id`, otherOrg, "theirs")

	var theirs Record
	if err := f.db.WithTenant(context.Background(), otherOrg, func(tx *postgres.Tx) error {
		app := Application{
			OrgID: otherOrg, ProjectID: otherProject, Name: "theirs", Type: TypeWeb,
			GrantTypes: []string{GrantAuthorizationCode}, RedirectURIs: []string{"https://theirs.example/cb"},
		}
		var err error
		theirs, _, err = f.store.Create(context.Background(), tx, app, "")
		return err
	}); err != nil {
		t.Fatalf("creating the other tenant's application: %v", err)
	}

	// Our scope cannot see it.
	err := f.tx(t, func(tx *postgres.Tx) error {
		_, err := f.store.Get(context.Background(), tx, theirs.ID)
		return err
	})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("reading another tenant's application = %v, want ErrNotFound", err)
	}

	// The control: it IS readable in its own scope, so the failure above was
	// isolation rather than a missing row or a broken query.
	if err := f.db.WithTenant(context.Background(), otherOrg, func(tx *postgres.Tx) error {
		_, err := f.store.Get(context.Background(), tx, theirs.ID)
		return err
	}); err != nil {
		t.Fatalf("the other tenant cannot read its own application: %v", err)
	}
}

// --- audit -------------------------------------------------------------------

// P1-05 DoD item 5.
func TestLifecycleEventsAreAudited(t *testing.T) {
	f := setup(t)

	var rec Record
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		rec, _, err = f.store.Create(context.Background(), tx, f.webApp("billing"), "")
		return err
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := f.tx(t, func(tx *postgres.Tx) error {
		app := f.webApp("billing")
		app.RedirectURIs = []string{"https://app.example.com/cb", "https://app.example.com/cb2"}
		_, err := f.store.Update(context.Background(), tx, rec.ID, app, "")
		return err
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}

	if err := f.tx(t, func(tx *postgres.Tx) error {
		_, _, err := f.store.RotateSecret(context.Background(), tx, rec.ID, time.Hour, time.Now(), "")
		return err
	}); err != nil {
		t.Fatalf("RotateSecret: %v", err)
	}

	if err := f.tx(t, func(tx *postgres.Tx) error {
		return f.store.Delete(context.Background(), tx, rec.ID, "")
	}); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	var types string
	f.factory.QueryRow(&types,
		`SELECT string_agg(event_type, ',' ORDER BY id) FROM events WHERE org_id = $1`, f.orgID)

	for _, want := range []string{
		"application.created", "application.updated",
		"application.secret_rotated", "application.deleted",
	} {
		if !strings.Contains(types, want) {
			t.Errorf("no %s event was written; got: %s", want, types)
		}
	}
}

// A widened redirect URI must be visible in the audit log WITH its value.
// "redirect_uris changed" cannot answer the question the entry exists for.
func TestAWidenedRedirectURIIsVisibleInTheAuditLog(t *testing.T) {
	f := setup(t)

	var rec Record
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		rec, _, err = f.store.Create(context.Background(), tx, f.webApp("billing"), "")
		return err
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := f.tx(t, func(tx *postgres.Tx) error {
		app := f.webApp("billing")
		app.RedirectURIs = []string{"https://app.example.com/cb", "https://attacker.example/cb"}
		_, err := f.store.Update(context.Background(), tx, rec.ID, app, "")
		return err
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}

	var payload string
	f.factory.QueryRow(&payload,
		`SELECT payload::text FROM events WHERE org_id = $1 AND event_type = 'application.updated'`,
		f.orgID)

	if !strings.Contains(payload, "attacker.example") {
		t.Errorf("the added redirect URI is not in the audit payload: %s", payload)
	}
	if !strings.Contains(payload, "redirect_uris_before") {
		t.Errorf("the audit payload does not record what the URIs were before: %s", payload)
	}
}

// --- canonicalisation on the way in ------------------------------------------

// Registration stores the canonical form, which is what makes the exact
// comparison at authorization time predictable.
func TestRedirectURIsAreStoredCanonically(t *testing.T) {
	f := setup(t)

	app := f.webApp("billing")
	app.RedirectURIs = []string{"HTTPS://App.Example.COM/CB"}

	var rec Record
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		rec, _, err = f.store.Create(context.Background(), tx, app, "")
		return err
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	want := "https://app.example.com/CB"
	if len(rec.RedirectURIs) != 1 || rec.RedirectURIs[0] != want {
		t.Fatalf("stored redirect URIs = %v, want [%s]", rec.RedirectURIs, want)
	}
	if !rec.MatchesRedirectURI(want) {
		t.Error("the canonical form does not match itself")
	}
	if rec.MatchesRedirectURI("HTTPS://App.Example.COM/CB") {
		t.Error("the pre-canonical form still matches; comparison is not exact against the stored value")
	}
}

// --- the bootstrap lookup ---------------------------------------------------------

// ByClientID resolves a public client_id before a tenant is known, which is
// what /oauth/authorize needs. It goes through a SECURITY DEFINER function
// because `applications_tenant_isolation` matches nothing with no tenant set —
// the same wall sessions hit from the other direction.
func TestByClientIDResolvesWithoutATenant(t *testing.T) {
	f := setup(t)

	var rec Record
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		rec, _, err = f.store.Create(context.Background(), tx, f.webApp("billing"), "")
		return err
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// No transaction, no tenant scope — exactly how the authorize endpoint
	// calls it.
	got, err := f.store.ByClientID(context.Background(), f.db, rec.ID)
	if err != nil {
		t.Fatalf("ByClientID: %v", err)
	}

	if got.ID != rec.ID || got.OrgID != f.orgID {
		t.Errorf("resolved %+v, want the created application", got)
	}
	if len(got.RedirectURIs) != 1 || got.RedirectURIs[0] != "https://app.example.com/cb" {
		t.Errorf("redirect URIs = %v, want the registered one", got.RedirectURIs)
	}
	if !got.MatchesRedirectURI("https://app.example.com/cb") {
		t.Error("the resolved application does not match its own registered redirect URI")
	}
	if len(got.GrantTypes) == 0 {
		t.Error("grant types were lost; the authorize endpoint checks them")
	}
}

// The function returns no secret columns at all, so there is nothing for a
// caller to obtain even at owner privilege. That is the difference between "we
// remember not to return it" and "there is nothing to return".
func TestByClientIDCannotYieldASecret(t *testing.T) {
	f := setup(t)

	var rec Record
	var secret Secret
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		rec, secret, err = f.store.Create(context.Background(), tx, f.webApp("billing"), "")
		return err
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := f.store.ByClientID(context.Background(), f.db, rec.ID)
	if err != nil {
		t.Fatalf("ByClientID: %v", err)
	}

	// ByClientID returns an Application, not a Record, so there is no field on
	// the return type that could hold credential state. That is stronger than
	// remembering not to populate one: `got.Credentials` does not compile.
	if got.ID != rec.ID {
		t.Fatalf("resolved the wrong application: %+v", got)
	}

	// And the SQL function returns no secret column either, so this is a
	// property of the schema rather than of the Go mapping.
	var columns string
	f.factory.QueryRow(&columns,
		`SELECT string_agg(a.attname, ' ') FROM pg_proc p
		   JOIN unnest(p.proallargtypes, p.proargnames) WITH ORDINALITY AS a(typ, attname, ord) ON true
		  WHERE p.proname = 'application_by_client_id'`)
	if strings.Contains(columns, "secret") {
		t.Errorf("application_by_client_id returns a secret column: %s", columns)
	}
	_ = secret
}

func TestByClientIDOnAnUnknownID(t *testing.T) {
	f := setup(t)

	_, err := f.store.ByClientID(context.Background(),
		f.db, "00000000-0000-0000-0000-000000000000")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("ByClientID on an unknown id = %v, want ErrNotFound", err)
	}
}

// A client_id that is not a UUID is a stranger's typo, not a server failure: the
// token endpoint answers 401 and counts it against the address (BL-11).
func TestByClientIDOnAMalformedID(t *testing.T) {
	f := setup(t)

	for _, id := range []string{"", "unknown-client", "' OR 1=1 --", "00000000-0000-0000-0000-00000000000g"} {
		if _, err := f.store.ByClientID(context.Background(), f.db, id); !errors.Is(err, ErrNotFound) {
			t.Errorf("ByClientID(%q) = %v, want ErrNotFound", id, err)
		}
	}
}

// CredentialsFor takes the resolved application rather than a bare client_id,
// so the secret hash is read on the tenant-scoped path — which is why the
// bootstrap function does not need to return one.
func TestCredentialsForReadsTheSecretState(t *testing.T) {
	f := setup(t)

	var rec Record
	var secret Secret
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		rec, secret, err = f.store.Create(context.Background(), tx, f.webApp("billing"), "")
		return err
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	app, err := f.store.ByClientID(context.Background(), f.db, rec.ID)
	if err != nil {
		t.Fatalf("ByClientID: %v", err)
	}

	creds, err := f.store.CredentialsFor(context.Background(), f.db, app)
	if err != nil {
		t.Fatalf("CredentialsFor: %v", err)
	}

	if !creds.HasSecret() {
		t.Fatal("no secret state was returned for a confidential client")
	}
	if !creds.Verify(secret.Reveal(), time.Now()) {
		t.Error("the issued secret does not verify against the credentials read back")
	}
	if creds.Verify("wrong", time.Now()) {
		t.Error("an unrelated secret verified")
	}
}

// A public client has no secret state to read, and that must be reported as
// absence rather than as an error.
func TestCredentialsForAPublicClient(t *testing.T) {
	f := setup(t)

	spa := f.webApp("spa")
	spa.Type = TypeSPA

	var rec Record
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		rec, _, err = f.store.Create(context.Background(), tx, spa, "")
		return err
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	app, err := f.store.ByClientID(context.Background(), f.db, rec.ID)
	if err != nil {
		t.Fatalf("ByClientID: %v", err)
	}

	creds, err := f.store.CredentialsFor(context.Background(), f.db, app)
	if err != nil {
		t.Fatalf("CredentialsFor on a public client: %v", err)
	}
	if creds.HasSecret() {
		t.Error("a public client reported a secret")
	}
}

// --- P1-18's two additions ---------------------------------------------------

// GetInProject refuses an application in another project of the SAME
// organization.
//
// RLS cannot hold this boundary — both rows belong to one tenant, so
// `org_id = current_org_id()` is true for both. The predicate is the only
// thing separating them, which is why this test exists next to the query
// rather than only at the HTTP layer.
func TestGetInProjectRefusesAnotherProjectInTheSameOrganization(t *testing.T) {
	f := setup(t)

	var elsewhere string
	f.factory.QueryRow(&elsewhere,
		`INSERT INTO projects (org_id, name) VALUES ($1, $2) RETURNING id`, f.orgID, "elsewhere")

	var rec Record
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		rec, _, err = f.store.Create(context.Background(), tx, f.webApp("scoped"), "")
		return err
	}); err != nil {
		t.Fatalf("creating: %v", err)
	}

	// The same id, the wrong project.
	err := f.tx(t, func(tx *postgres.Tx) error {
		_, err := f.store.GetInProject(context.Background(), tx, rec.ID, elsewhere)
		return err
	})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound — the project predicate did nothing", err)
	}

	// The control: through its own project it reads back, so the refusal is
	// about the project rather than about the row being unreachable.
	if err := f.tx(t, func(tx *postgres.Tx) error {
		got, err := f.store.GetInProject(context.Background(), tx, rec.ID, f.project)
		if err != nil {
			return err
		}
		if got.ID != rec.ID {
			t.Errorf("got %s, want %s", got.ID, rec.ID)
		}
		return nil
	}); err != nil {
		t.Fatalf("reading through the right project: %v", err)
	}
}

// A list is scoped to its project and pages by (created_at, id).
func TestListIsScopedToItsProjectAndPages(t *testing.T) {
	f := setup(t)

	var elsewhere string
	f.factory.QueryRow(&elsewhere,
		`INSERT INTO projects (org_id, name) VALUES ($1, $2) RETURNING id`, f.orgID, "elsewhere")
	f.factory.Exec(
		`INSERT INTO applications (project_id, org_id, name, type) VALUES ($1, $2, 'theirs', 'api')`,
		elsewhere, f.orgID)

	for i := range 5 {
		if err := f.tx(t, func(tx *postgres.Tx) error {
			_, _, err := f.store.Create(context.Background(), tx,
				f.webApp("app-"+string(rune('a'+i))), "")
			return err
		}); err != nil {
			t.Fatalf("creating: %v", err)
		}
	}

	var page []Record
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		page, err = f.store.List(context.Background(), tx, f.project, time.Time{}, "", 10)
		return err
	}); err != nil {
		t.Fatalf("listing: %v", err)
	}

	if len(page) != 5 {
		t.Fatalf("%d applications, want 5", len(page))
	}
	for _, rec := range page {
		if rec.Name == "theirs" {
			t.Error("the list crossed a project boundary")
		}
	}

	// size+1 is how the caller learns there is another page: asking for two
	// returns three.
	var short []Record
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		short, err = f.store.List(context.Background(), tx, f.project, time.Time{}, "", 2)
		return err
	}); err != nil {
		t.Fatalf("listing a short page: %v", err)
	}
	if len(short) != 3 {
		t.Fatalf("a page of 2 returned %d rows, want 3 (size+1)", len(short))
	}

	// And continuing from the second row skips exactly what came before it.
	var next []Record
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		next, err = f.store.List(context.Background(), tx, f.project,
			short[1].CreatedAt, short[1].ID, 10)
		return err
	}); err != nil {
		t.Fatalf("continuing: %v", err)
	}
	if len(next) != 3 {
		t.Fatalf("%d rows after the cursor, want 3", len(next))
	}
	for _, rec := range next {
		if rec.ID == short[0].ID || rec.ID == short[1].ID {
			t.Errorf("%s was returned twice across the page boundary", rec.ID)
		}
	}
}

// A list in another tenant's project returns nothing, because RLS makes the
// rows invisible rather than because the predicate matched none.
func TestListCannotReachAnotherTenantsProject(t *testing.T) {
	f := setup(t)

	otherOrg := f.factory.Organization(f.factory.Instance())
	var theirProject string
	f.factory.QueryRow(&theirProject,
		`INSERT INTO projects (org_id, name) VALUES ($1, $2) RETURNING id`, otherOrg, "theirs")
	f.factory.Exec(
		`INSERT INTO applications (project_id, org_id, name, type) VALUES ($1, $2, 'theirs', 'api')`,
		theirProject, otherOrg)

	var page []Record
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		page, err = f.store.List(context.Background(), tx, theirProject, time.Time{}, "", 10)
		return err
	}); err != nil {
		t.Fatalf("listing: %v", err)
	}
	if len(page) != 0 {
		t.Fatalf("%d rows from another tenant's project", len(page))
	}

	// The control: the same query in the owning tenant sees the row, so the
	// empty page above is RLS rather than a query that matches nothing.
	if err := f.db.WithTenant(context.Background(), otherOrg, func(tx *postgres.Tx) error {
		theirs, err := f.store.List(context.Background(), tx, theirProject, time.Time{}, "", 10)
		if err != nil {
			return err
		}
		if len(theirs) != 1 {
			t.Errorf("the owning tenant sees %d rows, want 1", len(theirs))
		}
		return nil
	}); err != nil {
		t.Fatalf("listing as the owner: %v", err)
	}
}

// A validator's error is recognisable as a caller mistake, by sentinel.
//
// P1-18 first told these apart by matching on the error text and every one of
// them arrived at the API as a 500 — a string check standing in for a type.
func TestValidationErrorsCarryTheSentinel(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"a wildcard redirect URI", func() error {
			_, err := ValidateRedirectURI("https://*.example.com/cb", TypeWeb)
			return err
		}()},
		{"a removed grant type", ValidateGrantTypes(TypeWeb, []string{"implicit"})},
		{"a grant the type cannot use", ValidateGrantTypes(TypeSPA, []string{GrantClientCredentials})},
		{"a blank name", Application{Type: TypeWeb}.Validate()},
	} {
		if tc.err == nil {
			t.Fatalf("%s produced no error, so this case measures nothing", tc.name)
		}
		if !errors.Is(tc.err, ErrInvalid) {
			t.Errorf("%s: %v does not wrap ErrInvalid", tc.name, tc.err)
		}
	}

	// The control: an error that is NOT a caller mistake must not wrap it, or
	// the sentinel would turn every internal failure into a 400.
	if errors.Is(ErrNotFound, ErrInvalid) {
		t.Error("ErrNotFound wraps ErrInvalid")
	}
}

// An update canonicalises its redirect URIs, exactly as a create does.
//
// **Found by a mutation that survived.** Removing `canonicalise` from Update
// left every validation test passing, because Application.Validate already
// rejects a bad URI — so what the mutation actually removed was the
// canonicalisation, and nothing was checking it.
//
// The consequence is not theoretical. Redirect matching at authorize time is
// exact string comparison against the stored form (P1-05, and that is the
// whole design). A client updated with `HTTPS://App.Example.TEST/cb` would
// store a form that the browser's `https://app.example.test/cb` never equals,
// and the login would fail with an error naming neither.
func TestAnUpdateCanonicalisesItsRedirectURIsLikeACreate(t *testing.T) {
	f := setup(t)

	const mixed = "HTTPS://App.Example.TEST/CB"
	const want = "https://app.example.test/CB" // scheme and host lowered, path untouched

	// Create canonicalises — the baseline this update is compared against.
	created := f.webApp("created-mixed")
	created.RedirectURIs = []string{mixed}

	var fromCreate Record
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		fromCreate, _, err = f.store.Create(context.Background(), tx, created, "")
		return err
	}); err != nil {
		t.Fatalf("creating: %v", err)
	}
	if got := fromCreate.RedirectURIs[0]; got != want {
		t.Fatalf("create stored %q, want %q — the baseline is wrong", got, want)
	}

	// The same value through an update must land identically.
	var subject Record
	if err := f.tx(t, func(tx *postgres.Tx) error {
		var err error
		subject, _, err = f.store.Create(context.Background(), tx, f.webApp("updated-mixed"), "")
		return err
	}); err != nil {
		t.Fatalf("creating the subject: %v", err)
	}

	var fromUpdate Record
	if err := f.tx(t, func(tx *postgres.Tx) error {
		change := f.webApp("updated-mixed")
		change.RedirectURIs = []string{mixed}
		var err error
		fromUpdate, err = f.store.Update(context.Background(), tx, subject.ID, change, "")
		return err
	}); err != nil {
		t.Fatalf("updating: %v", err)
	}

	if got := fromUpdate.RedirectURIs[0]; got != want {
		t.Errorf("update stored %q, want %q — an updated client's redirect URI would never match",
			got, want)
	}

	// And the stored form actually matches what a browser would present,
	// through the same comparison the authorize endpoint uses.
	if !fromUpdate.Application.MatchesRedirectURI("https://app.example.test/CB") {
		t.Error("the updated client does not match the URI a browser would send")
	}
}
