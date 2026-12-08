# P5-17 (closes PG-26): `bootstrap-admin`, the first administrator of a new deployment

> Status: Partially implemented. Bootstrap code and tests exist; container integration and deployment acceptance remain to be verified.

Follows `docs/PLAN/19-FEATURE-SPECIFICATION-TEMPLATE.md`.

## Business objective

A new deployment cannot be used without writing rows into the database by hand
(`PG-26`). A self-hoster needs one supported operator command that produces the
first administrator.

## Actors

The **operator**: whoever holds the schema owner credential
(`AUTH_MIGRATE_DSN`). Nobody else. There is no HTTP surface.

## Functional requirements

A binary `/bootstrap-admin` in the service image (`backend/cmd/bootstrap-admin`),
run like `keyctl`:

```
bootstrap-admin -email <address> -console-url <url> [-org <name>] [-display-name <name>] [-require-mfa=false]
bootstrap-admin -reissue-link -email <address>
```

On an empty database it creates, in one transaction:

1. the instance, if there is none (reuse it if exactly one exists and is empty);
2. one organization (`-org`, default `default`) with the column's default settings,
   plus the organization MFA mandate unless `-require-mfa=false`; this mandate
   requires enrolment at the first sign-in, with no grace period;
3. one user with that email, no password, in the same state an invited user has;
4. manager roles `INSTANCE_OWNER` (scope: instance) and `ORG_OWNER` (scope: the organization);
5. a project `console` and its SPA application: redirect URIs
   `<console-url>/auth/callback` and `<console-url>/auth/silent`, post-logout URIs
   `<console-url>` and `<console-url>/`, allowed origin `<console-url>`, grant types
   `authorization_code` and `refresh_token`;
6. a single-use invite token for the user, lifetime **1 hour**, stored hashed;
7. audit events for what was created.

It prints to stdout: instance, organization, user and project ids, the console
client id, the expiry, and the set-password link
`<AUTH_ISSUER>/password/set?token=...`. The link is printed once and goes nowhere
else.

`-reissue-link` retires unused invite tokens and prints a new link, only for a
user who holds `INSTANCE_OWNER` **and has never set a password**.

## Non-functional requirements

Atomic. Safe to run concurrently. No new dependency. No migration unless one is
unavoidable, and then additive only.

## Dependencies

`AUTH_MIGRATE_DSN`, `AUTH_ISSUER`, and `AUTH_MFA_SEAL_KEY_REF` when the MFA mandate
is on. A signing key is still created with `keyctl`; the command does not manage keys.

## Database changes

None expected. The owner role is not subject to row-level security
(`20260908000007`), which is why only the owner can do this.

## API contract

None. No endpoint is added or changed.

## Frontend changes

None.

## Backend changes

`backend/internal/bootstrap` (logic), `backend/cmd/bootstrap-admin` (flags and
output), `backend/Dockerfile` (build and copy the binary). Reuse the existing
packages for token generation and hashing, email validation, console redirect URI
validation and audit writing rather than copying them. `cmd/authservice` must not
import `internal/bootstrap`.

## Authorization rules

- Refuse unless the database has **no user, no organization and no manager role**.
  There is no `--force`. The command can never add an administrator to a
  deployment that is in use.
- Refuse when connected as a role that does not own the tables (the runtime role).

## Validation

- Email: the same rules the invite endpoint applies; control characters rejected.
- `-console-url`: absolute `https`, or `http` only for a loopback host. No user
  info, path other than `/`, query, fragment or wildcard. Trailing slash removed.
- `AUTH_ISSUER`: required, same scheme rule.
- `-org` and `-display-name`: trimmed, non-empty, same length limits as the API,
  control characters rejected.
- MFA mandate on while `AUTH_MFA_SEAL_KEY_REF` is empty: refuse and say to set the
  key or pass `-require-mfa=false`, because the administrator could never enrol.

## Error handling

Non-zero exit, one line on stderr naming the cause and the next action. Errors
never contain the token, the DSN or a password.

## Edge cases

Link expired before use (`-reissue-link`). Migrations not applied (say so). More
than one instance (refuse). Console served from the same origin as the issuer.

## Abuse cases (each needs a test that fails if the protection is removed)

| # | Attack or mistake | Required behaviour |
|---|---|---|
| A1 | Run again on a bootstrapped deployment to create a second owner | refused, row counts unchanged |
| A2 | Run against a deployment that has users or organizations but no `INSTANCE_OWNER` | refused, nothing written |
| A3 | Two runs at the same time | exactly one succeeds (transaction advisory lock) |
| A4 | Run with the runtime role's DSN | refused, nothing written |
| A5 | Pass a password by flag or environment | no such input exists |
| A6 | Find the token in the database, audit events, logs or stderr | only its hash is stored; plaintext appears once, in the stdout link |
| A7 | Reuse the link, or use it after expiry | refused by the existing set-password flow |
| A8 | Header or SQL injection through email or names; a hostile console URL (`http://evil.example`, user info, path, query, wildcard) | refused before any write |
| A9 | Failure halfway through | everything rolls back |
| A10 | `-reissue-link` to take over an administrator who already has a password, or for a user without `INSTANCE_OWNER` | refused; no token issued |
| A11 | Reach bootstrap over HTTP | impossible: `cmd/authservice` does not import the package (architecture test) |
| A12 | The freshly bootstrapped `INSTANCE_OWNER` signs in without enrolling MFA | the real runtime login policy requires enrolment at the first sign-in, including exactly at the deadline; one nanosecond before the deadline is in grace. `-require-mfa=false` creates no mandate or timestamp |

## Logging and audit

One audit event per created entity plus one for the bootstrap itself and one per
reissue, in the same transaction. No token, link or DSN in any event or log.
The bootstrap mandate event records `grace_ends_at` at bootstrap time; audit
event timestamps retain the actual event time, not the backdated policy stamp.

### First-sign-in mandate and timestamp consumers (P5-17 follow-up)

Only bootstrap passes `now - authn.MFAGracePeriod` to the existing
`organization.StampMandate`. The stored `mfa_required_since` is an effective
policy timestamp, deliberately backdated so `authn.MFADeadline` is bootstrap
time. No new setting, migration or change to the login decision is needed.
Mandates enabled later through the API still use the current time and retain
their 14-day grace period; bootstrap opt-out leaves the column defaults intact.

Consumer review:

- Login policy parsing accepts the timestamp without a warning. Password and
  social login and the shared mandate checker use `authn.RequireMFA`; at the
  deadline an administrator without a factor must enrol.
- The MFA impact report and account/MFA warnings derive their deadline through
  `authn.MFADeadline`. They see an elapsed deadline immediately, correctly.
  The impact report's `grace_period_days` remains the standard 14-day duration
  for ordinary mandate transitions, not a fresh grace window for bootstrap.
- The unstamped-mandate backfill/sweep only fills a missing timestamp; it leaves
  bootstrap's existing stamp and deadline intact.
- The mandate audit event carries the effective deadline, while its own event
  time records when bootstrap actually ran. No audit history is backdated.

## Instance scope exceptions

`backend/tests/security/instance_scope_test.go` allows only the six bootstrap
paths below. `backend/internal/bootstrap/bootstrap.go` verifies exact ownership
of all eight affected tables before any tenant query. The operator command reads
`AUTH_MIGRATE_DSN`; `TestBootstrapA4RuntimeRole` checks runtime-role refusal and
unchanged data. `TestHTTPServiceCannotReachBootstrap` checks the HTTP service's
complete dependency closure, including indirect imports.

| Flag from Run | Decision and reason |
|---|---|
| Run:organizations | Keep the global emptiness check: an existing organization anywhere must refuse bootstrap. Preallocate a UUID, then insert the organization and update its mandate inside `tx.WithTenant`. The scanner also conservatively counts those nested writes under the outer scope. |
| Run:projects | Conservative hit only: the console project INSERT already uses the nested tenant transaction. |
| Run:users | Keep the global emptiness check: a user in any tenant must refuse bootstrap. User creation already uses the nested tenant transaction. |
| reissue:organizations | Move the organization join and eligibility validation into the resolved tenant view. The remaining flag is conservative: the scanner descends into that nested callback. |
| reissue:users | Keep the global email count and identity lookup: email uniqueness is per tenant, so reissue must reject ambiguity before choosing a tenant. Move password-history, invited-state and owner-role eligibility validation into that tenant view, with explicit user and organization predicates. The scanner also counts the nested read. |
| Store.IssueToken:user_tokens | Conservative hit only: both call paths pass a tenant view to `issue` and `Store.IssueToken`; retirement, insertion and audit already run under tenant scope. |

The existing advisory lock and table locks still cover the global refusal
checks, tenant resolution and all writes. `Tx.WithTenant` reuses the same SQL
transaction and restores the setting; it does not commit. No checks or locks
move outside the atomic transaction. Existing A1/A2/A3/A9/A10 tests cover
refusal, concurrency, rollback and reissue eligibility. `TestBootstrapTenantWrites`
adds triggers that require the matching tenant setting for organization, user,
project and token writes during creation and reissue, even though the owner
bypasses RLS. These integration tests require the orchestrator's container run.

## Security controls

Owner credential required; the service container never holds it. Single-use,
hashed, one-hour token. MFA mandate on by default.

## Testing strategy

Unit tests for validation and output. Integration tests against real PostgreSQL
(testcontainers, build tag `integration`, using `internal/testsupport`) for A1 to
A4, A6, A7, A9, A10, A12, and one success path that sets a password through the real
set-password flow using the printed link.
A12 reads the persisted policy with the runtime role after setting the first
password, verifies that no active factor exists, and uses the same
`authn.RequireMFA` decision as login. It checks first sign-in and both sides of
the exact deadline. Removing the bootstrap backdating makes this test fail.

## Acceptance criteria

All of the above; and on a clean Compose stack: migrate, create a signing key, run
the command, open the link, set a password, sign in to the console, and call
`POST /v1/organizations` successfully as `INSTANCE_OWNER`.

## Documentation

The self-host guide (both languages, branch `feat/PF-54-bilingual-site`) replaces
its "no supported procedure" section. `TASKS/BACKLOG.md` `PG-26` records the
status. `PG-31` (no API to manage manager roles) stays open: this command does not
solve it.

## Implementation sequence

1. Package, command, Dockerfile, unit tests. 2. Integration and abuse tests.
3. Documentation. 4. Compose acceptance run.

## Rollback strategy

The command is additive. Removing the binary removes the feature; a bootstrapped
database is ordinary data.

## Technical risks

A deployment left with an unusable owner (lost authenticator, no password) has no
recovery through this command by design (`deploy/RUNBOOK-mfa-recovery.md`).
Validation must match the API's or the console client could be one the API would
refuse.
