//go:build integration

package bootstrap

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zed378/zed-auth/backend/internal/authn"
	"github.com/zed378/zed-auth/backend/internal/config"
	"github.com/zed378/zed-auth/backend/internal/oauth/client"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
	"github.com/zed378/zed-auth/backend/internal/testsupport"
	"github.com/zed378/zed-auth/backend/internal/user"
)

const (
	inUse             = "deployment is already in use; bootstrap requires no users, organizations or manager roles"
	ownerRequired     = "schema owner required; apply migrations and use the table owner's AUTH_MIGRATE_DSN"
	reissueRefused    = "reissue refused; use an invited INSTANCE_OWNER who has never set a password"
	transactionFailed = "bootstrap transaction failed; verify migrations, owner credentials and database availability before retrying"
)

func TestMain(m *testing.M) { os.Exit(testsupport.RunTests(m)) }

type bootstrapFixture struct {
	stack          *testsupport.Stack
	owner, runtime *postgres.DB
	logs           bytes.Buffer
}

func bootstrapSetup(t *testing.T) *bootstrapFixture {
	t.Helper()
	s := testsupport.Start(t)
	testsupport.Truncate(t, s)
	f := &bootstrapFixture{stack: s}
	log := slog.New(slog.NewTextHandler(&f.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	for _, target := range []struct {
		dsn  string
		dest **postgres.DB
	}{{s.OwnerDSN, &f.owner}, {s.AppDSN, &f.runtime}} {
		db, err := postgres.Open(context.Background(), config.PostgresConfig{DSN: target.dsn, MaxOpenConns: 8, MaxIdleConns: 4}, log)
		if err != nil {
			t.Fatal("open integration connection failed")
		}
		*target.dest = db
		t.Cleanup(func() { _ = db.Close() })
	}
	return f
}

func (f *bootstrapFixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := f.owner.SQL().Exec(query, args...); err != nil {
		t.Fatal("fixture SQL failed:", err)
	}
}

func (f *bootstrapFixture) scan(t *testing.T, dest any, query string, args ...any) {
	t.Helper()
	if err := f.owner.SQL().QueryRow(query, args...).Scan(dest); err != nil {
		t.Fatal("fixture query failed:", err)
	}
}

type tableState struct {
	Count  int
	Digest string
}

// Compare counts AND contents, including audit and token rows. Digest values
// keep credentials out of failure output. Parent tables include their partitions.
func (f *bootstrapFixture) snapshot(t *testing.T) map[string]tableState {
	t.Helper()
	rows, err := f.owner.SQL().Query(`SELECT c.relname FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='public' AND c.relkind IN ('r','p') AND NOT c.relispartition ORDER BY c.relname`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	if len(tables) < 8 {
		t.Fatal("migrated schema missing")
	}
	out := map[string]tableState{}
	for _, name := range tables {
		var state tableState
		q := `SELECT count(*), md5(coalesce(string_agg(to_jsonb(r)::text, ',' ORDER BY to_jsonb(r)::text),'')) FROM ` + pgx.Identifier{"public", name}.Sanitize() + ` r`
		if err := f.owner.SQL().QueryRow(q).Scan(&state.Count, &state.Digest); err != nil {
			t.Fatal(err)
		}
		out[name] = state
	}
	return out
}

func (f *bootstrapFixture) unchanged(t *testing.T, before map[string]tableState) {
	t.Helper()
	if !reflect.DeepEqual(before, f.snapshot(t)) {
		t.Fatal("refused operation changed table counts or contents")
	}
}

func (f *bootstrapFixture) refuse(t *testing.T, options Options, db *postgres.DB, want string) {
	t.Helper()
	before := f.snapshot(t)
	r, err := Run(context.Background(), db, options)
	if err == nil || err.Error() != want {
		t.Fatalf("wrong refusal: got %v; want %s", err, want)
	}
	if r != (Result{}) {
		t.Fatal("refusal returned a result")
	}
	f.unchanged(t, before)
}

func (f *bootstrapFixture) create(t *testing.T) Result {
	t.Helper()
	r, err := Run(context.Background(), f.owner, validOptions())
	if err != nil {
		t.Fatal("bootstrap setup:", err)
	}
	state := f.snapshot(t)
	for table, want := range map[string]int{"instances": 1, "organizations": 1, "users": 1, "manager_roles": 2, "projects": 1, "applications": 1, "user_tokens": 1} {
		if state[table].Count != want {
			t.Fatalf("bootstrap setup: unexpected %s count", table)
		}
	}
	return r
}

func printedToken(t *testing.T, r Result) string {
	t.Helper()
	var out bytes.Buffer
	if err := r.WriteOutput(&out); err != nil {
		t.Fatal(err)
	}
	return tokenFromOutput(t, out.String())
}

func tokenFromOutput(t *testing.T, output string) string {
	t.Helper()
	for _, line := range strings.Split(output, "\n") {
		if !strings.HasPrefix(line, "set_password_url: ") {
			continue
		}
		u, err := url.Parse(strings.TrimPrefix(line, "set_password_url: "))
		if err != nil || u.Scheme != "https" || u.Host != "auth.example" || u.Path != "/password/set" {
			t.Fatal("wrong printed link")
		}
		token := u.Query().Get("token")
		if len(token) != 43 || strings.Count(output, token) != 1 {
			t.Fatal("token must appear once in stdout")
		}
		return token
	}
	t.Fatal("no printed set-password link")
	return ""
}

// The same lookup/consume/SetPassword transaction used by login.Handler,
// with the actual runtime role and real user store, never an owner bypass.
func (f *bootstrapFixture) accept(token string) error {
	ctx := context.Background()
	store := user.NewStore()
	now := time.Now()
	claim, err := store.LookupToken(ctx, f.runtime, token, now)
	if err != nil {
		return err
	}
	if claim.Purpose != user.PurposeInvite {
		return errors.New("not an invitation")
	}
	return f.runtime.WithTenant(ctx, claim.OrgID, func(tx *postgres.Tx) error {
		consumed, err := store.ConsumeToken(ctx, tx, token, user.PurposeInvite, now)
		if err != nil {
			return err
		}
		return store.SetPassword(ctx, tx, consumed.UserID, "correct horse battery staple", true, now)
	})
}

func TestBootstrapA1RefusesSecondOwner(t *testing.T) {
	f := bootstrapSetup(t)
	f.create(t)
	o := validOptions()
	o.Email = "second@example.com"
	f.refuse(t, o, f.owner, inUse)
}

// A12: removing bootstrap's backdated stamp must allow the first login in
// grace and fail this test. Use the runtime policy reader and login decision.
func TestBootstrapA12MFARequiredAtFirstSignIn(t *testing.T) {
	for _, required := range []bool{true, false} {
		t.Run(map[bool]string{true: "mandated", false: "opt out"}[required], func(t *testing.T) {
			f := bootstrapSetup(t)
			o := validOptions()
			o.RequireMFA = required
			if !required {
				o.MFASealKeyRef = ""
			}
			before := time.Now().UTC()
			r, err := Run(context.Background(), f.owner, o)
			after := time.Now().UTC()
			if err != nil {
				t.Fatal(err)
			}
			if err := f.accept(printedToken(t, r)); err != nil {
				t.Fatal("set initial password:", err)
			}
			var factors int
			f.scan(t, &factors, `SELECT count(*) FROM user_mfa_factors WHERE user_id=$1 AND status='active'`, r.UserID)
			if factors != 0 {
				t.Fatal("fresh administrator unexpectedly has an active factor")
			}
			var policy authn.LoginPolicy
			ctx := context.Background()
			err = f.runtime.WithTenant(ctx, r.OrganizationID, func(tx *postgres.Tx) error {
				var err error
				policy, err = authn.NewPolicyStore(slog.New(slog.NewTextHandler(&f.logs, nil))).LoginPolicy(ctx, tx, r.OrganizationID)
				return err
			})
			if err != nil {
				t.Fatal("read login policy:", err)
			}
			if !required {
				if policy.MFARequired || !policy.MFARequiredSince.IsZero() || !authn.MFADeadline(policy).IsZero() {
					t.Fatal("-require-mfa=false created a mandate or timestamp")
				}
				if got := authn.RequireMFA(policy, false, time.Now()); got != authn.MFANotRequired {
					t.Fatalf("opt-out login decision = %v, want no mandate", got)
				}
				return
			}
			deadline := authn.MFADeadline(policy)
			if deadline.Before(before) || deadline.After(after) {
				t.Fatal("bootstrap deadline must be during bootstrap, without a grace window")
			}
			for _, now := range []time.Time{after, time.Now(), deadline} {
				if got := authn.RequireMFA(policy, false, now); got != authn.MFAEnrolmentRequired {
					t.Fatalf("first sign-in or exact-deadline decision = %v, want enrolment required", got)
				}
			}
			if got := authn.RequireMFA(policy, false, deadline.Add(-time.Nanosecond)); got != authn.MFAInGrace {
				t.Fatalf("decision just before deadline = %v, want in grace", got)
			}
		})
	}
}

func TestBootstrapA2RefusesEachOccupiedTable(t *testing.T) {
	for _, kind := range []string{"users", "organizations", "manager_roles"} {
		t.Run(kind, func(t *testing.T) {
			f := bootstrapSetup(t)
			var instanceID string
			f.scan(t, &instanceID, `INSERT INTO instances(name) VALUES ('existing') RETURNING id`)
			switch kind {
			case "organizations":
				f.exec(t, `INSERT INTO organizations(instance_id,name) VALUES ($1,'existing')`, instanceID)
			case "users", "manager_roles":
				// Isolate each emptiness guard: ordinary FK-valid fixtures would
				// also populate organizations/users and mask a missing predicate.
				table, constraint := "users", "users_org_id_fkey"
				if kind == "manager_roles" {
					table, constraint = "manager_roles", "manager_roles_user_id_fkey"
				}
				var definition string
				f.scan(t, &definition, `SELECT pg_get_constraintdef(oid) FROM pg_constraint WHERE conrelid=$1::regclass AND conname=$2`, table, constraint)
				f.exec(t, `ALTER TABLE `+table+` DROP CONSTRAINT `+constraint)
				t.Cleanup(func() {
					testsupport.Truncate(t, f.stack)
					f.exec(t, `ALTER TABLE `+table+` ADD CONSTRAINT `+constraint+` `+definition)
				})
				if kind == "users" {
					f.exec(t, `INSERT INTO users(org_id,email) VALUES (gen_random_uuid(),'existing@example.com')`)
				} else {
					f.exec(t, `INSERT INTO manager_roles(user_id,role,scope_id) VALUES (gen_random_uuid(),'ORG_OWNER',$1)`, instanceID)
				}
			}
			state := f.snapshot(t)
			for _, table := range []string{"users", "organizations", "manager_roles"} {
				want := 0
				if table == kind {
					want = 1
				}
				if state[table].Count != want {
					t.Fatal("isolated occupancy fixture failed")
				}
			}
			f.refuse(t, validOptions(), f.owner, inUse)
		})
	}
}

func TestBootstrapA3ConcurrentRuns(t *testing.T) {
	f := bootstrapSetup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	lock, err := f.owner.SQL().BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Rollback()
	if _, err := lock.ExecContext(ctx, `SELECT pg_advisory_xact_lock(73462819522026)`); err != nil {
		t.Fatal(err)
	}
	type outcome struct {
		result Result
		err    error
	}
	done := make(chan outcome, 2)
	for i := 0; i < 2; i++ {
		go func() { r, e := Run(ctx, f.owner, validOptions()); done <- outcome{r, e} }()
	}
	// Both transactions must actually be in flight before either may commit.
	for {
		var waiting int
		if err := f.owner.SQL().QueryRowContext(ctx, `SELECT count(*) FROM pg_locks WHERE locktype='advisory' AND NOT granted AND database=(SELECT oid FROM pg_database WHERE datname=current_database())`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting == 2 {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("both concurrent runs did not reach the lock")
		case <-time.After(10 * time.Millisecond):
		}
	}
	if err := lock.Commit(); err != nil {
		t.Fatal(err)
	}
	succeeded, refused := 0, 0
	for i := 0; i < 2; i++ {
		out := <-done
		if out.err == nil {
			succeeded++
		} else if out.err.Error() == inUse && out.result == (Result{}) {
			refused++
		} else {
			t.Fatalf("unexpected concurrent outcome: %v", out.err)
		}
	}
	if succeeded != 1 || refused != 1 {
		t.Fatal("concurrency did not produce exactly one success and one exact refusal")
	}
	// Exactly the same complete state as one bootstrap, no losing-run rows.
	state := f.snapshot(t)
	for table, want := range map[string]int{"instances": 1, "organizations": 1, "users": 1, "manager_roles": 2, "projects": 1, "applications": 1, "user_tokens": 1, "events": 10} {
		if state[table].Count != want {
			t.Fatalf("concurrent run changed %s count: %d", table, state[table].Count)
		}
	}
	f.refuse(t, validOptions(), f.owner, inUse)
}

// The schema owner bypasses RLS, so check the actual tenant setting at each
// write. This catches unscoped writes even when the owner could execute them.
func TestBootstrapTenantWrites(t *testing.T) {
	f := bootstrapSetup(t)
	f.exec(t, `CREATE FUNCTION bootstrap_test_tenant_write() RETURNS trigger LANGUAGE plpgsql AS $$
  BEGIN
    IF (to_jsonb(NEW)->>TG_ARGV[0]) IS DISTINCT FROM NULLIF(current_setting('app.current_org_id', true), '') THEN
      RAISE EXCEPTION 'bootstrap write requires matching tenant scope';
    END IF;
    RETURN NEW;
  END $$`)
	t.Cleanup(func() { f.exec(t, `DROP FUNCTION bootstrap_test_tenant_write()`) })
	for _, target := range []struct{ table, key string }{
		{"organizations", "id"}, {"users", "org_id"}, {"projects", "org_id"}, {"user_tokens", "org_id"},
	} {
		table := pgx.Identifier{target.table}.Sanitize()
		f.exec(t, `CREATE TRIGGER bootstrap_test_tenant_write BEFORE INSERT OR UPDATE ON `+table+` FOR EACH ROW EXECUTE FUNCTION bootstrap_test_tenant_write('`+target.key+`')`)
		t.Cleanup(func() { f.exec(t, `DROP TRIGGER bootstrap_test_tenant_write ON `+table) })
	}
	first := f.create(t)
	o := validOptions()
	o.ReissueLink = true
	reissued, err := Run(context.Background(), f.owner, o)
	if err != nil {
		t.Fatal("tenant-scoped reissue:", err)
	}
	if reissued.UserID != first.UserID || reissued.OrganizationID != first.OrganizationID || reissued.InstanceID != first.InstanceID {
		t.Fatal("reissue changed the resolved identity")
	}
	var live, retired int
	f.scan(t, &live, `SELECT count(*) FROM user_tokens WHERE user_id=$1 AND used_at IS NULL`, first.UserID)
	f.scan(t, &retired, `SELECT count(*) FROM user_tokens WHERE user_id=$1 AND used_at IS NOT NULL`, first.UserID)
	if live != 1 || retired != 1 {
		t.Fatal("tenant-scoped reissue did not replace exactly one token")
	}
}

func TestBootstrapA4RuntimeRole(t *testing.T) {
	f := bootstrapSetup(t)
	if err := f.runtime.AssertRoleIsNotPrivileged(context.Background()); err != nil {
		t.Fatal("runtime fixture is privileged")
	}
	f.refuse(t, validOptions(), f.runtime, ownerRequired)
}

func TestBootstrapA7UsedAndExpiredLinks(t *testing.T) {
	for _, mode := range []string{"used", "expired"} {
		t.Run(mode, func(t *testing.T) {
			f := bootstrapSetup(t)
			r := f.create(t)
			token := printedToken(t, r)
			if mode == "used" {
				if err := f.accept(token); err != nil {
					t.Fatal("first acceptance failed:", err)
				}
			} else {
				// Prove it was valid before expiring it, rather than testing a typo.
				if _, err := user.NewStore().LookupToken(context.Background(), f.runtime, token, time.Now()); err != nil {
					t.Fatal(err)
				}
				// Age both timestamps so the expired link still satisfies expires_at > created_at.
				f.exec(t, `UPDATE user_tokens SET created_at=now()-interval '1 hour 1 second', expires_at=now()-interval '1 second' WHERE user_id=$1`, r.UserID)
			}
			before := f.snapshot(t)
			if err := f.accept(token); !errors.Is(err, user.ErrTokenInvalid) || err.Error() != "user: the link is not valid" {
				t.Fatalf("wrong set-password refusal: %v", err)
			}
			f.unchanged(t, before)
		})
	}
}

func TestBootstrapA9RollsBackEveryTable(t *testing.T) {
	f := bootstrapSetup(t)
	// A failure at token insertion occurs after the instance, org, user,
	// roles, project, application and their audit events have been written.
	// Sequences survive transaction rollback, providing positive evidence that
	// the intended failure point was reached despite sanitized public errors.
	f.exec(t, `CREATE SEQUENCE bootstrap_test_reached`)
	f.exec(t, `CREATE FUNCTION bootstrap_test_fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NOT EXISTS(SELECT 1 FROM applications) OR (SELECT count(*) FROM manager_roles)<>2 THEN RAISE EXCEPTION 'fixture did not reach halfway'; END IF; PERFORM nextval('bootstrap_test_reached'); RAISE EXCEPTION 'forced token insert failure'; END $$`)
	t.Cleanup(func() {
		f.exec(t, `DROP TRIGGER IF EXISTS bootstrap_test_fail ON user_tokens`)
		f.exec(t, `DROP FUNCTION bootstrap_test_fail()`)
		f.exec(t, `DROP SEQUENCE bootstrap_test_reached`)
	})
	f.exec(t, `CREATE TRIGGER bootstrap_test_fail BEFORE INSERT ON user_tokens FOR EACH ROW EXECUTE FUNCTION bootstrap_test_fail()`)
	f.refuse(t, validOptions(), f.owner, transactionFailed)
	var reached bool
	f.scan(t, &reached, `SELECT is_called FROM bootstrap_test_reached`)
	if !reached {
		t.Fatal("bootstrap failed before the injected halfway failure")
	}
	f.exec(t, `DROP TRIGGER bootstrap_test_fail ON user_tokens`)
	// The identical setup succeeds once the injected failure is removed.
	f.create(t)
}

func TestBootstrapA10ReissueRefusals(t *testing.T) {
	for _, mode := range []string{"password set", "password cleared", "not instance owner", "unknown email", "duplicate email"} {
		t.Run(mode, func(t *testing.T) {
			f := bootstrapSetup(t)
			r := f.create(t)
			o := validOptions()
			o.ReissueLink = true
			switch mode {
			case "password set", "password cleared":
				if err := f.accept(printedToken(t, r)); err != nil {
					t.Fatal(err)
				}
				if mode == "password cleared" {
					f.exec(t, `UPDATE users SET password_hash=NULL,status='invited' WHERE id=$1`, r.UserID)
				}
			case "not instance owner":
				f.exec(t, `DELETE FROM manager_roles WHERE user_id=$1 AND role='INSTANCE_OWNER'`, r.UserID)
			case "unknown email":
				o.Email = "unknown@example.com"
			case "duplicate email":
				var otherOrg string
				f.scan(t, &otherOrg, `INSERT INTO organizations(instance_id,name) VALUES ($1,'other') RETURNING id`, r.InstanceID)
				f.exec(t, `INSERT INTO users(org_id,email) VALUES ($1,'admin@example.com')`, otherOrg)
			}
			f.refuse(t, o, f.owner, reissueRefused)
		})
	}
}

func TestBootstrapA10ReissueRetiresPreviousLink(t *testing.T) {
	f := bootstrapSetup(t)
	first := f.create(t)
	old := printedToken(t, first)
	o := validOptions()
	o.ReissueLink = true
	r, err := Run(context.Background(), f.owner, o)
	if err != nil {
		t.Fatal(err)
	}
	token := printedToken(t, r)
	if old == token {
		t.Fatal("reissue reused credential")
	}
	var live, retired int
	f.scan(t, &live, `SELECT count(*) FROM user_tokens WHERE user_id=$1 AND used_at IS NULL`, first.UserID)
	f.scan(t, &retired, `SELECT count(*) FROM user_tokens WHERE token_hash=$1 AND used_at IS NOT NULL`, user.HashToken(old))
	if live != 1 || retired != 1 {
		t.Fatal("previous token was not retired")
	}
	before := f.snapshot(t)
	if err := f.accept(old); !errors.Is(err, user.ErrTokenInvalid) {
		t.Fatalf("wrong retired-link refusal: %v", err)
	}
	f.unchanged(t, before)
	if err := f.accept(token); err != nil {
		t.Fatal("replacement link unusable:", err)
	}
}

func (f *bootstrapFixture) noPlaintext(t *testing.T, token string) {
	t.Helper()
	// Discover columns rather than maintain a handpicked list that could miss
	// a new audit field. Include JSON/arrays in addition to every text column.
	rows, err := f.owner.SQL().Query(`SELECT table_name,column_name FROM information_schema.columns WHERE table_schema='public' AND table_name IN ('user_tokens','events') AND (data_type IN ('text','character varying','character','json','jsonb','ARRAY') OR domain_name IS NOT NULL)`)
	if err != nil {
		t.Fatal(err)
	}
	var columns [][2]string
	for rows.Next() {
		var c [2]string
		if err := rows.Scan(&c[0], &c[1]); err != nil {
			t.Fatal(err)
		}
		columns = append(columns, c)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	if len(columns) < 3 {
		t.Fatal("no text columns searched")
	}
	for _, c := range columns {
		var found bool
		f.scan(t, &found, `SELECT EXISTS(SELECT 1 FROM `+pgx.Identifier{"public", c[0]}.Sanitize()+` WHERE strpos(`+pgx.Identifier{c[1]}.Sanitize()+`::text,$1)>0)`, token)
		if found {
			t.Fatalf("plaintext stored in %s.%s", c[0], c[1])
		}
	}
	var hash string
	f.scan(t, &hash, `SELECT token_hash FROM user_tokens WHERE used_at IS NULL`)
	if hash != user.HashToken(token) {
		t.Fatal("stored credential is not the token hash")
	}
	if strings.Contains(f.logs.String(), token) {
		t.Fatal("plaintext leaked to captured logs")
	}
}

func TestBootstrapA6PackageLogsAndStorage(t *testing.T) {
	f := bootstrapSetup(t)
	r := f.create(t)
	f.noPlaintext(t, printedToken(t, r))
	if f.logs.Len() == 0 {
		t.Fatal("log capture was not wired")
	}
}

func TestBootstrapCommandSuccessAndA6NoCredentialLeak(t *testing.T) {
	f := bootstrapSetup(t)
	binary := filepath.Join(t.TempDir(), "bootstrap-admin.exe")
	build := exec.Command("go", "build", "-o", binary, "../../cmd/bootstrap-admin")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build command: %v: %s", err, out)
	}
	run := func(dsn string, args ...string) (string, string, error) {
		cmd := exec.Command(binary, args...)
		// No inherited auth configuration, dotenv loading, or password input.
		for _, entry := range os.Environ() {
			if !strings.HasPrefix(strings.ToUpper(entry), "AUTH_") {
				cmd.Env = append(cmd.Env, entry)
			}
		}
		cmd.Env = append(cmd.Env, "AUTH_MIGRATE_DSN="+dsn, "AUTH_ISSUER=https://auth.example", "AUTH_MFA_SEAL_KEY_REF=file:/test-key")
		var out, stderr bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &stderr
		err := cmd.Run()
		return out.String(), stderr.String(), err
	}
	args := []string{"-email", "admin@example.com", "-console-url", "https://console.example"}
	before := f.snapshot(t)
	out, stderr, err := run(f.stack.AppDSN, args...)
	if err == nil || out != "" || stderr != "bootstrap-admin: "+ownerRequired+"\n" {
		t.Fatal("command did not refuse runtime DSN exactly")
	}
	f.unchanged(t, before)
	out, stderr, err = run(f.stack.OwnerDSN, args...)
	if err != nil || stderr != "" {
		t.Fatal("command bootstrap failed or wrote stderr")
	}
	token := tokenFromOutput(t, out)
	f.noPlaintext(t, token)
	var lifetime float64
	f.scan(t, &lifetime, `SELECT extract(epoch FROM expires_at-created_at) FROM user_tokens`)
	if lifetime != 3600 {
		t.Fatal("invite lifetime is not one hour")
	}
	before = f.snapshot(t)
	retryOut, retryErr, err := run(f.stack.OwnerDSN, args...)
	if err == nil || retryOut != "" || retryErr != "bootstrap-admin: "+inUse+"\n" {
		t.Fatal("command retry did not refuse exactly")
	}
	f.unchanged(t, before)
	if strings.Contains(stderr+retryErr+f.logs.String(), token) {
		t.Fatal("plaintext leaked outside stdout")
	}
	if err := f.accept(token); err != nil {
		t.Fatal("printed command link could not set password:", err)
	}
	var active bool
	f.scan(t, &active, `SELECT status='active' AND password_hash IS NOT NULL AND password_changed_at IS NOT NULL AND email_verified_at IS NOT NULL FROM users WHERE email='admin@example.com'`)
	if !active {
		t.Fatal("set-password did not activate and verify owner")
	}
	var roles int
	f.scan(t, &roles, `SELECT count(*) FROM manager_roles m JOIN users u ON u.id=m.user_id JOIN organizations o ON o.id=u.org_id WHERE (m.role='INSTANCE_OWNER' AND m.scope_id=o.instance_id) OR (m.role='ORG_OWNER' AND m.scope_id=o.id)`)
	if roles != 2 {
		t.Fatal("owner does not hold both correctly scoped manager roles")
	}
	var required bool
	f.scan(t, &required, `SELECT (settings->>'mfa_required')::boolean FROM organizations`)
	if !required {
		t.Fatal("organization does not require MFA")
	}
	var clientID string
	f.scan(t, &clientID, `SELECT id FROM applications`)
	app, err := client.NewStore(nil).ByClientID(context.Background(), f.runtime, clientID)
	if err != nil {
		t.Fatal("console client lookup failed:", err)
	}
	if err := app.Validate(); err != nil {
		t.Fatal("console application fails client validation:", err)
	}
	if app.Type != client.TypeSPA || !reflect.DeepEqual(app.RedirectURIs, []string{"https://console.example/auth/callback", "https://console.example/auth/silent"}) || !reflect.DeepEqual(app.GrantTypes, []string{client.GrantAuthorizationCode, client.GrantRefreshToken}) || !reflect.DeepEqual(app.AllowedOrigins, []string{"https://console.example"}) || !reflect.DeepEqual(app.PostLogoutRedirectURIs, []string{"https://console.example", "https://console.example/"}) {
		t.Fatal("console registration differs from spec")
	}
}
