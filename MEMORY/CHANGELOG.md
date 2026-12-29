# Changelog

Chronological summary of changes at a coarser grain than the individual records in [`records/`](./records/). If you want to know what happened and roughly when, read this. If you want to know why it was done that way, follow the link to the record.

This is the **internal** changelog. The public-facing `/changelog` on the marketing site (`docs/PLAN/20-PUBLIC-SITE-ARCHITECTURE.md`) is a separate, user-facing artifact that never describes an unshipped capability.

Format follows Keep a Changelog conventions, grouped by release once releases exist. Before the first release, entries are grouped by date.

---

## Unreleased

### 2026-12-29 - PF-49: the console role gate works with real tokens

- The console reads manager roles from the API per organization; refused screens no longer load or send requests ([record](./records/2026-12-29-PF-49-BL-15-console-role-gate.md)).

### 2026-12-29 - P0-14: staging synced with `bfcb2b4`

- Backend, console and public site updated, including the SAML signing fix; no migration ([record](./records/2026-12-29-P0-14-staging-sync-bfcb2b4.md)).

### 2026-12-28 - SAML assertions accepted by standard service providers; Phase 4 test gaps closed

- Assertions are now signed with exclusive canonicalization; an independent service provider rejected the previous form. Phase 4 coverage rose to 101 of 104. ([record](./records/2026-12-28-P4-15-coverage-gaps.md))

### 2026-12-15 - PF-48, PF-50, PF-52: page tests, browser accessibility checks, site budget

- Every console screen is checked with axe in a real browser, the public site has a size budget, and console calls are checked against the API contract. Undo in the redirect URI editor waits for a save; four loading tables keep the loaded layout ([record](./records/2026-12-15-PF-48-PF-50-PF-52-tests-and-budgets.md)).

### 2026-12-15 - CI security scan repaired; PF-43, PF-49, PF-51 and P4-15 advanced

- The security scan runs again on Go 1.27.5 and seven reachable dependency advisories are closed. The console keeps the chosen organization on Back and across links. New: browser tests for three console flows, screenshot comparison of the workbench, a layout check of the public site, and a Phase 4 coverage map. The console's role gate was found to have no effect (`BL-15`); the API still refuses ([record](./records/2026-12-15-PF-43-PF-49-PF-51-P4-15-P0-13-batch.md)).

### 2026-12-14 - P4-15 and PF-15: delegation races, webhook SSRF, progressive disclosure

- Webhook destinations in NAT64, 6to4, Teredo and other special-purpose IPv6 ranges are now refused. Delegated role assignment is tested exhaustively and against concurrent revocation. CI fuzzes SAML parsing. Console disclosure rules gain regression tests ([record](./records/2026-12-14-P4-15-PF-15-delegation-ssrf-disclosure.md)).

### 2026-12-14 - Go toolchain upgraded to 1.27.5

- `backend` and `demo` modules, both Dockerfiles, CI, runbook and self-hosting docs move from Go 1.26.11 to 1.27.5. Build, vet, unit and integration tests (race, real Postgres/Redis) and gosec pass; govulncheck not run locally (network). Script modules keep their low minimums on purpose ([record](./records/2026-12-14-go-1.27.5-upgrade.md)).

### 2026-12-08 - P4-12: real-receiver tests and staging acceptance script

- `dce1918` adds Postgres/HTTPS integration tests for signed, redacted delivery and bounded failure, plus the staging acceptance script. Supplied verification passes; the earlier local dry run was 21 passed, 1 failed without a reachable receiver. Staging with the owner's real receiver remains open; WIP ([record](./records/2026-12-08-P4-12-real-receiver.md)).

### 2026-12-08 - PF batch 2: hosted screens verified

- Login, MFA, password and logout screens, component state tests and the renewal destination are verified on one integration branch; console and backend gates pass, acceptance open ([record](./records/2026-12-08-PF-batch2-hosted-screens.md)).

### 2026-12-04 - P5-17: bootstrap-admin implemented on branch; acceptance open

- Supported first-owner operator path resolves PG-26 on this branch; PG-31 stays open. Real-PostgreSQL unit, integration and abuse tests pass; clean Compose flow reached console sign-in and organization creation (201). These are supplied results. First-sign-in MFA was then not forced during the 14-day grace period; `3c9c8d9` now enforces it for the bootstrap owner and ADR-036 is accepted. `make` was not installed or exercised. **WIP; not merged to main or deployed** ([record](./records/2026-12-04-P5-17-bootstrap-admin.md)).

### 2026-12-04 - PF-54: bilingual site and self-hoster landing page implemented on branch

- English and Indonesian site work recorded with both locales building and site checks passing before screenshots (supplied results). Browser, breakpoint and keyboard review not done; `make` and a production profile are not covered. The bootstrap MFA guide now matches the code (ADR-036). **WIP; not merged to main or deployed** ([record](./records/2026-12-04-PF-54-bilingual-public-site.md)).

### 2026-12-04 - PF-44: landing page revamp reviewed and corrected

- Unshipped webhook claim removed, SAML attributed to Phase 4, phone overflow and navbar button fixed ([record](./records/2026-12-04-PF-44-revamp-review.md)).

### 2026-12-04 - P0-14: staging synced with `4f47124`

- Backend, console and public site updated; webhooks confirmed disabled with an empty queue ([record](./records/2026-12-04-P0-14-staging-sync-4f47124.md)).

### 2026-12-03 - P1-13: per-address bounds, audit addresses and a parallel batch

- `/login/forgot`, password change and `/oauth/token` are bounded per address; audit events and the access log carry it; webhook delivery now finds organizations; console and public-site cards advanced ([record](./records/2026-12-03-P1-13-parallel-batch.md)).

### 2026-12-03 - P0-14: staging synced with `bb9a21b`

- IPv6 grouping by /64 is live on staging ([record](./records/2026-12-03-P0-14-staging-sync-bb9a21b.md)).

### 2026-12-03 - P1-13: IPv6 clients counted by /64

- The per-IP login bound and the social login quota can no longer be escaped by rotating addresses inside a /64 ([record](./records/2026-12-03-P1-13-ipv6-prefix.md)).

### 2026-12-03 - P0-14: staging synced with `c28fe74`, client address enabled

- Per-IP rate limiting on staging now counts each client separately; `BL-05` closed ([record](./records/2026-12-03-P0-14-staging-sync-c28fe74.md)).

### 2026-12-03 - P1-13: trusted client address can be configured

- The VM Compose files pass the client-address settings through, misconfiguration is reported and watched; staging is not yet configured ([record](./records/2026-12-03-P1-13-trusted-client-address.md)).

### 2026-12-03 - P0-14: staging synced with `ee54461`

- The OAuth per-client bound is live and checked on staging ([record](./records/2026-12-03-P0-14-staging-sync-ee54461.md)).

### 2026-12-03 - P1-15: OAuth endpoints rate limited per client

- Token, revocation and introspection are bounded for authenticated confidential clients ([record](./records/2026-12-03-P1-15-oauth-client-rate-limit.md)).

### 2026-12-03 - P0-14: staging synced with `0b96697`

- Schema 49, new account settings URL, console rebuilt; public site still held ([record](./records/2026-12-03-P0-14-staging-sync-0b96697.md)).

### 2026-12-03 - P4-11, PF-14, BL-09: linked sign-ins, search, userinfo contract

- Users can manage linked sign-ins in the console; global search is bounded and states partial results; `POST /oauth/userinfo` is documented ([record](./records/2026-12-03-P4-11-PF-14-BL-09.md)).

### 2026-12-03 - P4-11, P4-12: main CI repaired

- The webhook rollback test now restores the later event-rename migration, which shuffled test order exposed; `internal/account` has fail-closed identity tests and is back above its coverage floor (82.3%).

### 2026-12-02 - P4-11: account linking backend

- Signed-in users can link and unlink social providers through the API; the console screen is not built ([record](./records/2026-12-02-P4-11-account-linking.md)).

### 2026-12-02 - PF-27: organization settings

- Owners can edit the organization name and domain; branding and domain verification are blocked on missing API ([record](./records/2026-12-02-PF-27-organization-settings.md)).

### 2026-12-02 - P4-12: endpoint limit and pagination

- Endpoint list is paginated; at most 20 endpoints per organization, configurable ([record](./records/2026-12-02-P4-12-endpoint-limit.md)).

### 2026-12-02 - P0-14: staging synced with `e8ce865`

- Backend and console deployed, migration 48 applied, 71 acceptance checks passed; webhooks off and public site held ([record](./records/2026-12-02-P0-14-staging-sync-e8ce865.md)).

### 2026-12-02 - P4-12: owner decisions

- The webhook event is named `user.deactivated`; organization administrators are mailed when an endpoint is disabled (ADR-031, [record](./records/2026-12-02-P4-12-webhooks.md)).

### 2026-12-02 - P4-12: webhook backend and review corrections

- Organization webhook endpoints and delivery log in the Management API, transactional fan-out from the audit writer and a delivery worker, off unless a seal key is configured. Review fixed duplicate delivery across replicas, undeletable endpoints, a worker that stopped on one error and stale generated clients. Task remains WIP ([record](./records/2026-12-02-P4-12-webhooks.md)).

### 2026-12-02 - P4-12: record correction

- The board said the webhook sender was not built. The SSRF-safe sender, request signing and secret encryption have been on `main` since `93f6c6d`; nothing in the service calls them yet ([record](./records/2026-11-27-P4-12-webhook-security-primitives.md)).

### 2026-12-02 - P4-12: webhook storage with row-level security

- Migration `20261202000048_webhooks` adds `webhook_endpoints` and `webhook_deliveries` with row-level security and least-privilege grants. Nothing reads or writes them yet, so no webhook capability is available. Parent task remains WIP ([record](./records/2026-12-02-P4-12-webhook-storage.md)).

### 2026-12-02 - PF-33: user detail Sessions tab

- The Sessions tab marks the current session "This device", shows last activity as relative time, uses the secondary variant for revoke, and keeps a busy control visible while an optimistically removed row is being revoked. Parent task remains WIP ([record](./records/2026-12-02-PF-33-sessions-tab.md)).

### 2026-12-02 - PF-52: console bundle size budget

- CI now fails when the console's entry graph or a route exceeds its gzip budget, when a budgeted route or the build is missing, or when a lazy page has no budget. Parent task remains WIP ([record](./records/2026-12-02-PF-52-bundle-budget.md)).

### 2026-12-02 - P0-14: staging synced with `main`

- Backend, console and public site updated to `00075c1` after verified backups; acceptance passes ([record](./records/2026-12-02-P0-14-staging-sync.md)).

### 2026-11-30 - Phase F: review prior frontend and public documentation

- Added OIDC callback/post-logout URI editing through the existing API; reviewed destructive-dialog freshness, role-directory changes and MFA/organization recovery. Public console and user lifecycle guides reflect the implemented workflows. Ten bounded worker assignments ran in waves; live/manual acceptance remains open ([record](./records/2026-11-30-PF-review-existing-backend-continuation.md)).

### 2026-11-30 - PF-24/25/26: invitation, profile and audit continuation

- Added advisory asynchronous invitation email availability, explicit-save user profile editing, and the audit-log exclusive end-date fix. Focused component tests, lint, TypeScript, production build and documentation checks pass; live E2E/manual acceptance remains open ([record](./records/2026-11-30-PF-24-25-26-console-continuation.md)).

### 2026-11-30 - PF-16/17/19: Account, Overview and dialog lifecycle

- Three parallel sessions, each capped at 20 turns, isolate Account cache/password drafts by identity, classify Overview network failures with request-local recovery, and preserve pending/nested dialog focus ([record](./records/2026-11-30-PF-16-17-19-account-overview-dialog.md)). Ten new regressions fail before repair and pass after. Final validation passes 710 component tests, lint/TypeScript/production build, 14 Chromium checks and documentation checks. Parent tasks remain WIP pending live/manual acceptance.

### 2026-11-27 - PF-16/17/19: project context, policy errors and keyboard focus

- Three parallel sessions, capped at 20 turns each, add isolated Applications project-context recovery, retain unchanged policy field rejections, and restore authorization search/access focus ([record](./records/2026-11-27-PF-16-17-19-context-focus-recovery.md)). Final component suite passes 699/699, production build/lint, Chromium workbench 14/14, documentation and diff checks pass. Parent tasks remain WIP pending wider and live/manual acceptance.

### 2026-11-27 - PF-16/17/18: sessions, grant retry and responsive navigation

- Three parallel sessions (20-turn cap each) improve Sessions failure feedback, recover Project Grant role loading without losing the draft, and keep the admin skip link inside its responsive boundary ([record](./records/2026-11-27-PF-16-17-18-parallel-recovery.md)). Final single-worker suite passes 694/694 after two SAML timeouts in the overlapping parallel run; production build, lint, Chromium workbench 14/14, docs and diff checks pass. Parent tasks remain WIP pending wider and live/manual acceptance.

### 2026-11-27 - PF-16/17/19: frontend lifecycle recovery

- Organization-list failures can retry without losing focus, pending form saves cannot restore errors after reset, and User Detail tabs synchronize with URL history while retaining stable ARIA panel references ([record](./records/2026-11-27-PF-16-17-19-parallel-lifecycle.md)). Three parallel sessions stayed within the 20-turn cap. Focused tests pass 34/34; lint, typecheck, build, workbench, docs and diff checks pass. The initial full suite had one User Detail fetch-wait timeout (686/687); focused reruns pass, a full-suite rerun and manual assistive-technology acceptance remain pending.

### 2026-11-26 - PF-17/19: server rejection retention and search feedback

- Unchanged field blur preserves API validation errors; Global Search announces current result counts and respects input-method composition keys ([record](./records/2026-11-26-PF-17-19-recovery-search.md)). Two parallel sessions stayed below 20 turns each. All 679 console tests, production build and lint pass. PF-17/19 remain WIP pending wider and live/manual acceptance.

### 2026-11-26 - PF-16/17: search and invitation recovery

- Global Search announces definitive failures with shared recovery and retries only failed requests; successful invitations tolerate a later list-refresh rejection ([record](./records/2026-11-26-PF-16-17-search-invitation-recovery.md)). Regression tests distinguish failed reads from completed writes. PF-16/17 remain WIP pending wider and live/manual acceptance.

### 2026-11-26 - PF-17/19: form summaries and keyboard tabs

- Form validation summaries now track remaining field errors while retaining server feedback; User Detail tabs support the existing arrow/Home/End navigation pattern ([record](./records/2026-11-26-PF-17-19-form-tabs.md)). Focused regressions, lint, typecheck, production build and isolated Chromium rerun pass. The full console suite did not finish; PF-17/19 remain WIP pending full-suite and live/manual acceptance.

### 2026-11-26 - PF-16/17: delegated-role and MFA forms; policy impact retry

- Existing delegated-role assignment and MFA enrollment confirmation use shared validation, API-field mapping, focus feedback, retry retention and pending locks ([record](./records/2026-11-26-PF-16-17-delegated-mfa-policy.md)). Authenticator codes remain in mounted form memory only.
- Policy impact failures offer isolated retry and hide denied cached counts. Shared retry buttons explicitly use `type="button"` to prevent accidental form submission. PF-16/17 remain WIP pending wider adoption and live/manual acceptance.

### 2026-11-26 - PF-16: Account profile and Granted Project panel

- Account profile and the Granted Project management panel adopt shared loading, stale-data, retry and permission treatments ([record](./records/2026-11-26-PF-16-account-grantedpanel.md)).
- Assignment and directory denial remain independent; cached identity details are hidden after denial. Final single-worker suite passes 657 tests after initial concurrent-run failures; lint, typecheck, build and 14 Chromium checks pass. PF-16 remains WIP.

### 2026-11-26 - PF-16/17: Overview and Account

- Overview adopts shared loading, stale-data, retry and permission states; Account's password form adopts shared validation, field-error mapping and memory-only recovery ([record](./records/2026-11-26-PF-16-17-overview-account.md)).
- Lint, typecheck, 643 console tests, production build and 14 Chromium workbench checks pass. PF-16/17 remain WIP for further adoption and live/manual acceptance.

### 2026-11-26 - P0-20: secrets backup and backup watchdog

- Staging now keeps verified copies of its secrets, one collected encrypted off-host, and alerts on backups that stop ([record](./records/2026-11-26-P0-20-secrets-backup-watchdog.md)). Telegram delivery awaits configuration.

### 2026-11-26 - P0-14: staging recovered and `main` deployed

- `~/auth-state` had been emptied again; it was rebuilt with new keys, migrations 046 and 047 applied, and console and public site restored ([record](./records/2026-11-26-P0-14-staging-state-recovery.md)).

### 2026-11-26 - P0-13: CI repair

- Browser jobs pinned to `ubuntu-24.04`, public API reference regenerated, and the landing page now says delegation shipped, with its sign-in limit ([record](./records/2026-11-26-P0-13-ci-repair.md)).

### 2026-11-26 - PF-14/16/17: review fixes for the parallel console work

- Project Grant `Review` no longer creates the grant without confirmation. Repaired an unparsable CI workflow and the end-to-end suite; reopened role and SAML editors now reseed when the stored record changed; global search ignores results for earlier input ([record](./records/2026-11-26-PF-review-fixes.md)). Parent tasks unchanged. No commit or deployment performed.

### 2026-11-26 - PF-17: SAML and organization-policy forms

- Parallel adoption of field validation, API detail mapping, draft recovery and scoped pending saves over existing operations; policy confirmation keeps the reviewed settings snapshot ([record](./records/2026-11-26-PF-17-saml-policy-forms.md)). PF-17 remains WIP for remaining adoption and live/manual acceptance.
- Lint/typecheck, 631 console tests across 56 files, production build and 14 Chromium workbench checks pass. Fixed ambiguous test selectors and the grid's 32px token mismatch with its documented 24px full gutter.
- Documentation checks report zero problems across 188 documents; diff whitespace checks pass. No commit or deployment performed.

### 2026-11-26 - PF-17: application registration and Project Grant forms

- Parallel adoption of shared explicit forms over existing Management API operations; follow-up integration passes 631 console tests and 14 Chromium workbench checks ([record](./records/2026-11-26-PF-17-application-grant-forms.md)). PF-17 remains WIP.

### 2026-11-26 - PF-16/17: policy, user detail and invitation

- Policies and User Detail adopt shared stale-refresh and permission-denial handling; the two-step user invitation uses shared validation, review and API field mapping. PF-16/17 and affected page tasks remain WIP ([record](./records/2026-11-26-PF-16-17-policy-detail-invite.md)).
- Full console check passes: 584 tests across 49 files, lint/typecheck, production build, 13 Chromium checks, documentation citations (188) and diff whitespace.

### 2026-11-26 - PF-16: Applications, Authorizations and user security

- Applications, Authorizations and Sessions/MFA adopt shared collection states, request-local recovery, denied cache/dialog suppression and scoped drafts. Parent task remains WIP ([record](./records/2026-11-26-PF-16-detail-collections.md)).
- Full console checks pass: 572 component tests across 46 files, lint/typecheck/build, 13 Chromium workbench checks, docs (188) and diff whitespace.

### 2026-11-26 - PF-16: Users, Roles and Project Grants

- Three more console collections adopt shared loading, empty, stale-error and permission states. HTTP 403 remains a permission failure with an unrecognized error code; closed invitation panels defer project queries. Parent task remains WIP ([record](./records/2026-11-26-PF-16-collection-adoption.md)).

### 2026-11-26 - PF-16/17: parallel screen adoption

- Projects and Audit Log adopt shared collection states; role create/edit forms adopt shared validation and retained drafts. Fixed an eager closed-panel users fetch and registered responsive workbench fixtures. Parent tasks remain WIP ([record](./records/2026-11-26-PF-16-17-screen-adoption.md)).

### 2026-11-25 - PF-16/17: cross-cutting console state and forms

- Added shared collection-state and form-system primitives with workbench fixtures and implementation-chain evidence. Both tasks remain WIP pending screen adoption and CI/manual acceptance ([record](./records/2026-11-25-PF-16-17-cross-cutting.md)).

### 2026-11-25 - PF-08/10/11: confirmation, search and supporting primitives

- Integrated typed/async confirmation, debounced URL search and seven supporting workbench component groups ([record](./records/2026-11-25-PF-08-10-11-catalog.md)).
- Lint/typecheck/build and six search tests pass; all six Chromium cases pass across runs. Component worker startup failures keep the suite non-green and tasks REVIEW; acceptance and caller adoption remain pending.

### 2026-11-25 - PF-06/07/09: parallel component catalog

- Added modal/panel focus and scroll ownership, tablet takeover, six status badges, tags, accessible delegation disclosure and route-derived breadcrumbs.
- Full console check (405 tests), build and five Chromium regressions pass. Tasks remain REVIEW pending manual acceptance and breadcrumb adoption ([record](./records/2026-11-25-PF-06-07-09-catalog.md)).

### 2026-11-25 - PF-03–05: console primitives

- Added Button development diagnostics, stale-data Table behaviors, responsive disclosures and cursor controls, and accessible form primitives with draft undo.
- Extended the component workbench with field states; browser and performance acceptance remain pending ([record](./records/2026-11-25-PF-03-05-primitives.md)).

### 2026-11-25 - Parallel implementation: VM social config and PF-02 scaffolding

- Updated vulnerable OTel/compress/x-net dependencies and required transitives. Backend unit tests/build/vet and security scans pass; full integration status is tracked in the [BL-11 remediation record](./records/2026-11-25-BL-11-dependency-remediation.md).
- Fixed optional social provider settings missing from both VM service environments; added CI render checks for disabled/configured providers and database credential isolation. Added an operator configuration/recovery [runbook record](./records/2026-11-25-P4-10-vm-social-config.md).
- Added a development-only component workbench, branded preview, initial Button/Badge/Table examples and page primitive lint guard ([record](./records/2026-11-25-PF-02-workbench-scaffolding.md)). PF-02 remains WIP pending the full catalog and acceptance.

### 2026-11-25 - P4-10.3: hosted social sign-in

**Added** - hosted provider integration ([record](./records/2026-11-25-P4-10.3-hosted-social-login.md))

- Google/Microsoft/GitHub start and callback routes use browser-bound single-use state and existing linked accounts; organization policy is checked before exchange, lookup and issuance.
- Local MFA challenges and forced enrollment preserve the provider in session authentication methods without claiming a password. Known-user failures retain internal audit context; provider credentials remain excluded.
- Hosted provider links, REST organization policy values, console controls and generated API clients are synchronized. P4-10.3 remains REVIEW; staging acceptance, BL-11 and authenticated linking (P4-11) remain outstanding.

### 2026-11-25 - P4-10.2: social providers and single-use state

**Added** - social federation foundation ([record](./records/2026-11-25-P4-10.2-social-provider-foundation.md))
- Optional provider configuration and secret references, exact HTTPS callbacks, Redis state/PKCE/nonce with browser/tenant binding, bounded OIDC discovery/JWKS verification, and GitHub OAuth profile/email resolution.
- All 1,700 backend unit tests, build, vet, and focused PostgreSQL/Redis/mock-provider TLS integration pass. The full integration run has 2,583 passes and 12 grant-package failures from a PostgreSQL container startup timeout; isolated rerun results are recorded separately.
- P4-10.2 remains REVIEW: BL-11 still reports six reachable dependency vulnerabilities. P4-10.3 will add callback/policy/MFA/session/audit/UI integration; social sign-in is not yet exposed.

### 2026-11-25 — P4-10.1: social identity storage

**Added** — existing-account identity persistence ([record](./records/2026-11-25-P4-10.1-social-identity-storage.md))
- Unique, exact provider-subject bindings and a tenant-scoped read repository. Email is never an identity lookup fallback, and an unknown subject cannot create an account.
- RLS follows the linked user's organization, runtime UPDATE is revoked, and PostgreSQL tests cover cross-tenant attempts, concurrent collisions, email changes, and rollback.
- P4-10 remains WIP pending provider/state/callback implementation and acceptance; this subtask introduces no social login endpoint.
- Existing vulnerability baseline fails `govulncheck` with 15 reachable findings (BL-11); P4-10.1 remains in REVIEW despite passing focused tests, unit tests, build, vet, and gosec.
- The full integration run reported 2,422 passes and 12 failures in existing rate-limit/user tests; both affected packages passed on a serial rerun. The original failed run is retained in the validation record.

### 2026-11-25 — PF-01: motion system

**Added** — shared motion primitives in the console ([record](./records/2026-11-25-PF-01-motion-tokens.md))
- Panels, modals, step changes, changed rows and toast entry use the existing duration/easing tokens. Reduced-motion preferences remove transitions and animations; destructive confirmations and table sorting stay instant.
- The console test command caps Vitest at four workers so the full suite avoids resource-driven timeouts.
- Validation: console lint, typecheck, production build, and all 302 tests pass.

### 2026-09-12 — Phase 2 begins: roles, and who may define them

**Added** — the role model ([`P2-01`](./records/2026-09-12-P2-01-role-model.md), [spec](./specs/P2-01-role-model.md))
- The `roles` table has existed since `P0-07`. What it never had was any statement about what may go in it: a role could carry an empty permission key, the same one twice, or four thousand of them, and could be filed into another organization's project where row-level security would then hide it from the organization that owns the project.
- Permission keys are `resource:action`, optionally dotted, with **no wildcard** — a `*` in stored data is an authorization decision every consumer would have to reimplement and would not agree on. Widening the pattern later is harmless; narrowing it breaks deployed code nobody here can see, so it starts narrow.
- One definition of each pattern, in `openapi.yaml`, generated into Go and TypeScript and gated against drift.

**Added** — the manager role hierarchy, in full ([`P2-05`](./records/2026-09-12-P2-05-manager-hierarchy.md), [spec](./specs/P2-05-manager-hierarchy.md))
- Taken **before** `P2-02`, which needs a `PROJECT_OWNER` that satisfies something. `Authorize` now takes both ids and refuses an empty project on a project-scoped route rather than treating it as a wildcard.
- An architecture test reads the source for permission decisions made outside `internal/management`. A behavioural test can show the endpoints we thought of are right; it cannot show that no other file decides. It refuses to pass if it scanned too few files to have searched anything.

**Added** — the roles API ([`P2-02`](./records/2026-09-12-P2-02-roles-api.md))
- Five operations under `/v1/organizations/{org_id}/projects/{project_id}/roles`, the first project-scoped routes in the API. Delete is refused while any grant references the role, with the count, rather than cascaded — a cascade removes access from everyone holding it in response to a request that looks like tidying up.
- The update event records what was **added and removed**, so "who gave this role billing access" is one row to read. The delete event keeps the permissions the role carried, because afterwards the audit log is the only record of what it could do.

**Fixed**
- **A `PROJECT_OWNER` refused on another project was told `403`**, which confirms that project exists — and listing projects requires `ORG_ADMIN`, so the narrowest role in the system was an enumeration oracle. Visibility on a project-scoped route now follows grants rather than organization membership. Only visible once a route had a project in it; `P2-05`'s pure-function tests could not have seen it.

**Found**
- `PG-30` — `docs/PLAN/08` Part A names `org_owner` and `org_admin` as built-in **project** roles. Part C and `docs/PLAN/04` say those are `manager_roles`: a different table, a different scope, implemented that way since `P1-15`. `is_builtin` ships as a mechanism with nothing built in.
- `PG-31` — **nothing anywhere writes `manager_roles`.** No endpoint, in any phase file; the word "manager" does not appear in `openapi.yaml`. So the service has an administrative role model with no way to administer it: an administrator cannot be added or removed through any published surface, and the console cannot answer "who can administer this organization". Two of `P2-05`'s own steps are blocked on it and are left unticked.
- `PG-32` — the hierarchy diagram draws `ORG_ADMIN` and `PROJECT_OWNER` as siblings, which read strictly would make every project endpoint shipped in `P1-17` and `P1-18` wrong. Resolved as "an organization-scoped role covers every project in its organization", with downward-only still holding.
- A mutation test caught a control with **no test behind it**: removing the handler's project check broke nothing, because the case the test used is refused by the policy layer first. What that check actually prevents is a `200` with an empty list for a project that does not exist.

---


### 2026-09-12 — Phase 1 complete, tagged `v0.1.0-phase1`

**Verified** — the eight Phase 1 acceptance criteria, against the deployed service ([phase summary](./records/2026-09-12-P1-phase-1-summary.md), [threat-model review](./records/2026-09-11-P1-28-threat-model-review.md))
- 35 assertions through the public hostnames, 0 failures, re-run green after the staging restore. Walked deliberately rather than declared done because the tickets were closed, which is the whole point of `P1-28`.
- The Phase 2 threat-model review covers all nineteen categories in `docs/SECURITY/05` — sixteen verified against a named test, three with no surface to attack yet, two gaps logged rather than glossed (`PG-27` no SBOM, `PG-28` no image scan).

**Added** — the first load test ([`scripts/loadtest/`](../scripts/loadtest/))
- Runs on the staging VM against the service's own port; through the tunnel it would have measured Cloudflare. Standard library only, and mutation-tested: `LOAD_STRICT` divides every target so the harness must prove it can report `OVER`, and a deliberately wrong org id proves failures are counted rather than averaged into the percentiles.
- **Every endpoint is within its `docs/PLAN/12` target in isolation; `/oauth/token` misses p50 and p95 in the mixed workload** — 72.7ms and 209ms against 50 and 200. Exactly what the plan's "production never sees one traffic type" clause exists to catch. Accepted rather than fixed, with the capacity curve recorded: token throughput flattens at ~385 rps from four workers on, authorize peaks at 1774, and in both the ceiling is **Postgres CPU** rather than the Go service.

**Fixed**
- **The console had no Client ID column**, which `docs/UI-UX/08` has specified since it was written. It could register an application and then never tell anyone what it was called. Found by walking the acceptance criteria, not by reading the code.
- **A test suite expired at noon.** `internal/management`'s integration tests pin their clock to 2026-09-10 and write records with a 24-hour TTL, while `created_at` came from the column DEFAULT — the *database's* clock — and `expires_at` from the caller's. The CHECK constraint was comparing two clocks, so in production it asserted "the caller's clock is less than a day behind the database's". `sessions` and `user_tokens` already wrote both from one clock; idempotency was the odd one out. `check.sh` gains the gate, whose first version passed while the bug was in the tree.
- **A security gate that passed without reading its input.** The owner-credential check used `echo | grep -q` under `pipefail`, where grep exits at its first match and the writer's remaining bytes fail — a non-zero pipeline indistinguishable from "no match", and "no match" was wired to `pass`.

**Found**
- `PG-29` — **the backup cannot restore the signing key.** `docs/PLAN/15` line 9 says keys are backed up separately from the database; nothing does it, and `signing_keys.private_key_ref` is a reference to a file no backup captures. Demonstrated when `~/auth-state` was deleted on staging: the database was fine and hours-old dumps were perfectly good, and the key was gone permanently while the service kept answering `/healthz` from the copy in its memory ([record](./records/2026-09-11-staging-auth-state-deleted.md)).
- `secrets.sh` guessed a path under `sudo`, which strips the environment — creating a secrets directory at the *container's* default path on the host, reporting success, and writing a live metrics token where no inventory would find it. It now refuses to create a directory it was not explicitly told to use.
- Behind the tunnel, per-IP rate limiting shares one bucket across every user, because `AUTH_CLIENT_IP_HEADER` was never passed. The control works; what it protects today is the deployment rather than the account (`PG-19`).

---


### 2026-09-08

**Added**
- `TASKS/` — the execution layer: task conventions and global definition of done, seven phase files covering 124 tasks, a progress board, and a backlog. Every task cites the plan documents it implements and names its abuse cases. ([P0-21](./records/2026-09-08-P0-21-tasks-and-memory-scaffolding.md), [ADR-001](./DECISIONS.md#adr-001--establish-tasks-and-memory-as-the-execution-layer))
- `MEMORY/` — the record layer: change records, decision log, this changelog, and templates. A task is not done until its record exists. ([P0-21](./records/2026-09-08-P0-21-tasks-and-memory-scaffolding.md))

**Found**
- Two contradictions between existing plan documents, recorded as `PG-08` and `PG-09` in `TASKS/BACKLOG.md`. Neither plan document has been edited — both are flagged for the deliberate plan-change process (`AGENTS.md` rule 9).
- Eleven plan gaps: capabilities the plan requires functionally but does not model, most of them missing tables in `docs/PLAN/04-DATA-MODEL.md` (signing keys, MFA factors, invite and reset tokens, federated identity links, webhook endpoints, role permission keys). Each is recorded in `TASKS/BACKLOG.md` against the task it blocks.
- Eight open questions requiring a decision from the project owner — deployment target, email provider, RPO/RTO values, capacity assumptions, and others. Recorded in `TASKS/BACKLOG.md`.

**Changed** — plan amendments, made deliberately at the user's instruction under `AGENTS.md` rule 9
- `docs/PLAN/04-DATA-MODEL.md` (158 → 295 lines): added `signing_keys`, `user_mfa_factors`, `user_recovery_codes`, `user_tokens`, `user_identities`, `webhook_endpoints`, `webhook_deliveries`; extended `roles` (permission keys), `sessions` (org scoping, revocation, and the Redis-versus-PostgreSQL authority note), `refresh_tokens` (rotation families); added retention/partitioning policy and a "what is deliberately not stored" table. ([record](./records/2026-09-08-plan-gap-remediation.md), [ADR-002](./DECISIONS.md), [ADR-003](./DECISIONS.md), [ADR-004](./DECISIONS.md))
- `docs/PLAN/05-API-CONTRACT.md`: SAML 2.0 corrected from Phase 2 to Phase 4, matching `docs/PLAN/03`, `docs/PLAN/16`, and `docs/PLAN/17`.
- `docs/PLAN/18-RISK-REGISTER.md`: R-04's mitigation corrected to state that Project Grant subset validation happens **on every request**, not only at grant creation — matching `CLAUDE.md`, `AGENTS.md` rule 3, `docs/PLAN/08` Part C, and `docs/PLAN/19`. The weaker wording described a system where a narrowed or revoked grant would keep working.
- `docs/PLAN/07-BACKEND-ARCHITECTURE.md`: Redis clarified as a cache in front of PostgreSQL for sessions, not a second source of truth.
- `docs/UI-UX/08-PAGE-SPECIFICATIONS.md`: four screens added that the IA included but the "full inventory" omitted — Organization Overview, Organization Settings, Instance-wide policies, Instance audit log.

**Added** — frontend track
- `TASKS/PHASE-F-FRONTEND-IMPLEMENTATION.md`: 53 tasks across seven tracks covering every component in `docs/UI-UX/07`, all 21 console screens, the hosted authentication screens, the public site, and the frontend quality suite. Foundation tasks are phase-independent; every page task carries a binding gate naming the backend task that unblocks it, which enforces `docs/PLAN/16`'s lockstep rule per screen rather than per phase. ([record](./records/2026-09-08-phase-f-frontend-track.md), [ADR-005](./DECISIONS.md))
- Project total: 124 → 177 tasks.

**Added** — implementation begins ([record](./records/2026-09-08-P0-phase-0-foundation-first-eleven.md))
- Go service skeleton with fail-fast configuration, a documented middleware chain, and graceful shutdown that provably completes in-flight requests. Health endpoints separate liveness from readiness and disclose no infrastructure detail. (`P0-04`, `P0-10`)
- Structured JSON logging with redaction enforced by the logger across 23 sensitive key names, plus per-request correlation IDs. (`P0-09`)
- Local Docker stack — PostgreSQL, Redis, Mailpit — with a distroless non-root runtime image whose healthcheck is the binary itself. The Postgres init script creates the application role as `NOSUPERUSER NOBYPASSRLS` and non-owner, which is the precondition for row-level security. (`P0-05`)
- Migration tooling as a separate binary with embedded SQL, and the full 14-table Phase 0/1 schema including month-partitioned, append-only `events`. (`P0-06`, `P0-07`)
- CI pipeline: commit-convention enforcement, build and race-enabled tests, integration tests against real Postgres and Redis, migration round-trip verification, destructive-migration justification, gosec, govulncheck, secret scanning, and a non-root image assertion. Third-party actions pinned by SHA. (`P0-13`)
- ADR-006 through ADR-010 record the backend stack, embedded migrations, the distroless runtime, text-plus-CHECK over native enums, and why `events` has no foreign keys. (`P0-01`)

**Added** — cross-tenant isolation ([record](./records/2026-09-08-P0-08-row-level-security.md))
- Row-level security on 11 tables, keyed to a transaction-scoped `app.current_org_id`. A query with no tenant context returns zero rows rather than every row — fail-closed as a consequence of how SQL evaluates NULL, not as a check someone has to remember. (`P0-08`)
- A storage API with no exported way to query outside a declared scope: every path goes through `WithTenant` or `WithInstanceScope`, both of which set the tenant inside a transaction before returning a queryable handle. `SET LOCAL` rather than `SET`, so a pooled connection cannot carry one request's tenant into the next. (`P0-08`)
- The service refuses to boot if its database role is a superuser, has `BYPASSRLS`, or owns a table — closing the hole flagged in the previous record, where pointing `AUTH_POSTGRES_DSN` at the owner would silently disable every policy with no test failure. (`P0-08`)
- A CI gate failing the build when a table with an `org_id` has no RLS enabled. (`P0-08`)
- `/readyz` now genuinely checks PostgreSQL; it previously reported ready with no dependencies wired.
- Deployed and verified on the VM; `https://auth.zedth.my.id` healthy throughout.

**Operational** — clone-based deploy, and state moved out of the checkout ([record](./records/2026-09-08-clone-based-deploy-and-state-separation.md))
- The VM now deploys by `git clone` / `git pull` rather than by uploaded files. Better, and the right answer to `OQ-11`: a pull needs no inbound access to a machine with no public IP.
- Re-cloning destroyed the signing key, the metrics token, every backup, and both frontend builds — because **runtime state lived inside the code directory**. That was never a decision; it was where things landed, and it stayed until an ordinary operation turned destructive. The service kept running on already-open mounts and would not have survived a restart, which is the worst shape for a fault: invisible until you need it.
- Fixed structurally. `/home/infra/auth-state/` now holds `.env`, secrets, backups and artifacts; the checkout is disposable. The compose files already read every path from a variable, so this was a `.env` change rather than a deployment change — indirection written for another reason, paying for itself.
- **An operation is only safe if the layout makes it safe.** "Do not delete that directory" is not a control: the person deleting it is doing something ordinary and has no reason to suspect otherwise.

**Fixed**
- **No script was executable in a fresh clone.** On Windows git does not track the executable bit unless `core.fileMode` is set, so fifteen scripts were committed `100644` while being executable locally — and `check.sh`'s gate for exactly this passed, because it tested the filesystem rather than the index. A clone gets the index. It surfaced when `secrets.sh` failed with "command not found" while regenerating a destroyed signing key. The gate now reads `git ls-files -s`, and found one more on its first run: `deploy/postgres/init/01-roles.sh`, which Docker executes at database init. (`P0-14`)
- `.env` was mode `664` — world-readable, holding the database passwords. A file recreated by hand takes the shell's umask and nothing was checking.
- Backups were written to the wrong place twice: an invented variable name (`AUTH_BACKUP_DIR`; the script reads `AUTH_BACKUP_DEST`) sent them back **inside the checkout**, reintroducing the original bug. Caught because the new directory was empty after a run that reported success. Read the script rather than guessing its variable names.

**Answered**
- `OQ-11`: no GitHub Actions — the VM has no public IP. Deployment is pull-based. `P0-20`'s "merge to `main` deploys automatically" should be re-read rather than left failing.
- `OQ-12`: local backups accepted for now, S3 or NFS later. The warning on every backup run stays, because it accurately describes a known gap.

---

### 2026-09-11

**Fixed** — the staging console could not be signed in to, and there was nobody to sign in as ([record](./records/2026-09-11-staging-console-bootstrap.md))
- The deployed console was the 2026-09-09 bundle: before `P1-21` gave it a login and before `P1-22`/`23`/`24` gave it any screens. No console application was registered, and staging held **zero users**. `P1-21` through `P1-24` were merged and never deployed, which is what the staging rule exists to prevent — and it went unnoticed because nothing pointed a browser at staging until `P1-27` built something that could.
- **Mail on staging**, as a Mailpit sidecar bound to loopback and deliberately not tunnelled — it is a mailbox of password-set links, one bearer credential per message. Without it an invitation was created and dropped, so no account on that host could ever have a password.
- `AUTH_SMTP_ALLOW_CLEARTEXT`, off by default and logged at `WARN` on every start: the operator asserting the mail hop does not leave the host, which the `smtp://` scheme cannot express. The refusal stays the default, because a relay with no STARTTLS hands an invitation link to anything on the path.
- The console registered through the Management API with `allowed_origins`, and the first administrator created through it and invited by email. **The bootstrap script never learns the password and never sets one** — it prints a single-use link and a person chooses their own, which is `P1-19`'s design used as intended rather than worked around.

**Added** — an end-to-end environment, and a cross-origin policy ([P1-27](./records/2026-09-11-P1-27-test-suite.md), [P1-29](./records/2026-09-11-P1-29-cors.md), [ADR-020](./DECISIONS.md))
- `scripts/e2e-up.sh` brings up everything the browser suite needs in one command — stack, migrations, a signing key, the bootstrap, both demo applications registered through the API, and the console built against the client it just created. CI runs the same command. (`P1-27`)
- Twelve end-to-end tests, all passing in a real browser: sign-in, silent renewal, sign-out genuinely ending the session, an API-driven permission refusal, single sign-on across the two demo applications, and application B refusing a token minted for another. (`P1-27`)
- `FuzzVerify` over the token parser — 944,501 executions, no crash, nothing forged accepted. (`P1-27`)
- `TestTheWholeFlowFitsTogether` — organization → project → application → user → sign-in → token claims, in one integration test, because every stage had a test and nothing asserted they fit. (`P1-27`)
- **Cross-origin access**, split by what an endpoint is: a wildcard with no credentials on the discovery documents and the token endpoint, a per-application `allowed_origins` allowlist on everything that returns personal data, and no headers anywhere else. Closes `PG-17`. (`P1-29`)

**Fixed** — four production bugs, all found in the first hour a browser was pointed at the service
- **The hosted login page could not log anyone in, in any Chromium browser.** `form-action 'self'`, and Chrome enforces `form-action` against the redirect chain a submission produces — so the POST was allowed, the 302 to the registered redirect URI was not. The logout interstitial had it too. (`P1-27`)
- **No public client could complete a login**, and the console could not make a single API call. (`P1-29`)
- **Every role-gated console screen refused everybody**, including an organization owner. The console gates on a `roles` claim the service does not issue until `P2-04`, and read "absent" as "none". Those are different answers; `hasRole` now defers to the API when the token says nothing, which is also the right default — `CLAUDE.md` puts enforcement server-side, and hiding a screen the API would have allowed removes a capability silently. (`P1-27`)
- **Every preflight answered 405.** CORS was route-level middleware, and chi's method-not-allowed path does not run it. (`P1-29`)

**Found**
- **`alg: none` is refused by go-jose, not by our allowlist.** Reverting `allowedAlgorithms` to include `none` and `HS256` left every test green: the library refuses an unsigned JWS on its own and an HMAC algorithm against an RSA key set. The protection is real, doubly held and invisible through `Verify` — so the test named for it was passing for another reason. The allowlist is now asserted directly. (`P1-27`)
- Six security controls reverted in turn, six red builds — `P1-27`'s DoD asked for one. (`P1-27`)
- **The abuse-case coverage map had been stale for three tasks**, listing features that had shipped as "not yet testable" while the tests covering them existed. A checklist only read when it is written is a document about the past. (`P1-27`)
- The local stack could not issue a token: no signing key, and nowhere to put one. `keyctl` now ships in the image so the tool and the service agree on the path by construction, replacing a runbook procedure that had already gone wrong once. (`P1-27`)
- `127.0.0.1` and `localhost` are different sites, so the console's silent-renewal iframe never received the SSO cookie. ADR-019 assumed same-site and did not say so. (`P1-27`)

**Added** — the public quickstart, executed rather than written ([record](./records/2026-09-11-P1-25-public-docs.md))
- `/docs/quickstart` replaces `P0-19`'s placeholder: register an application, run Authorization Code with PKCE, verify the ID token **locally**, call the API. Every command was run against `https://auth.zedth.my.id`, in order, from a clean shell. (`P1-25`)
- `/changelog/phase-1-sso-and-the-management-api`, with a **Known limits** section. A release note listing only additions is a sales page. (`P1-25`)
- The landing page says Phase 1 is built, and the two capability cards that said "Phase 1" now say "Shipped". (`P1-25`)

**Fixed** — three factual errors the execution caught, in the parts a reader copies
- The page showed a `refresh_token` in the token response. One is issued only when `offline_access` is requested; registering the grant type makes it permitted, not automatic. (`P1-25`)
- An `error_description` that was invented from reading the specification, and a `request_id` inside the error envelope — a field the envelope does not have, because `additionalProperties: false`. The correlation id is the `X-Request-Id` header. (`P1-25`)

**Fixed** — two defects found while deploying
- **The site was redirecting HTTPS visitors to HTTP.** Docusaurus builds a directory per route, so `/about` is a 301 to `/about/`, and nginx built that `Location` absolutely from what it sees: `http://$host`, no port, no TLS. Cloudflare's edge and any browser holding the HSTS entry hide it — the request that is not covered is a first visit from a browser that has never seen the host, which is the visit a marketing site exists for. `absolute_redirect off`. (`P1-25`)
- **The archived `1.0` docs snapshot still said the quickstart did not exist**, served at `/docs/1.0/quickstart` and reachable from the version dropdown. An archived page is still a published page making a claim, and nobody re-reads it because it is archived by definition. Re-snapshotted. (`P1-25`)

**Found**
- **The capability audit had been reading the roadmap board incorrectly since `P0-19`.** `statusOf` matched a bolded `**DONE**` against the whole row; the board bolds a status only when the row carries a caveat, so every plain `DONE` read as unfinished. In the direction the check was written that failure is invisible — everything looks less shipped than it is, which only suppresses complaints. It surfaced the moment the check gained its other direction and a capability had to prove it *had* shipped. It now parses the status column. A check that fails safe one way and is silently wrong the other is worth distrusting on sight. (`P1-25`)
- **`PG-26`** — a new deployment cannot be bootstrapped without database access. The first organization needs `INSTANCE_OWNER` and nothing creates the first one; the first application needs a token only an already-registered application can obtain; the console is itself an application that must be registered first. Not a gap in the API contract — a missing operator path, and the first wall a stranger hits. The quickstart says so plainly rather than opening with a step nobody can perform. (`P1-25`)

**Added** — the two demo consumer applications ([record](./records/2026-09-11-P1-26-demo-applications.md))
- `demo/` — a confidential web client and a public SPA, genuinely separate: two binaries, two containers, two `client_id`s, two hostnames, two sessions. Two routes in one process would share a session and would be demonstrating the session rather than SSO. (`P1-26`)
- `demo/internal/verify` — about 200 lines, standard library only, and the only security control either has. `alg` compared rather than obeyed; `typ` exact, which is the half of abuse case A-5 that still works when `aud` is lax; `iss` exact; `aud` containing our own `client_id`; `exp` present and future; the signature over the first two segments **as they arrived**. (`P1-26`)
- `deploy/demo/` and a `Demo applications` section in `check.sh`. `demo/` is a separate module, so nothing in the Go gates reached it — the fixture `P1-27` depends on could have rotted with every check green. One gate asserts `demo/go.sum` does not exist; another that the SPA is never handed a client secret. (`P1-26`)

**Verified on staging** — `https://auth.zedth.my.id`, real TLS, real login, real tokens. 33 assertions, 0 failures
- **One login, two applications.** App B received an authorization code with no login page, then its API returned the same subject App A had rendered. That sentence is `docs/PLAN/01`'s MVP definition of done. (`P1-26`)
- **App B refuses App A's ID token**, 401, naming the audience — with the inverse asserted too, so the refusal is a check rather than a coincidence. (`P1-26`)
- **25 verified requests caused 0 key-set fetches**, counted in the auth service's own log rather than claimed at the consumer. That is `docs/PLAN/12`'s biggest available latency win, measured. (`P1-26`)

**Fixed**
- **A JWKS blip would have rejected every valid token.** The verifier refetched on TTL expiry and failed if the fetch failed — so an auth service having a bad minute took every consumer down with it, which is the coupling local validation exists to remove. It now falls back to a key it already holds and refuses only an unknown `kid`, with an error that deliberately does **not** wrap `ErrInvalid`: "we cannot check" must stay distinguishable from "your credential is bad". (`P1-26`)
- **The SPA's nonce had nowhere real to be checked**, since the browser never opens the token. It now travels to the application's own API and is enforced there. The empty-header refusal turned out to be load-bearing rather than defensive: an absent `nonce` claim compares equal to an absent header. (`P1-26`)

**Found**
- **Three mutations survived because the checks they removed were subsumed by later ones** — `alg`, the no-expiry case, and the bearer prefix each change the *response* rather than the outcome. The tests now assert what is only true when the check is there: refusal before any key is fetched, "no expiry" rather than "expired", and RFC 6750's distinction between an absent credential and a bad one. A surviving mutation is not always a missing test; sometimes it is a check whose value is not accept-or-reject. (`P1-26`)
- **A cleanup trap that could not find its compose file** ran six failing statements and reported success, leaving the staging fixture in the database. The array captured a relative path and the trap fires after the script has `cd`'d away. Removed by hand, verified at zero rows. Same class as `P1-19`'s late-armed trap: a cleanup that fails quietly is worse than none, because the tree looks clean. (`P1-26`)

**Outstanding**
- **`DV-03`** — `demo-a.zedth.my.id` and `demo-b.zedth.my.id` need two Cloudflare tunnel records. Both applications are deployed, healthy and loopback-verified; the containers already believe those are their base URLs, so no redeploy is needed when the records appear. Until then the flow cannot be walked in a browser, which is also what `P1-27`'s Playwright test needs.

### 2026-09-10

**Added** — the users screens and the audit log ([record](./records/2026-09-10-P1-23-P1-24-console-users-audit.md), [chain](../console/docs/implementation-chain-P1-23-P1-24.md))
- The users list, user detail with a real tablist, the two-step invite panel, and the audit log with cursor pagination. Three screens and two components on `P1-22`'s design system, at a fraction of its effort — the shared-table rule paying its second instalment. (`P1-23`, `P1-24`)

**Kept**
- **Flow 1's second safeguard, honoured rather than deferred.** Role assignment is `P2`'s, and dropping step 2 would have removed the moment where access is considered at all — so step 2 stays, says roles arrive later, and gates the send button behind an explicit "no access yet" checkbox. The safeguard's purpose is that the choice is made deliberately. (`P1-23`)
- **Unavailable is not empty.** An empty Sessions tab says this user has none; an unavailable one says we cannot tell you. The Sessions tab says the service *does* revoke sessions today and it is the screen that is missing. (`P1-23`)
- **The deactivation dialog states the consequence, not a warning** — sessions, refresh tokens and live links all stop, which is what `P1-19` does inside the request — and says it is reversible, which "this cannot be undone" would have got wrong. (`P1-23`)
- **The audit log filters no payload and offers no page numbers.** A second redaction policy in the browser would drift from the real one; page numbers on a keyset cursor mean an offset query against a table with no ceiling. (`P1-24`)

**Fixed**
- **The API client captured `globalThis.fetch` at module load**, so anything installed afterwards was ignored — instrumentation, a late service worker, a polyfill. Resolved per call now. (`P1-23`)
- **An empty base URL produced relative request paths**, which nothing outside a browser can parse; the failure is `Invalid URL` from a layer naming neither the console nor the endpoint. Same-origin is spelled `window.location.origin` now. (`P1-23`)

**Found**
- **A test harness that answered every call with the success body.** With the client passing a `Request` object, `String(input)` produced `"[object Request]"`, which matched no branch of any stub handler — including the `POST` whose failure the test existed to check. It failed rather than passing vacuously only because it asserted on the error's presence; a test asserting an error's absence would have been green and meaningless. (`P1-23`)

**Added** — the first three console screens ([record](./records/2026-09-10-P1-22-console-screens.md), [chain](../console/docs/implementation-chain-P1-22.md))
- Organization Overview, the project list and the Applications tab, plus the design-system components they compose from: `Button`, `Table`, `Badge`, `Modal`, `ClientSecretModal` and the four state components. The components are the larger half, which is what `docs/UI-UX/08`'s "no screen invents its own table" rule buys — `P1-23` and `P1-24` add screens rather than tables. (`P1-22`)
- The implementation chain committed alongside the code, with "not applicable" written out where it applies. It found three decisions that would otherwise have been made by accident, including the per-card dashboard error the obvious implementation gets wrong. (`P1-22`)

**Kept**
- **The four states are a set, and the types enforce it.** `EmptyState` takes `filtered` — "no projects yet" and "none match that search" are different copy and different recovery — and `ErrorState` takes a kind, where a `permission` refusal gets **no** retry button, because the same request will be refused again. (`P1-22`)
- **The client secret dialog resists Escape and gates `Done` behind an acknowledgement.** Every choice follows from the service genuinely being unable to show it again rather than from a convention, and it is not opened at all for a public client. (`P1-22`)
- **`color-danger` stayed reserved.** A `deactivated` badge and a "no secret" state were both tempting and neither is a destructive action; `Badge` has no danger tone at all. (`P1-22`)

**Added** — the console logs in ([record](./records/2026-09-10-P1-21-console-login.md), [spec](./specs/P1-21-console-login.md))
- Authorization Code with PKCE in the browser, through the same hosted login page and the same endpoints any other `type: spa` client uses. **It changed no backend code**, which is the measure of the dogfooding constraint rather than a happy accident. (`P1-21`)
- `RequireAuth` on the route rather than on the navigation item, so a screen the claims do not permit is unreachable by typing its URL. It says in three places that this is a user-experience feature and the API is the only enforcement point. (`P1-21`)
- Silent renewal with `prompt=none` in a hidden iframe, a four-state machine that keeps "we are finding out" distinct from "you are signed out", and a 401 recovery whose retry belongs to the caller — replaying inside the middleware would replay a `POST` as readily as a `GET`. (`P1-21`)

**Decided**
- **ADR-019**: the console's access token lives in memory only, recovered by `prompt=none` against the SSO session. Not `localStorage`, where a Management API token outlives the tab, the browser restart and the incident response. The claim is stated precisely: in-memory is not immune to XSS — it removes persistence and narrows the window. (`P1-21`)

**Found**
- **A test hook nearly went into production code.** The first E2E draft had the console read `window.__E2E_CLIENT_ID` so a test could retarget the running bundle at a freshly seeded application — a test-only path in the one file whose job is deciding where authorization codes are sent. The console is built with its own client id instead. (`P1-21`)
- **Adding the session bar broke twelve shell tests, and that is the wiring check working.** `useAuth` throws outside a provider; making it tolerant would have removed the failure and the check with it. (`P1-21`)

**Added** — the audit log read ([record](./records/2026-09-10-P1-20-audit-log-read.md))
- `GET /v1/organizations/{org_id}/events`, with filters for event type, actor and a half-open time range. No migration: `events` has been partitioned, indexed and append-only since `P0-07`. (`P1-20`)

**Kept**
- **One operation, and there will never be more** — asserted against what the router registers, not against what the package implements. "We did not write a delete handler" is a statement about intent. Backed by every other method answering 405/404 and by the application role being unable to `UPDATE` or `DELETE` `events` at all, which is what makes the missing endpoint a privilege guarantee rather than a promise. (`P1-20`)
- **Newest first, alone in this API.** An audit log is read from the end, and `events_org_created_at_idx` is `(org_id, created_at DESC)` because `P0-07` expected it. The cursor and the API's `id` both carry the timestamp as well as the id, because the table is partitioned and a bare id is not unique across partitions — a consumer treating it as one would deduplicate two real events into one. (`P1-20`)
- **Eleven filter combinations against a neighbour seeded with the same event type, actor id and instant**, because "no combination reaches across tenants" is a claim about the combinations nobody thought of. No `org_id` predicate anywhere; RLS supplies it. (`P1-20`)

**Fixed**
- **The audit log was not append-only on staging.** `events` and its four live partitions carried `auth_app=arwd` — the service role could rewrite the record of what it had done. Both migrations that revoke those privileges read correctly and a partition created today is fine; the cause is that **golang-migrate never runs an applied version again**, so a database migrated before the `REVOKE` was written keeps what `ALTER DEFAULT PRIVILEGES` granted at `CREATE TABLE`. `20260910000019` repairs the parent and every partition and **refuses to finish** if any relation is still writable. `check.sh` gained a gate beside the row-level-security one, proven to fail by granting `UPDATE` locally. Found by a smoke test, not by the suite. (`P1-20`)
- **"Append-only at the database level" is imprecise** and now says so: it is append-only **for the application role**. The owner retains `UPDATE` and `DELETE`, necessarily — it runs the migrations — so anyone holding the owner DSN can rewrite history, and the deploy path uses it. (`P1-20`)

**Found**
- **A payload that is not an object cannot exist** — `events_payload_object` is a `CHECK`, so the test written to prove the reader tolerates one could not create the state. The nil fallback stays as defence in depth; the test now asserts the guarantee that makes it unreachable. (`P1-20`)
- **`events` has no partitions in the past.** `P0-12`'s maintenance creates them three months ahead, not behind. (`P1-20`)

**Added** — the user lifecycle ([record](./records/2026-09-10-P1-19-users.md), [spec](./specs/P1-19-users.md))
- Seven `/v1` user operations plus two hosted pages — `/login/forgot` and `/password/set` — which are unauthenticated HTML and deliberately not under `/v1`. This is the task that makes the product usable by somebody who is not a database administrator. (`P1-19`)
- `internal/mail`: SMTP, plain text, no provider SDK (**ADR-018**, closing **`OQ-04`**). (`P1-19`)
- `users.email_verified_at`, closing **`PG-18`**. Set when an invitation is accepted through a link sent to that address; **a reset does not set it**, because widening the claim would be a security statement made by accident. Cleared when the address changes. (`P1-19`)
- `auth_mail_send_failures_total`, and a per-**recipient** mail bound. The counter is keyed on the recipient because invite flooding is aimed at a third party's mailbox — a per-caller bound leaves it untouched, since the caller is entitled to be there. (`P1-19`)

**Kept**
- **No password crosses the user API in either direction**, and the reset link is not in the response to the administrator who triggered it. An account whose first password was chosen by somebody else is one its owner cannot be held responsible for, and an administrator who could read a reset link could take over any account while leaving a trail saying only "user updated". (`P1-19`)
- **The forgot endpoint's two answers are compared on bytes** — full body, status and headers — for a real address and an unknown one, with a deactivated account matching too, a timing comparison, and the control that exactly one message was sent across the two requests. No audit event is written for an unknown address: one per probe would be the enumeration list stored durably. (`P1-19`)
- **Deactivation is three revocations plus a cache tombstone**, all in the request. The status alone stops only the next login; the cache is the subtle one, because the table would say revoked while the cache still said valid and the cache is what the next request reads. Tested through a real session and a real refresh token rather than by reading a column. (`P1-19`)
- **Single use is the database's decision** — one conditional `UPDATE`, raced by sixteen goroutines, because a sequential test passes against a read-then-write. A password the policy refuses does not burn the token. (`P1-19`)

**Found**
- **The shared `Deps` constructor `P1-18` predicted is not possible.** It would import every handler package, and each has an in-package integration test that would import it back — a cycle. Making four large test files external costs more than the one line per harness. Recorded where the interface is declared. (`P1-19`)
- **A sixteen-goroutine race was hoping for a race rather than causing one.** A mutation replacing the conditional `UPDATE` with a read-then-write **survived** it: under serial execution a read-then-write is correct, so the bug only shows when two transactions overlap — and scheduling plus connection acquisition kept them from overlapping. Replaced with a test that forces it: one transaction consumes and stays open while a second consumes the same token, and only then does the first commit. (`P1-19`)
- **Every hosted-page test failed on the password policy, and that was the policy working.** The set-password page has no rules of its own; it uses `P1-02`'s evaluator over the organization's settings, which is why a lowercase test password was refused. (`P1-19`)

**Added** — the application endpoints ([record](./records/2026-09-10-P1-18-applications.md), [spec](./specs/P1-18-applications.md))
- `GET`, `POST .../projects/{project_id}/applications`, `GET`, `PATCH`, `DELETE .../{application_id}`, and `POST .../{application_id}/rotate-secret`. No migration and almost no new logic: `P1-05` already owned secret generation, hashing, redirect canonicalisation, the grant rules and the audit events. (`P1-18`)
- `client.ErrInvalid`, wrapping all twenty validator messages, so a caller mistake is a `400` carrying the reason. (`P1-18`)
- `client.GetInProject` and `client.List` — the project predicate in one place every other operation passes through first. (`P1-18`)

**Found**
- **A caller's typo was a 500.** Validation errors were told from internal ones by matching on the error text; `P1-05`'s validators share no common prefix, so a wildcard redirect URI, a removed grant type and a malformed URI all arrived as `500 An unexpected error occurred`. A string check standing in for a type, and it did not work. (`P1-18`)
- **The audit guard could not see any application mutation.** `P1-05`'s store writes straight at `audit.Writer`, which does not mark `P1-15`'s per-request trail — so every successful mutation would have incremented a metric that is supposed to be permanently zero. **A false alarm on every normal request is worse than a missing one**: it is the alert that gets muted. `NewStore` takes an interface now, and the Management API hands it an adapter. (`P1-18`)
- **`oapi-codegen` decodes an optional request body unconditionally.** `requestBody: {required: false}` still produced `400 can't decode JSON body` for a `POST` with none. `overlap_hours` moved to a query parameter rather than requiring `{}` on the one operation people perform under stress. (`P1-18`)
- **An update was not canonicalising its redirect URIs, and every test passed.** Found by a mutation that survived: `Application.Validate` already rejects a bad URI, so removing `canonicalise` from `Update` removed only the *canonicalisation* — which nothing checked. Redirect matching is exact string comparison against the stored form, so a client updated with `HTTPS://App.Example.TEST/cb` would never match the browser's `https://app.example.test/cb`. (`P1-18`)
- **An import cycle from the third required handler.** `httpserver.New` refuses a `/v1` chain missing any half of the Management API, so each endpoint package's harness names every other one; this package's check into `internal/project` then closed a loop with `P1-17`'s own harness. The dependency bought nothing and is a bare `SELECT EXISTS`. At four handlers the answer is a shared `Deps` constructor, not a weaker guard. (`P1-18`)

**Kept**
- **RLS is the tenant boundary, not a general-purpose filter.** `applications.project_id` is not a tenant column, so two projects in one organization are one tenant to the database. The project boundary is an ordinary predicate, tested with the same caller, role and organization through the wrong project's path — and paired with the same operations succeeding through the right one. (`P1-18`)
- **The secret leaves the process exactly twice** and the test asserts its *characters* appear in no subsequent body, not that a field is absent — which would pass against a service returning it under another key. The stored hash and a half-length prefix are checked too, each probe paired with `has_secret: true` so the absence is not simply a lost credential. (`P1-18`)

**Added** — the project endpoints ([record](./records/2026-09-10-P1-17-projects.md))
- `GET`, `POST /v1/organizations/{org_id}/projects` and `GET`, `PATCH`, `DELETE .../{project_id}` — CRUD for the container an application, a role and, from Phase 4, a project grant all hang from. No migration: `projects` has had its RLS policy, its per-tenant unique index and its `ON DELETE RESTRICT` references since `P0-07`. (`P1-17`)
- `project.created`, `project.updated`, `project.deleted`, written in the same transaction as the change. The rename event records the previous name; **a rename to the same name writes nothing**, because an audit log full of "renamed Billing to Billing" is one nobody reads. (`P1-17`)
- `PROJECT_OWNER` reserved with a test that it grants nothing — `403` on every project endpoint, paired with the same caller holding `ORG_ADMIN` getting through, so the refusal is about the role rather than about the fixture. Phase 2 grants an existing role rather than introducing one. (`P1-17`)

**Found**
- **A boot-time guard that broke a test harness at runtime.** `httpserver.New` refuses a `/v1` chain with any half of the Management API missing, so `P1-16`'s integration harness — a real server, built before projects existed — panicked on every test. Caught by `check.sh`, not by the compiler: the harness is behind a build tag. The guard is right and stays; what to watch is that every endpoint task from here adds a required field every existing harness must name. (`P1-17`)

**Kept**
- **A tenant enforced by shape rather than by check.** The card said "never trust an `org_id` supplied in the body"; `store.go` has no `org_id` parameter in it anywhere, so there is nothing to trust because there is nowhere to put it. `Create` reads the organization from the transaction's own scope, and no query carries a tenant predicate — which is also what makes the RLS test honest, since a predicate would make it pass whether or not the policy existed. (`P1-17`)
- **Deletion refuses with counts, not with a constraint violation.** A project with applications or roles attached answers `409` with `details` naming how many of each. The foreign key would stop it either way, but "violates foreign key constraint applications_project_id_fkey" is not something to put in front of an administrator and cannot say *how many*. Not cascaded: deleting a project would take every OIDC client in it, and every consumer configured against those client ids would stop authenticating. (`P1-17`)
- **Hard delete, unlike `P1-16`'s organizations.** A project is not a tenant boundary and owns no audit history of its own — `events` carries `org_id` and no foreign key — so there is nothing for a tombstone to preserve. (`P1-17`)

**Added** — the organization endpoints ([record](./records/2026-09-10-P1-16-organizations.md), [spec](./specs/P1-16-organizations.md))
- `GET`, `POST /v1/organizations` and `GET`, `PATCH`, `DELETE /v1/organizations/{org_id}` — the first real `/v1` surface, generated from the contract and running behind `P1-15`'s chain. Each handler is short because everything cross-cutting happened before it ran. (`P1-16`)
- `organizations.deleted_at`, closing **`PG-22`**. Soft delete: the row survives, the organization is `404` everywhere, its domain is released so it can be claimed again, every session in it is revoked, and its audit history is untouched. (`P1-16`)
- `management.Policy` — the permission of every `/v1` route in one table, with a test that walks what the router **actually registers** and fails on any route without an entry. An unannotated route is refused rather than opened; this is what stops "refused" from silently meaning "broken". (`P1-16`)

**Found**
- **`P1-15` shipped a cross-tenant capability that returned nothing.** `InScope` sent an `INSTANCE_OWNER` acting on another organization through `WithInstanceScope`, where `current_org_id()` is `NULL` and every tenant policy is false for every row. Not a refusal — an empty result, with no error and no log line. `P1-15`'s test passed because its handler never touched a tenant-scoped table. A request that names a target organization is now scoped to that organization, whoever the caller is, which is stricter than what it replaced. (`P1-16`)
- **`additionalProperties: false` is documentation, not enforcement.** `oapi-codegen` renders it as a struct and `json.Unmarshal` discards the rest, so `{"settings":{"mfa_requried":true}}` would have been accepted and echoed back without it — an administrator believing MFA was on. The raw body is now kept so the handler can check the keys actually sent. (`P1-16`)
- **A third error path in the generated router.** `ChiServerOptions.ErrorHandlerFunc` handles parameter binding, which runs before the strict wrapper — so a malformed organization id answered `text/plain` naming `*uuid.UUID` while the other two paths were correctly wired. (`P1-16`)
- **The generated router was mounted where nothing is logged.** Correct for probes, wrong for `/v1`: a management request that is neither logged nor timed is one nobody can investigate. It moved to the main mux, and the probes keep their quiet by name. (`P1-16`)

**Changed** — the API contract, amended deliberately
- `ResourceId` becomes a UUID, closing **`PG-23`**. It specified prefixed sortable ids while `docs/PLAN/04`, the access token's `org_id` claim and the already-shipped OIDC `sub` all use UUIDs. Prefixing part of the surface gives one user two identifiers; prefixing all of it means changing a protocol field integrators have stored. The reasoning lives in the schema description, not only in the backlog. (`P1-16`)
- The `Forbidden` response no longer claims a cross-tenant `403` in the same paragraph where it argues for a `404`. It now says what `P1-15` implements. (`P1-16`)

**Added** — the Management API foundation ([record](./records/2026-09-10-P1-15-management-api-foundation.md), [spec](./specs/P1-15-management-api-foundation.md))
- `internal/management`: the permission model, bearer authentication, tenant scoping, `docs/PLAN/05`'s error envelope, keyset pagination, `Idempotency-Key`, per-client rate limiting and the audit guard — the mechanics every `/v1` endpoint depends on, built once because a control implemented per endpoint is one that will be missing from one of them. No endpoints; `/v1` is mounted and empty until `P1-16`. (`P1-15`)
- `idempotency_records`, closing **`PG-21`**. PostgreSQL rather than Redis: the guarantee is to a caller retrying after a failure, and the failure that prompts a retry is the kind of event that also restarts things. The request is stored as a hash, never as itself. (`P1-15`)
- Per-`client_id` request quotas with `X-RateLimit-*` on every response, closing **`PG-19`** for `/v1`. A different mechanism from `P1-13`'s: that one counts failures to make guessing expensive, this one counts requests to bound a client whose credentials are valid and stolen. Rotating a secret does not reset the bound. (`P1-15`)
- `auth_management_unaudited_mutations_total`, which should be permanently zero. `docs/PLAN/09` requires every security-sensitive action to leave a record, and that requirement fails as one handler nobody remembered — invisibly, until an incident needs the record. (`P1-15`)

**Found**
- **A documented control that existed only in a comment.** `errors.go` said another organization's resource answers `404` rather than `403`, so an id cannot be probed for existence; `Require` wrote `Forbidden` for every authorization failure, and the unit test asserted `403`. Abuse case A-3 was open for as long as the comment had been there. (`P1-15`)
- **A sweep that deleted nothing and reported success.** `Sweep` ran instance-scoped, where `current_org_id()` is `NULL` and the RLS policy matches no row — the `P0-20` shape exactly. Caught only because the test asserts the count rather than the absence of an error. Now a `SECURITY DEFINER` function, as `P0-12` and `P1-11` already do. (`P1-15`)
- **A replay that returned different bytes.** The stored response was `jsonb`, which reorders keys and collapses whitespace, so a retry received equivalent JSON and a different document — silently broken for any client comparing a hash, an ETag or a signature. Now `text`. (`P1-15`)
- **Two failures in the verification tooling itself.** A mutation harness with the wrong package path reported `SURVIVED` for tests that never ran, because `go test -run` prints `ok` when the pattern matches nothing. And `httptest.ResponseRecorder.Header()` is live rather than the snapshot, so a test asserting on it passes even when the header was written too late for a real client to receive. Both were making checks pass for no reason. (`P1-15`)

**Added** — authentication audit events ([record](./records/2026-09-10-P1-14-authentication-audit.md))
- The user agent on `user.login.success`, `user.login.failed` and `user.lockout`, bounded at 512 bytes. It is what distinguishes "signed in from a new laptop" from "somebody signed in as them"; the submitted address is still on none of them. (`P1-14`)
- Verification the emitting did not have: no credential material in **any** payload one full login flow produces, ordering and timestamps that an incident timeline can rely on, and `EXPLAIN` asserting each of the three documented access patterns uses an index. (`P1-14`)

**Found**
- **`P1-13`'s lockout event was never written.** It called `WithTenant` with an empty organization, which returns `ErrEmptyOrgID` and does nothing, and the error was discarded. Its Definition-of-Done item had been ticked on a unit test whose fake tenant ignores the organization entirely — the vacuous-verification pattern in a new shape: not a check that cannot fail, but a check at the wrong LAYER for the claim it was used to support. Lockouts are now recorded against the client's organization and asserted against a real database. (`P1-14`)
- **Reading the audit log in a test is its own trap.** The service's role is tenant-scoped, so reading `events` through it outside a transaction returns nothing and every assertion passes by seeing no rows — the same trap `P1-08` recorded. The tests read as the owner, and each carries a control that fails when the table is empty. (`P1-14`)
- A test of mine failed against a service doing nothing wrong, because the password it submitted (`"wrong"`) is a substring of the legitimate reason class `"wrong_password"`. (`P1-14`)

**Added** — login rate limiting ([record](./records/2026-09-10-P1-13-rate-limiting.md), [spec](./specs/P1-13-rate-limiting.md), [ADR-017](./DECISIONS.md))
- A per-address and a per-IP bound, both cooldowns rather than lockouts, both self-clearing on a TTL with no unlock endpoint and no cleanup job. `docs/PLAN/17`'s Phase 1 acceptance criterion — a simulated brute force is demonstrably blocked — now has a test that says so. (`P1-13`)
- **Counters are keyed on the normalised SUBMITTED ADDRESS, not on a resolved user id.** A counter keyed on a user would only exist for addresses that have accounts, so "too many attempts" would confirm the account exists and undo `P1-12`'s enumeration defence with its own rate limiter. Keyed on the submission, it exists for an address with nobody behind it too — which is what lets the login page say something true and specific here when every other refusal on it is deliberately vague.
- **`httpserver.ClientIP`**: a configured client address, read from a header only when the immediate peer is inside a trusted CIDR. Needed because `cloudflared` reaches the published port from the Docker gateway, so `RemoteAddr` is the same for every user in the world and a per-IP bound computed from it is a global one a single attacker could use to lock everybody out. Both settings or neither; a list in the header is refused rather than parsed; a bad CIDR is reported at startup rather than dropped.
- **ADR-017**: the limiter fails open when Redis is unavailable, and says so every time. Failing closed converts a cache outage into a total authentication outage and hands anybody who can reach Redis a bigger win than the brute force. What makes it tolerable is Argon2's 50-100ms per attempt, a floor that does not depend on Redis.
- `BL-05`: `AUTH_CLIENT_IP_HEADER` is not set on staging.

**Found**
- **Dead code that read like a security control.** `Evaluate` had a free-allowance check whose two branches returned the same thing — a mutation flipping its comparison broke no test. It had a comment explaining its off-by-one reasoning and decided nothing; the real allowance is enforced in `Next`. A reader auditing the file would have found a plausible bound in the function named `Evaluate` and stopped there. Deleted. (`P1-13`)
- **Two mutations of mine that proved nothing**, both the same shape: removing one of two cap checks left the cap in place, and changing `Evaluate`'s comparison left `Next` in charge. A mutation that does not actually remove the control says nothing about the test. (`P1-13`)

**Added** — RP-initiated logout ([record](./records/2026-09-10-P1-10-logout.md), [spec](./specs/P1-10-logout.md))
- `GET` and `POST /oidc/logout`, advertised by discovery as `end_session_endpoint`. The session lifecycle closes: `P1-12` starts one, `P1-11` maintains it, this ends it. (`P1-10`)
- **A GET logs somebody out only when the request proves it came from a party that already holds a token for that very session** — an `id_token_hint` that verifies and whose `sid` and `sub` match the cookie's session. Everything else gets a confirmation click, because a GET is triggerable by any page on the internet and acting on a bare one is a forced-logout CSRF. A hint for somebody ELSE's session logs nobody out: not its own subject, and not the visitor.
- The hint's **expiry is deliberately not checked**. An ID token lives five minutes and a user signing out an hour later is the ordinary case; the hint is evidence of who initiated the request, not a credential being honoured, and it still has to match the live session.
- **Clearing the cookie is not logging out.** The row is revoked and the cache invalidated after the commit; the cookie is cleared as well, never instead. Tested as the consequence — the same cookie replayed at `/oauth/authorize` must land on the login page — rather than as a `revoked_at` column, which would pass against a system that keeps honouring the cookie from cache.
- "Log out of all sessions" ends every session **and** revokes the refresh tokens. Without the second half an application holding one mints a fresh access token minutes later. Unchecked by default: signing out of one application should not silently end the others.
- `post_logout_redirect_uri` is matched exactly, and an unregistered value is refused with **no redirect at all** — reporting the error by redirecting to it is the open-redirect vulnerability itself. An unknown client and an unregistered address answer identically.
- `PG-20`: `docs/PLAN/05` treats RP-Initiated Logout and Back-Channel Logout as one specification. They are two, and read literally the sentence defers an endpoint the same document lists as core. `DF-09` narrowed to back-channel alone.

**Added** — token introspection and revocation ([record](./records/2026-09-10-P1-09-introspect-revoke.md), [spec](./specs/P1-09-introspect-revoke.md))
- `POST /oauth/introspect` (RFC 7662) and `POST /oauth/revoke` (RFC 7009), both advertised by discovery. (`P1-09`)
- **A client may only see or destroy tokens issued to itself**, and another client's is answered exactly as an unknown one — `{"active": false}` or `200` and no action, never a `403`, which would confirm the token exists and belongs to somebody. The check lives inside the same function that identifies the token, because separating them invites a call site that does one and forgets the other.
- Every negative answer is the identical bytes, from a package-level value rather than a literal per branch. Seven cases compared as whole responses with controls at both ends.
- Introspection requires a **confidential** client — stricter than RFC 7662, because a public client is one anybody can impersonate by reading a `client_id` out of a browser URL. Revocation admits public clients, as RFC 7009 contemplates: it can only destroy a credential the caller already holds.
- Revoking a refresh token takes its **whole family**. Revoking an access token cannot work — it is a signed JWT nothing looks up — so it revokes the refresh tokens for the same session **and client**, and the OpenAPI description says plainly that the presented token keeps working until it expires. Session alone would let one client's logout throw away every other application's refresh token in the same SSO session.
- `PG-19`: per-client rate limiting has a requirement in the card and no owner anywhere in Phase 1.

**Found**
- **Audit redaction matches key NAMES, not values.** A mutation that wrote the token into the audit payload as `token_hash` was caught by `audit.redactPayload` — but the same value under `revoked_token` sails straight through, because `_` is not one of the separators `IsSensitiveKey` splits on. The two layers cover different things: redaction stops the keys somebody thought of, the test stops the ones nobody did. The natural conclusion from "the audit writer redacts credentials" — that a call site cannot leak one — is wrong; it just has to name the field something new. (`P1-09`)
- **A mutation that was not a weakening.** Substituting `RevokeForSessionAndClient` for `RevokeFamily` left the family test passing, because the sibling shares both the session and the client. Proving the test works needed a mutation that revokes exactly one row of the lineage. A mutation that does not actually remove the control proves nothing about the test. (`P1-09`)
- Every negative unit test panicked on a nil database, because every negative case falls through into the refresh lookup. The tempting fix — nil-guarding the lookup — would have turned a construction error into every refresh token silently reporting inactive; the seam was the honest fix. (`P1-09`)

**Added** — the userinfo endpoint ([record](./records/2026-09-10-P1-08-userinfo.md), [spec](./specs/P1-08-userinfo.md))
- `GET` and `POST /oauth/userinfo`, returning the claims the presented access token's scopes authorise and nothing else. Discovery now advertises all four endpoints a conforming client configures itself from. (`P1-08`)
- **The scope mapping is tested for absence**, with the exact key set asserted rather than a subset. A handler that returned every claim regardless of scope passes every "is `email` there when `email` was granted" test anybody will write; only an exact comparison catches it. `userinfo.Subject` deliberately cannot hold `Status` or `MFAEnabled`, so what no scope authorises is not in the struct to leak.
- **Revoking the session invalidates the token immediately.** `docs/PLAN/04` argues against looking access tokens up on the hottest path; this is neither storing one nor the hottest path, and the liveness test is a predicate in the user read that was happening anyway. Without it a user who logs out keeps being described for the token's remaining ten minutes.
- Every unusable token — expired, forged, wrong audience, revoked session, deactivated user, `client_credentials` — gets the identical `401`, compared byte for byte across eight failure classes. `insufficient_scope` is the deliberate exception and is checked last, so a forged token is never told its scopes were the only problem.
- **`signing.Verifier.Verify` now takes a mandatory `wantType`**, rather than a strict method beside a permissive one — a pair where the shorter name is the unsafe one is a pair where the unsafe one gets called. The verifier had no caller at all before this: the service could sign tokens and had never verified one of its own.
- `PG-17` (no CORS policy exists anywhere in the plan, and two Phase 1 consumers need one) and `PG-18` (`email_verified` has no column, so the claim is omitted rather than asserted false).

**Found**
- **The `sid` claim had never been exercised by anything.** The token endpoint's test fixture pinned `SessionID: ""`, so no issued token ever carried one — and `/oauth/userinfo` looks the session up by it. The production path was right; nothing tested it, and a regression dropping `SessionID` from either grant would have broken no test while making every real token fail at userinfo. The fixture now creates a real session, which also exercises the refresh grant's liveness check for the first time. A fixture that pins a field to its zero value quietly removes that field from every test built on it. (`P1-08`)
- **A test that looked sharper than it was.** The end-to-end "an id_token is refused as a bearer credential" test kept passing with the `typ` check removed, because an id_token's `aud` is the client and the audience check caught it. Two independent controls, which is the design working — but the test now says so, names the test that proves the `typ` half sharply, and asserts the two distinguishing properties are still true of the token. Correcting the claim rather than weakening the design so one test could carry it. (`P1-08`)

**Changed** — the AI-execution folder structure ([record](./records/2026-09-10-reference-docs-under-docs.md))
- `PLAN/`, `UI-UX/` and `SECURITY/` moved to `docs/PLAN/`, `docs/UI-UX/` and `docs/SECURITY/`, matching the structure the owner uses in `zed378/wedding-saas`. New `docs/README.md`. `TASKS/` and `MEMORY/` did not move — they were already identical in shape, which is the half of the structure that actually governs how an agent executes.
- 226 files rewritten. The three folders had no outbound relative links at all, so nothing inside them changed; every reference outside was prose in a comment or a markdown link, with the single exception of `.github/CODEOWNERS`.
- The ten-folder topical taxonomy (`ARCHITECTURE/`, `API/`, `DATABASE/`, …) was deliberately **not** copied: this plan keeps one document per topic where that one keeps a folder per topic, and matching it would mean authoring new content rather than moving folders. `docs/README.md` says so.

**Found**
- **`go vet ./...` does not compile files behind a build tag**, so it passed while `-tags=integration` did not — a stale `signing.Verifier.Verify` call site in the token package's integration test. Any exported-signature change in this repository needs `go vet -tags=integration ./...`. (restructure, `P1-08`)
- A public changelog entry linked to the roadmap on GitHub by absolute URL; the move made it a 404 and the mechanical rewrite fixed it. Nothing in CI checks external links.
- **`BL-04`**: the generated public API reference cites internal plan documents by bare path, from `description` fields in `openapi.yaml`. Not a leak — the repository is public — but a bare path with no link tells an integrator nothing.

---

## Phase 1 — MVP: Core Authentication and SSO

**Added** — the hosted login page, and a human can log in ([record](./records/2026-09-09-P1-12-login-page.md), [spec](./specs/P1-12-login-page.md))
- `GET`/`POST /login` and `GET /login/forgot`, server-rendered by the auth service itself with **no JavaScript at all** — which is what makes `default-src 'none'` an achievable policy rather than an aspirational one. (`P1-12`)
- **The loop closes.** `P1-06` redirected to `/login` and `/login` was a 404; the capability audit may now call single sign-on shipped, which it correctly refused to do when `P1-06` and `P1-07` landed alone.
- **A wrong password and an unknown address are byte-identical responses** — status, every header, and the body. Tested by submitting the *same* address twice with the account deleted in between; comparing two different addresses would have forced the assertion to be loosened until it tested nothing. A locked account, a deactivated one, and an account with no password give the same answer, at the same cost.
- Two design choices fell out of wanting that test to be strict: the inline stylesheet is whitelisted by its **SHA-256 hash rather than a nonce** (a nonce changes every response), and a failed submission **does not re-issue the CSRF cookie** (so no `Set-Cookie` differs). The header comparison dumps every header in sorted order rather than checking a list — `Content-Length` is the one a list forgets.
- CSRF by double-submit with the `__Host-` prefix and `SameSite=Lax`. The prefix is the control that matters: without it an attacker holding any subdomain can set the cookie and then knows its value, which is the standard break of the naive pattern.
- **No query parameter is rendered on the page at all**, so the reflected-XSS abuse case is answered by there being no code path rather than by careful escaping.
- `P1-06` gained an exported `Peek`/`Resume` seam, and its store a `PeekPending` alongside `LoadPending`, so only a *successful* login spends the pending request.
- `PG-16`: organization branding is in `docs/PLAN/01`, bounded by `docs/UI-UX/05`, given a screen by `docs/UI-UX/08` and already implemented in the console — with no column, key or documented shape to read it from. Closed with no schema change by specifying `settings.branding`. Nothing writes it until `P2-14`, so every organization renders unbranded today.

**Found**
- **Consuming the pending request on every submission would have given every account exactly one attempt at its password** — mistype it once and the flow is destroyed, with no way back to the application, because the whole point of the opaque reference is that the destination is not in the URL. Split into a free read and a consuming success. (`P1-12`)
- **Cloudflare injects its Web Analytics beacon into the login page at the edge**, and the page's `default-src 'none'` refuses it. The control working on a real injection rather than a synthetic one — and `BL-03`, because it should be turned off at the edge too, rather than a header being the only thing between a password form and a third-party script. (`P1-12`)
- **The capability audit declared single sign-on shipped, and it had not.** The protocol is complete; a visitor still cannot register an application (`P1-18`) or create a user (`P1-19`), so there is nothing to sign in to and nobody to sign in as. The same lesson the audit already carried in a comment, arriving a second time one layer out — the task list has to encode *usable by a visitor*, not *implemented*. Fixed by extending the list, not by relabelling the card. (`P1-12`)
- **The same audit checked whether `"Phase 1"` appeared anywhere on the page**, and two cards carry that label — so deleting it from one would have passed. It now finds the label inside the card it belongs to, demonstrated by removing it from one card and watching the check fail. (`P1-12`)
- Two coverage floors tripped the moment the new files landed — `internal/authn` and `internal/oauth/authorize`. Closed with tests rather than by lowering the floor. (`P1-12`)

**Fixed** — the nightly backup had not run since the state relocation
- **`P0-14` moved runtime state out of the code checkout; the backup unit's `ReadWritePaths` did not follow.** systemd refuses to start a unit whose `ReadWritePaths` names a directory that does not exist, so the service died with `226/NAMESPACE` before `backup.sh` executed one line — every night from 2026-09-08. The failure was maximally quiet: `systemctl list-timers` reported the timer healthy the entire time, because the *timer* was healthy. It fired exactly as configured and the service it triggered died instantly. (`P0-20`)
- The installed unit had been hand-edited to correct `AUTH_ENV_FILE` while the repo copy had not, so the two had drifted and the repo was the stale one. Both corrected, the unit reinstalled, and a verified backup taken: 90KB, 19 tables, row counts matching the source.
- **`BL-01` opened.** This is `P0-11`'s lesson arriving somewhere new — a rule that must catch "stopped happening" cannot be a comparison against a value that is never emitted, and a backup that fails to start emits nothing. What is needed is a freshness signal (`time() - last_success > 36h`), not a failure counter.

**Added** — the token endpoint, and the flow closes ([record](./records/2026-09-09-P1-07-token.md), [spec](./specs/P1-07-token.md))
- `POST /oauth/token`: three grants, client authentication by Basic or form post, PKCE verification, signed ID and access tokens, opaque refresh tokens stored as hashes. (`P1-07`)
- **A consumer can now complete a login end to end.** `P1-06` had been issuing codes nothing could redeem; `P1-02`, `P1-05` and `P1-11` were packages with no callers. Discovery advertises both endpoints a conforming client needs, so **`P1-04`'s two deferred DoD items are now true and ticked** — which only worked because the deferral named whose job it was.
- **The three token types are deliberately different things.** An ID token is an assertion *about* the user with `aud` = the client; an access token is a capability *at* a resource server with `typ: at+jwt` (RFC 9068) and a different `aud`. Two tokens that differ only in their claims are two tokens somebody eventually swaps.
- **The refresh token is opaque, not a JWT**, and the second reason is the one worth keeping: it must be revocable, so it must be looked up — but `P1-03` also found that sixteen encodings of one signature all verify, so a JWT's string form is a poor key for the reuse detection `P3-06` will build on this. An opaque value has exactly one representation.
- **The code is consumed before the client, redirect URI or verifier is checked**, so a wrong guess burns it. Leaving it alive would turn a single-use credential into an oracle to brute-force a verifier against.
- Every redemption failure returns the same `invalid_grant`; a confidential client presenting no secret is `invalid_client` and never treated as public.
- `PG-15`: `refresh_tokens` had no scope column, so a refresh had nothing to reproduce — it could carry no scope, or re-derive one from the client's registration, which is a different thing. Scope is what the *user* consented to.

**Found**
- **`AuthenticateClient` checked that a secret was presented and never verified it** — a function returning nil for any secret at all. Caught while cleaning up a leftover parameter in its signature; every test then written would have passed, because none of them presented a wrong secret. (`P1-07`)
- gosec flagged the token response for carrying `access_token`, correctly by its own logic. Suppressed with a note saying what makes the suppression true: the struct is written to one place, never logged, audited or stored — and if that changes, the rule was right. (`P1-07`)
- Both coverage floors tripped, on `CredentialsFor` and on the token package. Caught rather than noticed. (`P1-07`)

**Added** — the authorization endpoint ([record](./records/2026-09-09-P1-06-authorize.md), [spec](./specs/P1-06-authorize.md))
- `GET /oauth/authorize`: two-phase parameter validation, PKCE required for every client type, silent SSO from the session cookie, `prompt` handling, and single-use codes in Redis with a 30-second TTL. The first task that connects the previous three — `P1-02`, `P1-05` and `P1-11` were each a package with no caller. (`P1-06`)
- **The ordering of validation is the security property.** `client_id` and `redirect_uri` are settled first, and a failure there renders a page with no redirect at all; everything else is reported by redirecting to the now-validated URI. Reporting a phase-1 error by redirect *is* the open-redirect vulnerability, delivered by the code written to prevent it — so `renderError` and `redirectError` are separate methods rather than one function with a boolean, because the boolean is what gets passed wrongly.
- PKCE for confidential clients too, which `docs/PLAN/05` demands and OAuth 2.1's baseline does not: a client secret protects the token request, not the code in transit.
- `state` is required and echoed, never checked — it is opaque to us, and mismatch is detected by the consumer. Requiring presence is real hardening; claiming to verify it would misattribute the protection.
- Discovery now advertises `authorization_endpoint` and `code_challenge_methods_supported`, because both became true. `token_endpoint` is still absent, which is also true.

**Decided**
- **One deliberate exception to ADR-013.** The generated router binds every parameter before the handler runs, which would reject a missing `state` before `redirect_uri` was validated — the wrong channel — and would silently collapse duplicated parameters, which is the parameter-pollution bypass the handler refuses. The operation is excluded from code generation and registered by hand; it stays in `openapi.yaml`, so it is still documented, still in the public API reference, and still checked by `openapi-shipped-paths.py`. A deviation from the mechanism, not the goal. (`P1-06`)

**Found**
- **A sequential test cannot see a lost race, demonstrated.** `docs/PLAN/04` requires that "two concurrent redemptions of one code yield exactly one success". Replacing the atomic `GETDEL` with `GET`-then-`DEL` makes 32 concurrent racers *all* succeed — while the single-use test stays green. The concurrency test is the only thing standing between that and duplicate code redemption in production. (`P1-06`)
- **The capability audit declared single sign-on shipped, and it was wrong.** `P0-19`'s check mapped each landing-page capability to one roadmap task, so `P1-06` going DONE made it demand the card stop saying "Phase 1" — while a consumer still could not complete a login, having nowhere to exchange a code and no page to log in on. Marking it available would have been the exact false claim the check exists to prevent, produced by the check itself. A capability now lists every task it needs, and the audit reports which are outstanding. (`P1-06`)
- `internal/oauth/client` fell below its coverage floor when `ByClientID` arrived untested. Caught rather than noticed, on the one method that resolves a client before any tenant scope exists. (`P1-06`)

**Added** — session management and the SSO cookie ([record](./records/2026-09-09-P1-11-session-management.md), [spec](./specs/P1-11-session-management.md))
- `internal/session`: the browser session single sign-on runs on. A 256-bit cookie token, a PostgreSQL record, a Redis lookup cache, an hourly sweep, and revocation that takes effect on the next request. Unblocks `P1-06`, `P1-10` and `P1-12`. (`P1-11`)
- The cookie is `__Host-zedauth_session`. The prefix makes the **browser** enforce `Secure`, `Path=/` and the absence of `Domain`, rather than us asserting them — including against a future change of ours. `SameSite=Lax` rather than `Strict` is a requirement, not a compromise: `Strict` withholds the cookie on the top-level navigation silent SSO depends on.
- **Revocation is immediate, and that took work.** A cache in front of an authoritative store normally defers it to a TTL. Commit first then invalidate — the other order lets a concurrent reader repopulate the pre-commit state — and a tombstone plus a Lua-guarded populate closes the read-then-write-back race the ordering still leaves. The TTL remains only as a backstop for a failed delete, with a counter and an alert, because the guarantee is only as good as noticing when it fails.
- **`PG-14`: the session cookie must not carry the row's primary key.** `docs/PLAN/04` describes it doing so, and `docs/PLAN/05` routes `/v1/organizations/{org_id}/users/{user_id}/sessions` — an administrator listing another user's sessions would receive, per row, the exact string that authenticates as that user. `refresh_tokens.session_id` would carry one too, and so would any revocation audit event. Closed by an additive `sessions.token_hash`; the cookie carries a token, the database stores its hash, and `id` becomes a safe identifier.
- Idle timeout and absolute lifetime both apply, shorter wins, both clamped against organization configuration. `last_seen_at` is written at most once a minute — a write per authenticated request would put the database on the silent-SSO hot path.

**Found**
- **Instance scope reads no sessions**, and five failing tests were how that surfaced. `sessions_tenant_isolation` is `org_id = current_org_id()`, so with no tenant set the comparison is NULL and every row is filtered out: instance scope means "no tenant", not "every tenant". That is `P0-08` working correctly, and the fix was not to relax the policy — admitting NULL would open every session to any instance-scoped code path — but to give the bootstrap its own narrow `SECURITY DEFINER` function, on the pattern `P0-12` used for partition maintenance. (`P1-11`)
- **`session_id` was in the logger's redaction list**, correctly, back when the id *was* the cookie. After `PG-14` it is the safe identifier and `token_hash` is the credential, and continuing to redact it made the audit log unable to say *which* session had been revoked — defeating the point of the separation. (`P1-11`)
- **gosec flagged the cookie's `Secure` field, and was right for a better reason than it gave.** It was a `bool` parameter, so gosec could not prove it was set; the real problem is that a parameter is the only way the control could ever be off, and no case needs it — `__Host-` requires `Secure` and browsers treat `localhost` as a secure context. Deleted the parameter rather than suppressing the warning. (`P1-11`)
- The sweep reported "1" however many rows it deleted, because it scanned a single `RETURNING 1`. A maintenance job that cannot count cannot tell you whether it is keeping up — the same blind spot as `BL-01`. (`P1-11`)

**Added** — OIDC client registration and credentials ([record](./records/2026-09-09-P1-05-application-registration.md), [spec](./specs/P1-05-application-registration.md))
- `internal/oauth/client`: client types, grant/type consistency, redirect URI validation and matching, secret generation, verification and rotation with an overlap window, and a store that commits each lifecycle change with its audit event. No HTTP endpoints — `P1-18` exposes it, and the split is what let the rules be tested exhaustively without a router. (`P1-05`)
- **No schema change.** `P0-07` had already written both rotation columns and the CHECK that a public client holds no secret, so rotation was a feature of the data model rather than something bolted on.
- **Redirect matching is one line: compare the strings.** Every rule runs at registration, where a human is present and a rejection can be explained; the matcher does nothing clever, because that is where an attacker is present. Fifteen rejection cases each name the attack they prevent — the trailing slash, the dot segments, the `app.example.com.attacker.net` suffix confusion — and a control asserts the exact registered URI matches, since a matcher that rejects everything would pass a rejection table.
- Registration canonicalises scheme and host and touches nothing else. Path case, percent-encoding and query order are left alone, because normalising them is decoding and decoding is where `%2e%2e%2f` gets in.
- A `spa` asking for `client_credentials` is refused with an error explaining that the grant *is* the client authenticating as itself and a public client has nothing to authenticate with. `IsConfidential` is deliberately not `!IsPublic`: `saml` is neither, and a negation would hand it a secret.
- Redirect URI values are recorded in audit payloads, before and after. An entry saying "redirect_uris changed" cannot answer the question it exists for — if an attacker with admin access widens one, that log is the only place it shows.

**Decided**
- **ADR-016: client secrets are hashed with SHA-256, not Argon2id.** 256 bits from `crypto/rand` puts brute force at roughly 10^52 years behind an infinitely fast hash, so the hash's speed protects nothing the entropy did not. What a slow KDF would add is an amplification vector: secrets are verified on every `client_credentials` request, and at `P1-01`'s measured 90ms and 64 MiB, fifty requests a second is 4.5 cores and 288 MiB — paid by us while an attacker sending wrong secrets pays nothing. The decision is conditional on the secret being generated here, so `Generate` is the sole producer and a test fails if the entropy weakens. (`P1-05`)

**Found**
- **`fmt.Stringer` does not redact under every verb.** The `Secret` type returns `[REDACTED]` from `String()`, and `%d` printed the plaintext anyway: `fmt` consults `String` only for `%v`, `%s`, `%q`, `%x` and `%X`, and falls back to printing struct fields for anything else. Nobody formats a secret with `%d` deliberately — somebody formats a struct that contains one. Fixed with `fmt.Formatter`, which takes precedence for all verbs. Found because the test enumerated verbs rather than checking the one that was obviously handled. (`P1-05`)
- The loopback check was case-sensitive while hostnames are not, so `http://LOCALHOST:5173/cb` was refused as cleartext-on-a-public-host. Caught by a test asserting the canonical form is stable under re-validation. (`P1-05`)
- A nil `[]string` binds as SQL NULL against a `NOT NULL` column, and `database/sql` cannot scan `text[]` back at all. The array columns now travel out through `to_jsonb`, so Postgres does the escaping it already knows how to do instead of this package parsing array literals or taking a second SQL driver for its codec. (`P1-05`)

**Added** — password policy and breached-password rejection ([record](./records/2026-09-09-P1-02-password-policy.md), [spec](./specs/P1-02-password-policy.md))
- `authn.Evaluate`: a pure function over (password, policy), with `min_length` and `require_uppercase` read from `organizations.settings` rather than compiled in — so `P2-14`'s per-organization editor plugs into a mechanism that exists instead of replacing a hard-coded one. An integration test `UPDATE`s a live row and watches enforcement change with no restart. (`P1-02`)
- A breached-password check over a k-anonymity API: five hex characters leave the process and nothing else. The outbound-request test asserts the password, its hash suffix and the full hash are absent from the URL, the headers and the body — and a second test proves that assertion can actually fail, against a synthetic leaky request.
- **An 8-character floor no configuration can cross.** Without one, `"min_length": 1` is a valid policy and the control an administrator was given is the control they can silently remove. Every clamp is reported and logged, because a silent correction leaves the gap between the configured and the enforced policy discoverable only by experiment.
- Length counted in **runes over NFC**, not bytes: twelve characters otherwise means twelve in English and four in Japanese. Normalization touches only the count, never the string that reaches the hasher.
- `users.password_changed_at`, closing **`PG-13`** — `max_age_days` has been in the specified policy since `docs/PLAN/08` with nothing in the schema to evaluate it against. NULL means *not* expired; the alternative turns deploying the migration into a mass lockout.
- Two audit event types, two metrics, and two alert rules (17 total, promtool-validated).

**Decided**
- **ADR-015: the breach check fails open, and says so every time.** Failing closed makes a third party a hard dependency of password changes, and the moment that matters most is the worst one for it — during an incident users are told to rotate passwords, this path spikes, and a rate-limited corpus would block the exact remediation the incident calls for. The risk accepted is bounded and identified per user in the audit log; the risk refused has no ceiling. Fail-open covers service failure only: a definitive match always rejects, and an unparseable response is a failure rather than an answer. (`P1-02`)

**Found**
- **A parser whose success condition was satisfied by a failure.** The corpus check counted response lines, and an HTML error page is one line — so a proxy answering `200` with "Access denied" produced zero matches, one line, and therefore `clean`. The password was admitted with `OutcomeClean` and nothing recorded that no check had happened: an always-open path that ADR-015's own metric would have shown as healthy. Caught by a test written before the parser was finished; it now counts well-formed 35-character hex entries, and a body with none of them has not answered the question. A new shape of the vacuous-check failure this project keeps finding — not a test that did not run, but a check that was wrong about what success means. (`P1-02`)
- `PG-13`, above.

**Added** — discovery document and JWKS endpoint ([record](./records/2026-09-09-P1-04-discovery-jwks.md))
- `GET /.well-known/openid-configuration` and `GET /.well-known/jwks.json`, both declared in the OpenAPI spec and served through the generated strict router rather than registered beside it — so ADR-013's guarantee that served paths equal documented paths covers the two endpoints whose entire purpose is discoverability. (`P1-04`)
- **The document is derived, never written out.** `internal/oidc.Capabilities` is a struct of facts about running code; an endpoint that does not exist leaves its field empty and is absent from the JSON. Advertising `/oauth/token` before `P1-07` builds it is not a discipline anyone has to remember — it is not expressible.
- `Validate()` runs at startup, so a bad issuer is a refusal to boot rather than a document that lies to every client that reads it. It rejects a trailing-slash issuer (clients compare `iss` byte for byte) and refuses `implicit` or `password` in the grant list, which `docs/PLAN/05` rules out permanently.
- `plain` is absent from `code_challenge_methods_supported`, and PKCE is not advertised at all until there is an authorization endpoint to apply it to. Cache lifetimes: an hour for discovery, five minutes for the JWKS — matched to the service's own key-cache TTL so the stale window is bounded by the same number on both sides.
- **Two DoD items are deliberately unticked.** A client library cannot finish configuring without an authorization and a token endpoint, and nothing emits an `iss` claim yet; both become true with `P1-06`/`P1-07`. Ticking them now would be precisely the false claim this task exists to prevent. The verifiable half is tested: a client follows `jwks_uri` out of the document and reaches the current key.
- `AUTH_JWT_SIGNING_KEY_REF` is now **refused** at startup rather than ignored. Since `P1-03`, keys come from the `signing_keys` table; a deployment still setting it holds a false belief about where its key comes from, and that belief surfaces during an incident.

**Fixed**
- **Every endpoint answered 405 to HEAD.** chi matches methods exactly, so a HEAD request reached no route and got the middleware's default headers — which is why `curl -I` reported `no-store` on an endpoint whose GET response had been serving `max-age=300` correctly all along. A tool lied about the service and the service was fine. `HeadAsGet` now routes HEAD to the GET handler, cloning the request first: `net/http` decides whether to suppress the body from the *original* method, so mutating in place produces a HEAD response with a body. (`P1-04`)
- **The public site's API-reference staleness gate passed while the site build was broken by the same change.** `gen-api-docs` writes new operation and tag pages but leaves an existing `sidebar.ts` alone, so the new `Discovery` tag had no sidebar entry and its page could not render — while the gate, which runs that same generator and diffs the result, reported the reference up to date. `api:generate` now cleans before generating. A staleness check that only sees the files its generator chooses to overwrite is not a staleness check. (`P1-04`)
- `Server.Handler()` returned the bare router rather than the handler actually being served, so the first HEAD test passed against a server that was broken. The same shape as every vacuous check collected in these records: it ran, reported success, and covered nothing. (`P1-04`)

**Added** — signing keys, JWKS and rotation ([record](./records/2026-09-09-P1-03-signing-keys.md))
- `internal/signing`: a four-state key lifecycle (`next` → `current` → `previous` → `retired`), signing, verification, JWKS and a bounded cache. No schema change — `P0-07` had already written the table for this, including the partial unique index that makes two simultaneous signing keys unrepresentable. (`P1-03`)
- **The overlap window is the whole design.** A key is published before it signs, because consumers cache JWKS and would otherwise reject a valid token signed with a key they have not fetched. A key keeps verifying after it stops signing, because a token issued a second before a rotation is valid for its full lifetime. Two states would have been simpler and wrong in both directions.
- The `kid` is an RFC 7638 thumbprint rather than a generated value: stable across restarts so consumer caches survive a deploy, and impossible to collide with deliberately.
- Verification pins the algorithm from a fixed server-side list, which defeats `alg:none` and HS256-signed-with-the-RSA-public-key before a key is even looked up. Both tested with properly constructed forgeries.
- `cmd/keyctl` and a rotation runbook. Rotation is an operator command, not a timer — the failure modes want a person watching.

**Learned**
- **Token strings are malleable; token identity is not.** An RSA-2048 signature base64url-encodes with four bits that decode away, so **16 distinct token strings decode to the same signature and all verify**. Not a forgery risk — the signature must still be valid. It is a token *identity* risk: refresh-token reuse detection that hashes the presented string can be defeated by mutating one character, which would silently disable the whole mechanism. `P1-07` and `P3-02` must key on `jti` or the decoded signature. Pinned as a test so it is a constraint rather than a discovery. (`P1-03`)
- **A runbook is a hypothesis until executed.** `P1-03`'s DoD requires running it against staging, and doing so found two things reading could not: there is no Go toolchain on the VM, and `keyctl` recorded a key reference pointing at a path only *it* could see. The service mounts the same directory elsewhere, so the database held a reference that resolved for the tool and not for the service — harmless today, a refusal to start at the next restart after `P1-07`. Fixed by mounting at the service's own path, so the reference is right by construction rather than by remembering.

**Added** — Argon2id password hashing ([record](./records/2026-09-08-P1-01-password-hashing.md), [spec](./specs/P1-01-password-hashing.md))
- `internal/authn`: Argon2id with PHC encoding, so every row records the cost it was hashed at and raising parameters is a deploy rather than a migration. (`P1-01`)
- **Parameters measured, not copied**: 64 MiB / t=3 / p=4, giving 90ms per hash on the staging VM and 63ms on a development laptop. The binding constraint is concurrency rather than latency — memory cost multiplies by simultaneous logins, and the VM runs five other things. On four cores that is roughly 44 logins/second before latency climbs, which is a number `P1-13`'s rate limiting should sit below.
- **Enumeration defence**: the not-found path performs a real Argon2 computation rather than returning early, because response time would otherwise say which addresses have accounts. Measured ratio 0.88; verified by short-circuiting it and watching the test fail at 0.00. A real hash rather than a sleep — a sleep guesses a duration, gets it wrong when parameters change, and does not consume the CPU that makes timings match under load.
- Rehash-on-login, and a hash **stronger** than current is deliberately never flagged — otherwise a deploy that lowers parameters silently weakens every password that logs in afterwards, one user at a time, invisible in any diff.
- No bcrypt. `docs/PLAN/07` names it a fallback "if compatibility is needed"; there is no legacy system, and adding it now means maintaining a path that accepts a weaker algorithm for a migration that may never happen.
- **gosec found a real gap, not a false positive.** `G115` flagged an unbounded `int -> uint32` conversion of salt and key lengths read from a stored hash — and the actual problem was that nothing bounded those lengths at all. Salt is now 8–64 bytes and key 16–64, which closes the overflow concern and an unbounded-allocation path together, with its own test across both boundaries. The first instinct on a lint finding is to silence it; reading it as "what would have to be true for this to be safe?" produced a bound the code was missing.
- 95.9% coverage. **`internal/authn` is the first package `P0-15`'s coverage floors apply to** — they had reported "not built yet" since they were written and activated on their own when the package appeared, which is the behaviour they were designed for, observed rather than assumed.

---

**Operational** — a verified restore ([record](./records/2026-09-08-P0-20-backup-verification.md))
- **A staging backup was restored and verified against the source**: 19 tables, every row count matching, into a throwaway database that was dropped afterwards. `docs/PLAN/15` § Restore Testing — "a backup that's never been tested isn't a backup you can rely on". (`P0-20`)
- Backups are now automated: `zed-auth-backup.timer`, daily at 03:15 UTC, `Persistent=true` so a VM that was off overnight backs up at boot rather than skipping the day. A backup taken by hand is taken until the week somebody is busy.

**Fixed**
- **The backup verification was weaker than its own message.** It reported "all 14 tables restored" while the database had 19 — not missing data, but a hardcoded list of fourteen table names, so the line read like completeness and meant "all fourteen I was told to look for". A table added by a future migration would not have been checked, and the event partitions were not checked at all, in a script whose own comment calls a missing partition the likeliest way to lose the audit log. It now enumerates the source and compares tables and per-table row counts; the hardcoded list survives as a floor so that two empty databases cannot pass trivially. Verified by creating a table after the newest backup and watching the check fail by name. (`P0-20`)

**Decisions the owner needs to make**
- `OQ-11`: does GitHub Actions get a deploy path to the VM? Continuous deployment needs a credential to a machine on a private subnet, held by a system that runs code from pull requests. A trust decision, not a configuration task.
- `OQ-12`: where do backups go? They currently sit on the same disk as the database, which protects against `DROP TABLE` and nothing else.

**Added** — the test harness ([record](./records/2026-09-08-P0-15-test-harness.md))
- `internal/testsupport`: PostgreSQL and Redis started by the tests themselves through testcontainers, the embedded migrations applied, both database roles created. The integration suite now runs on a machine with nothing but Docker — no `make up`, no migrations by hand, no environment variables. (`P0-15`)
- `backend/tests/security/`: the abuse-case tests from `docs/PLAN/11` § Security Testing, kept apart from feature tests because they are a checklist as much as a suite. The package comment carries a coverage map naming the four scenarios covered and the six that cannot be tested until the feature exists — an unwritten test nobody knows is unwritten is worse than a failing one. (`P0-15`)
- A Playwright E2E layer against the console's **production build**, not the dev server. It is the only layer that applies a real stylesheet, which is where the console's dead design tokens would have been caught — every jsdom test passed while `text-body` generated no CSS at all. (`P0-15`)
- `scripts/check-coverage.sh`: floors on `internal/authn`, `internal/authz` and `internal/oidc` rather than a repo-wide average, which is satisfied by testing whatever is easiest — and the easiest code to test is rarely the code where a bug matters. All three are pending; each floor starts applying the moment its package appears. (`P0-15`)
- A test-data factory, and `-shuffle=on` everywhere so an accidental ordering dependency fails rather than lurking as an unreproducible flake.

**Fixed**
- **The integration suite reported success without running.** It resolved a database from an environment variable with a `localhost` fallback and called `t.Skipf` when nothing answered — so a fresh clone or a misconfigured runner skipped every test touching row-level security, the audit log and the schema, and went green. Five skips across three files. That is worse than having no tests: no tests is a known gap, a green suite that skipped them is a false statement everyone acts on. (`P0-15`)
- **The new harness then broke a production guarantee, and a test caught it.** It granted `UPDATE, DELETE ON ALL TABLES` after migrating, re-granting privileges on the `events` partitions that migration 000006 had revoked — so the harness had a weaker privilege model than production and the audit log was no longer append-only inside it. Production sets `ALTER DEFAULT PRIVILEGES` *before* migrating; the harness now does the same. `TestNewPartitionsAreAppendOnly` found it, which it could only do because the skip hiding it was removed in the same change. (`P0-15`)
- `check-coverage.sh` tested for a directory, and `P0-02` had scaffolded empty ones — so it reported a coverage failure for packages containing no code. A floor that fails before the code exists is a floor everyone learns to ignore.

**Learned**
- **The same IPv4/IPv6 bug three times in one day**: Playwright waiting two minutes on a server that started instantly, the console's nginx healthcheck probing a server that was serving perfectly, and a local preview unreachable on one address and fine on the other. `localhost` means different things to the thing binding and the thing connecting, and the symptom never looks like name resolution. Name the address family on both sides.
- **A control test is the cheapest answer to the vacuous pass**, which this project has now hit five times. `TestIsolationTestsAreNotVacuous` asserts the owner sees *both* tenants' rows, because "tenant A saw one user" is only evidence of isolation if the row it did not see was there. Pointing the security suite at the owner DSN makes all four of its assertions fail — proof they measure the property rather than agreeing with themselves.

**Added** — site content and the capability audit ([record](./records/2026-09-08-P0-19-site-content.md))
- `public-site/CLAIMS.md`: every claim on every page, what it maps to, and whether it is shipped, planned-and-labelled, positioning, or a principle. The document `P0-19`'s Definition of Done asks for. (`P0-19`)
- `check-claims.mjs` — every capability on the landing page carries a phase label, and no label contradicts the roadmap board. The second half matters more than it looks: a card labelled "Phase 4" whose task is now DONE is exactly as inaccurate as an unlabelled one, and it is the version nobody notices, because the label is there. (`P0-19`)
- `check-no-internal-leak.mjs` — scans the built pages for **verbatim eight-word phrases** from the three documents `docs/PLAN/20` forbids publishing. Phrases rather than keywords, because a keyword check on a site that legitimately discusses authorization and tokens cries wolf, and this project watched a PEM scanner get flagged for `node_modules` days ago. An eight-word run in both places is a paste, not a coincidence. (`P0-19`)
- Both audits verified by breaking them: a sentence from `docs/SECURITY/02` pasted into `/about`, a private IP on `/contact`, and a capability card stripped of its label. Each caught and located.

**Fixed**
- The landing page had three different labels for its one primary action. `docs/UI-UX/20` § Interaction asks for exactly one primary CTA used consistently, and its landing spec says the closing section restates the primary action rather than introducing a new one. Three reasonable-looking labels is the five-competing-CTAs failure in slower motion. (`P0-19`)
- Added the primary CTA to the navigation, which `docs/UI-UX/20` § Above-the-fold lists alongside the logo and the Docs and About links. (`P0-19`)

**Added** — the public site ([record](./records/2026-09-08-P0-18-public-site-skeleton.md))
- The full route structure from `docs/PLAN/20`: landing, about, contact, docs (quickstart, concepts, guides, console, API reference) and a changelog. 34 pages. `/pricing` and `/security` are deliberately absent — the first because no commercial tier exists, the second because `docs/PLAN/20` places the trust page alongside Phase 5. (`P0-18`)
- **The API reference is generated** from `openapi/openapi.yaml`, the same file that generates the backend's server interface and the console's client — three consumers, one source, none able to disagree. This closes `P0-16`, whose last open step was exactly this. (`P0-18`)
- Docs versioning live from the first commit, with a `1.0` snapshot labelled *placeholder*: it proves the pipeline before there is a release to version. Retrofitting versioning once v1 docs exist means reorganising every file at the moment there is most content to break. (`P0-18`)
- Local search over 123 documents. `docs/UI-UX/20` wants fuzzy matching because "a developer often doesn't know the exact terminology this project uses yet".
- Three scripts turn `docs/PLAN/20`'s separation rules into checks: the nine shared colour values still match the console's, nothing here imports from `console/`, and every token meets AA in both themes. All three erode by convenience rather than by decision, so none is left to memory.
- `deploy/public-site/` and a CI job with its own install and cache — `docs/PLAN/20`: "a docs typo fix shouldn't require a backend deploy pipeline".

**Decided**
- [ADR-014](./DECISIONS.md): one Docusaurus project rather than a marketing SSG plus a separate docs framework. `docs/PLAN/20` implies two; `docs/UI-UX/20` § Cross-Page Requirements requires a shared header and footer so Landing → Docs "never feels like a different product", and two projects make that a duplicated component. The deciding argument was that `docs/PLAN/20` requires docs versioning and the obvious marketing-side alternative has none.

**Fixed**
- **A dark mode that would have shipped unreadable.** Carrying the console's palette to a dark surface measures accent 2.4:1, danger 2.7:1, warning 3.3:1, success 2.8:1 — all below AA — and the border 1.8:1, below the 3:1 for a component boundary. It would have looked deliberate. Each token was re-tuned: same meaning, different value for a different surface. None of it was visible by looking; it came from computing the ratios. (`P0-18`)
- **A soft 404.** The nginx config served the 404 page with a `200` status, telling every crawler that missing URLs exist — on the one surface whose job is discovery. `=404` with `error_page` returns the real status and still renders the styled page. (`P0-18`)
- **A security check that cried wolf.** `scripts/check.sh` reported "a PEM private key block is committed" for three files inside `public-site/node_modules` — gitignored, committed by no definition. It walked the working tree while its message said "committed"; it now scans `git ls-files` like the credential check beside it always did. A check that fires the first time someone installs dependencies is a check that gets commented out.

**Added** — the console shell ([record](./records/2026-09-08-P0-17-console-skeleton.md))
- React 19 + TypeScript on Vite 8 and Tailwind 4: every design token `docs/UI-UX/05` names, routing, the navigation tree from `docs/PLAN/06`, an error boundary, TanStack Query, and the typed API client generated from `openapi/openapi.yaml` — which closes `P0-16` step 3. (`P0-17`)
- Three local ESLint rules make the token discipline a build failure rather than a convention: a raw hex, a Tailwind arbitrary value, or an inline style all fail lint. The first run caught a real bug — `w-[--spacing-nav]` referenced a token that did not exist, so the navigation would have had no width. (`P0-17`)
- `color-danger` is un-overridable structurally: the brandable set is a union of literal token names, backed by a runtime filter because branding arrives as JSON where the type system has ended. A custom accent is contrast-checked against its surface before it is applied, which `docs/UI-UX/13` requires at the moment an org admin sets it. (`P0-17`)
- Accessibility in the shell rather than on a list: landmarks, a skip link whose target is genuinely focusable, 44px targets at compact density, a focus ring using `color-accent`, and a `prefers-reduced-motion` fallback. Verified with real `Tab` presses in a browser, plus an axe pass on the WCAG 2.1 A/AA rule set. (`P0-17`)
- `deploy/console/` — nginx config and compose file for the staging preview at `console.zedth.my.id`, bound to `127.0.0.1:10920` so only `cloudflared` reaches it.
- Console lint, typecheck, tests and generated-client freshness are gates in `scripts/check.sh` and CI. 25 gates became 29.

**Fixed**
- **Every piece of text rendered at the browser default size, and nothing failed.** Tailwind v4 reads font sizes from `--text-*`; `--font-size-*` is not a namespace it knows, so the five type-scale tokens sat in the stylesheet as inert custom properties and generated no CSS. The same for `--line-height-*`, `--easing-*`, and `--duration-*` (not a namespace at all). Lint, typecheck, 72 tests and the build were all green — **because the tests read the source file**, which contained exactly what it should. A test that reads the input to a compiler cannot tell you what the compiler did. `utilities.test.ts` now compiles Tailwind and asserts the classes the components use produce rules; verified by reintroducing the bug, which the new test catches and the old one passes 48/48 through. (`P0-17`)
- Two `<h1>` elements: the narrow-width message overlaid the layout instead of replacing it, so below tablet width a screen-reader user would have walked past "this screen is too narrow" into the application it says is unusable. A visual overlay hides nothing from assistive technology. (`P0-17`)
- Refreshing on `/projects` returned 404 — the history-mode failure, where a static host looks up the route as a file. `deploy/console/nginx.conf` adds the fallback, never caches `index.html` (it is the file that names the current bundle), and sets the console's own security headers. (`P0-17`)
- Those headers then silently vanished: in nginx `add_header` does not accumulate across contexts, so a `location` block with any header of its own discards every server-level one. Found with `curl -I` against the deployed site; nothing in the config looked wrong. (`P0-17`)

**Added** — the API contract ([record](./records/2026-09-08-P0-16-api-contract.md))
- `openapi/openapi.yaml` is the single contract artifact, and it **generates the code rather than describing it** ([ADR-013](./DECISIONS.md)). Handlers implement a generated interface, so a signature that stops matching the contract fails to compile. `docs/PLAN/05` accepts a spec that CI merely validates; that is now the backstop, not the mechanism. (`P0-16`)
- The shared component schemas — error envelope, pagination token, common parameters — are deliberately ahead of the endpoints. They are contract infrastructure, and an error format that changes after twenty endpoints exist is a breaking change to all twenty. (`P0-16`)
- `scripts/openapi-shipped-paths.py`: the spec documents only endpoints that exist. `/docs/api-reference` renders from it, so a documented endpoint is a public claim it exists (`docs/UI-UX/21` governance, `CLAUDE.md`). Adding one means adding it to `SHIPPED` in the same commit. (`P0-16`)
- Three new gates in CI and `scripts/check.sh` — spec validity, generated-code freshness, and the shipped-endpoint rule. 22 gates became 25. Each was verified by deliberately breaking it.
- **ADR-012**, the audit write-semantics decision, written at last. Four code comments and a change record referenced it and it had never been written into `DECISIONS.md`, which `P0-12`'s Definition of Done required. A reference to a decision that does not exist reads as though the reasoning was recorded somewhere.

**Fixed**
- Writing the spec against the running service found that `/healthz` returns `{"status":"ok"}` while `/readyz` returns `{"status":"ready"}`. Recorded as two schemas rather than tidied into one: a consumer already parsing `ready` would break if the server were changed to match a prettier document. A test now pins both values and says what changing them would cost. (`P0-16`)
- `scripts/check.sh` defined a shell function named `head`, which shadowed the `head` command for the whole script. Every `... | head -20` in a pipeline called the function, which ignores stdin and **discards the piped output**. Two failure paths — unit-test failures and `govulncheck` findings — had been throwing their diagnostic detail away since they were written. Invisible until something failed, which is where a silent bug survives longest. Renamed to `section`.

**Added** — metrics endpoint authentication ([record](./records/2026-09-08-P0-11-metrics-endpoint-authentication.md))
- A bearer token on the metrics endpoint, resolved through the same secret indirection as everything else, compared in constant time, and rejecting with a bare `404` rather than a `401` — a `401` with a challenge header confirms to a prober that the endpoint exists and says what it wants. (`P0-11`)
- The service now refuses to boot when the metrics listener binds beyond loopback with no token configured. It caught two misconfigurations within the hour, both of them ours. (`P0-11`)
- `deploy/vm/secrets.sh` — creates and repairs the secrets directory. It exists because `chmod 400` is necessary and not sufficient, and the gap between those two costs a restart loop to find. (`P0-11`)
- The metrics port is **not published to the host**. `metrics.zedth.my.id` was live and token-gated for about an hour; the hostname and the published port are both gone. The endpoint stays reachable inside the compose network, which is where the only scraper that will ever exist here would run. A port published for a scraper that does not exist is a port open for no one. `docker-compose.metrics-port.yml` is the opt-in override, loopback-only, with a header explaining what publishing it means.

**Fixed**
- Secrets are resolved once, immediately after configuration loads, before any pool is opened or goroutine started. Previously a bad secret reference produced `sql: database is closed` on repeat — the deferred pool close racing the already-running audit goroutine — which is a consequence three steps removed from the cause, pointing at the wrong subsystem. Startup failures should be ordered so the first thing to fail is the thing that is wrong. (`P0-11`)
- The secrets directory and its contents now belong to the service's uid (`65532`), not the operator's. The runtime image is distroless `:nonroot`, so a directory owned by the operator at mode `700` cannot be traversed by the service at all and the mode on the file inside is never reached. The signing key had the same wrong ownership and would have failed identically in `P1`. (`P0-11`)
- `scripts/check.sh` supplies a synthetic `AUTH_ADMIN_TOKEN_REF` when validating the tunnel compose, since `${VAR:?}` fails static validation as well as deployment.

**Added** — audit log and toolchain patches ([record](./records/2026-09-08-P0-12-audit-writer.md))
- The audit writer. Events commit inside the transaction of the action that caused them, so a permission change and its record succeed or fail together. Redaction happens in the writer rather than at call sites, because the table is append-only and a credential written there cannot be deleted by anyone. (`P0-12`)
- Partition maintenance at startup and daily, keeping three months of runway. Without it every `INSERT` into `events` — and therefore every security-sensitive action — would have failed at a month boundary, with no deploy to correlate against. This was flagged as a time bomb two records ago. (`P0-12`)
- Partition creation via `SECURITY DEFINER` with a pinned `search_path`, rather than granting the runtime role `CREATE` on the schema. (`P0-12`)
- Instance-level events: `events.org_id` is now nullable, so the cross-tenant database path can be audited as `docs/PLAN/08` Part B requires. (`P0-12`)
- `scripts/check.sh` — 22 gates, the same ones CI runs, before a push rather than after.

**Fixed**
- Six Go standard-library vulnerabilities at 1.26.5, one of them directly relevant: `ReadHeaderTimeout` was not applied during the unencrypted HTTP/2 check, and that timeout exists to bound slow-header attacks. Toolchain pinned to 1.26.6; `golang.org/x/text` upgraded past an infinite-loop bug. (`P0-12`)

**Added** — observability ([record](./records/2026-09-08-P0-11-metrics-and-tracing.md))
- Sixteen Prometheus instruments on a listener separate from the public one, so "not reachable from the public ingress" is a property of the socket rather than an ingress rule someone has to remember. The endpoint is unauthenticated and discloses request rates, error rates and login outcomes, so an all-interfaces bind is refused in production and compose publishes it to loopback. (`P0-11`)
- Histogram buckets sit exactly on `docs/PLAN/12`'s latency targets, so a quantile query can answer "did we meet it" without interpolating across a wide bucket. Tested. (`P0-11`)
- Fifteen alert rules, promtool-validated, each carrying the reason it exists. Rules that must catch "stopped happening" use `absent()` rather than `== 0`, because a counter with no observations produces no time series and a zero comparison never fires when the thing is down. (`P0-11`)
- OpenTelemetry tracing with W3C propagation, off unless an OTLP endpoint is configured. Handler and query spans arrive with the endpoints in Phase 1. (`P0-11`)
- Both `P0-12` follow-ups closed: the unsupervised partition-maintenance goroutine is now visible as a gauge with two alerts, and cross-tenant database access is counted as `docs/PLAN/08` Part B asks.

**Status**
- Phase 0: 21 of 21 tasks done. `P0-20` (staging) is the remaining exit-checklist item, largely satisfied by the VM deployment. `P0-16` is complete — its last open step, the public site's generated API reference, landed with `P0-18` — step 3 (the console's typed client) landed with `P0-17`; step 4, the public site's API reference, waits on `P0-18`.
- Open deviations: DV-01 (single-VM production vs. Multi-AZ), DV-02 (`manager_roles` has no tenant policy until `P2-05` provides a user context).
- `P0-20` is partially done: the restore is verified and automated, and TLS-only staging is live. Continuous deployment (`OQ-11`) and offsite backups (`OQ-12`) are the owner's decisions. Two further DoD items — staging keys distinct from production, and a production promotion gate — are vacuously true because no production environment exists, and are deliberately left unticked so that they are checked when one does.
- `OQ-10` is open: `P0-18`'s Definition of Done asks for Lighthouse scores against a bar `docs/UI-UX/20` never sets. Set the number or drop the item — inventing a threshold to satisfy a checkbox is the same failure as inventing a capability to fill a section.
- New plan gap `PG-12`: `color-border` serves both input borders (WCAG 1.4.11 wants 3:1) and table dividers (which want a hairline). One token cannot do both well.
- The OIDC provider library remains undecided by design: confirming JWKS rotation with overlap and refresh-token reuse detection requires building against it, so it moves to `P1-03`.
- Open questions now number nine; `OQ-09` (audit log retention period and the erasure approach) is new and should be confirmed before `P0-07` writes the partitioning migration.
