# Memory Index

Every change record, newest first. One line each: date, task ID, title, and the hook that tells you whether this is the record you need.

Add a line here as part of writing the record — an unindexed record is a record nobody finds.

---

## Records

| Date | Task | Record | Hook |
|---|---|---|---|
| 2026-12-29 | PF-49 | [Console role gate (BL-15)](./records/2026-12-29-PF-49-BL-15-console-role-gate.md) | roles from the API; project-scoped owners deferred (BL-16) |
| 2026-12-29 | P0-14 | [Staging sync bfcb2b4](./records/2026-12-29-P0-14-staging-sync-bfcb2b4.md) | SAML signing fix deployed; no migration; acceptance 71/71 |
| 2026-12-15 | PF-48, PF-50, PF-52 | [Page tests, browser accessibility, site budget](./records/2026-12-15-PF-48-PF-50-PF-52-tests-and-budgets.md) | No axe violation; Undo and skeleton faults fixed; landing page misses its size target; all WIP |
| 2026-12-15 | P0-13, P4-15, PF-43, PF-49, PF-51 | [CI scan, console flows, visual checks, site layout](./records/2026-12-15-PF-43-PF-49-PF-51-P4-15-P0-13-batch.md) | Seven advisories closed; organization switching fixed; console role gate found inert (BL-15); all cards WIP |
| 2026-12-14 | P4-15, PF-15 | [Delegation races, webhook SSRF, disclosure](./records/2026-12-14-P4-15-PF-15-delegation-ssrf-disclosure.md) | Subset and revocation races tested; IPv6 SSRF gap closed; SAML fuzzed in CI; P4-15 WIP, PF-15 REVIEW |
| 2026-12-08 | P4-12 | [Real-receiver tests and staging script](./records/2026-12-08-P4-12-real-receiver.md) | Signed/redacted delivery and bounded failure tested with Postgres and HTTPS; staging needs the owner's public receiver; WIP |
| 2026-12-04 | P5-17 | [Bootstrap-admin branch record](./records/2026-12-04-P5-17-bootstrap-admin.md) | WIP; PostgreSQL tests and clean Compose flow verified; MFA grace conflicts with guide, ADR-036 open; not merged or deployed |
| 2026-12-04 | PF-54 | [Bilingual public-site branch record](./records/2026-12-04-PF-54-bilingual-public-site.md) | WIP; both locales build, checks passed before screenshots; browser/breakpoint/keyboard review open; not merged or deployed |
| 2026-12-04 | PF-44 | [Revamp review](./records/2026-12-04-PF-44-revamp-review.md) | unshipped webhook claim removed; claim audit extended |
| 2026-12-04 | P0-14 | [Staging sync 4f47124](./records/2026-12-04-P0-14-staging-sync-4f47124.md) | backend and front ends; webhooks disabled, queue empty |
| 2026-12-03 | P1-13 | [Parallel batch](./records/2026-12-03-P1-13-parallel-batch.md) | per-address bounds (ADR-035), webhook worker fix, PF cards still WIP |
| 2026-12-03 | P0-14 | [Staging sync bb9a21b](./records/2026-12-03-P0-14-staging-sync-bb9a21b.md) | /64 grouping verified on staging; no migration |
| 2026-12-03 | P1-13 | [IPv6 counted by /64](./records/2026-12-03-P1-13-ipv6-prefix.md) | BL-10 closed, ADR-034 |
| 2026-12-03 | P0-14 | [Staging sync c28fe74, client address](./records/2026-12-03-P0-14-staging-sync-c28fe74.md) | BL-05 closed; gateway /32 trusted, counters verified separate |
| 2026-12-03 | P1-13 | [Trusted client address](./records/2026-12-03-P1-13-trusted-client-address.md) | BL-05 code and deploy ready, staging not configured; BL-10 to BL-12 opened |
| 2026-12-03 | P0-14 | [Staging sync with `ee54461`](./records/2026-12-03-P0-14-staging-sync-ee54461.md) | BL-06 checked live; acceptance 71/71; a cut-short probe left a fixture, removed |
| 2026-12-03 | P1-15 | [OAuth per-client rate limit](./records/2026-12-03-P1-15-oauth-client-rate-limit.md) | BL-06 closed; ADR-033, public clients not counted; live on staging |
| 2026-12-03 | P0-14 | [Staging sync with `0b96697`](./records/2026-12-03-P0-14-staging-sync-0b96697.md) | Migration 49 applied; acceptance 71/71; account settings URL set; public site held |
| 2026-12-03 | P4-11 / PF-14 | [Linked sign-ins, global search, userinfo contract](./records/2026-12-03-P4-11-PF-14-BL-09.md) | BL-09 and BL-07 closed; E2E link and manual accessibility open |
| 2026-12-02 | P4-12 | [Webhook backend and review corrections](./records/2026-12-02-P4-12-webhooks.md) | API, fan-out and worker; review fixed claiming, deletion, worker death and stale clients; WIP |
| 2026-12-02 | P4-11 | [Account linking backend](./records/2026-12-02-P4-11-account-linking.md) | Link and unlink API with abuse tests; ADR-032; console screen and acceptance open |
| 2026-12-02 | PF-27 | [Organization settings](./records/2026-12-02-PF-27-organization-settings.md) | Name and domain editing; branding and verification blocked on missing API; E2E pending |
| 2026-12-02 | P4-12 | [Endpoint limit and list pagination](./records/2026-12-02-P4-12-endpoint-limit.md) | 20 per organization, race-safe; list paginated; acceptance still open |
| 2026-12-02 | P0-14 | [Staging sync with `e8ce865`](./records/2026-12-02-P0-14-staging-sync-e8ce865.md) | Migration 48 applied; acceptance 71/71; webhooks off; public site held until `P4-12` is accepted |
| 2026-12-02 | P4-12 | [Webhook store and worker slice](./records/2026-12-02-P4-12-webhook-store-and-worker.md) | First delegated store and worker slices |
| 2026-12-02 | P4-12 | [Webhook storage with row-level security](./records/2026-12-02-P4-12-webhook-storage.md) | Migration 48; FK ignored RLS across organizations, closed by a trigger; sender already on `main`, store, API and worker not |
| 2026-12-02 | PF-33 | [User detail Sessions tab](./records/2026-12-02-PF-33-sessions-tab.md) | Worked-example gaps closed; Flow 4 E2E passes; pending-spinner placement is a design question |
| 2026-12-02 | PF-52 | [Console bundle size budget](./records/2026-12-02-PF-52-bundle-budget.md) | Entry and per-route gzip budgets fail CI; an unbudgeted lazy page is a failure too; rest of PF-52 open |
| 2026-12-02 | P0-14 | [Staging sync with main](./records/2026-12-02-P0-14-staging-sync.md) | `00075c1` deployed with backups first; no migration; acceptance 71/71; watchdog healthy; PC collector working |
| 2026-12-08 | PF-39–42, PF-48, PF-12 | [Hosted screens batch](./records/2026-12-08-PF-batch2-hosted-screens.md) | Login, MFA, password and logout screens, component tests, renewal destination; gate passes; acceptance open |
| 2026-12-28 | P4-15 | [Coverage gaps closed](./records/2026-12-28-P4-15-coverage-gaps.md) | 101 of 104 covered; SAML assertions were rejected by standard service providers, fixed |
| 2026-11-30 | PF review | [Existing-backend frontend review and continuation](./records/2026-11-30-PF-review-existing-backend-continuation.md) | Ten bounded worker assignments review prior changes; OIDC redirect editor, current-data dialog guards, MFA/organization recovery and publishable docs; parent acceptance remains open |
| 2026-11-30 | PF checkpoint | [Prior ten-agent frontend/docs checkpoint](./records/2026-11-30-PF-ten-agent-existing-backend.md) | Preserved uncommitted implementation of project deletion, rotation, delegation and public guides; resumed and verified by the review continuation |
| 2026-11-30 | PF-24/25/26 | [Invitation, profile and audit continuation](./records/2026-11-30-PF-24-25-26-console-continuation.md) | Advisory paginated email check, explicit-save user profile editor and exclusive audit date bound; 48 focused tests, lint/TypeScript/build and docs pass; live E2E/manual acceptance open |
| 2026-11-30 | PF-16/17/19 | [Account isolation, Overview recovery and dialog focus](./records/2026-11-30-PF-16-17-19-account-overview-dialog.md) | Subject-scoped profile cache/password drafts, Overview network recovery and stable dialog focus; 710 component tests, build/lint and 14 Chromium checks pass; live/manual acceptance open |
| 2026-11-27 | PF-16/17/19 | [Context, validation and focus recovery](./records/2026-11-27-PF-16-17-19-context-focus-recovery.md) | Applications project-context retry, retained policy rejections and authorization keyboard focus; 699 tests, build/lint and 14 Chromium checks pass; live/manual acceptance open |
| 2026-11-27 | PF-16/17/18 | [Sessions, grant retry and responsive navigation](./records/2026-11-27-PF-16-17-18-parallel-recovery.md) | Network/action recovery, query-local roles retry with retained draft, and skip-link boundary; final single-worker suite 694/694, build/lint/workbench pass; live/manual acceptance open |
| 2026-11-27 | PF-16/17/19 | [Frontend lifecycle continuation](./records/2026-11-27-PF-16-17-19-parallel-lifecycle.md) | Organization-list retry/focus recovery, pending-save reset guard, and URL-backed accessible tabs; 34 focused tests pass, combined validation pending |
| 2026-11-26 | PF-17/19 | [Server rejection retention and search feedback](./records/2026-11-26-PF-17-19-recovery-search.md) | Unchanged blur retains API errors; current search counts and IME-safe navigation; 679 console tests pass, live/manual acceptance pending |
| 2026-11-26 | PF-16/17 | [Search and invitation recovery](./records/2026-11-26-PF-16-17-search-invitation-recovery.md) | Definitive search failures use shared recovery and request-local retry; successful invitations tolerate refresh rejection; parent acceptance remains open |
| 2026-11-26 | PF-17/19 | [Form summary recovery and keyboard tabs](./records/2026-11-26-PF-17-19-form-tabs.md) | Stale validation summaries now track current errors; User Detail tabs support arrows/Home/End; focused regressions and build pass, full/manual acceptance open |
| 2026-11-26 | PF-16/17 | [Delegated-role and MFA forms; policy impact retry](./records/2026-11-26-PF-16-17-delegated-mfa-policy.md) | Three parallel sessions capped at 20 cycles; shared form behavior, memory-only authenticator code, request-local impact retry without accidental policy submit; parent tasks WIP |
| 2026-11-26 | PF-16 | [Account profile and Granted Project panel states](./records/2026-11-26-PF-16-account-grantedpanel.md) | Parallel state adoption and independent denial; 657 tests pass with one worker after initial failures, build and 14 Chromium checks pass; parent WIP |
| 2026-11-26 | PF-16/17 | [Overview states and Account password form](./records/2026-11-26-PF-16-17-overview-account.md) | Parallel shared-state/form adoption; isolated dashboard retries, denied-cache suppression and memory-only password recovery; 643 console tests, build and 14 Chromium checks pass; parent tasks WIP |
| 2026-11-26 | P0-20 | [Secrets backup and watchdog](./records/2026-11-26-P0-20-secrets-backup-watchdog.md) | Verified local and encrypted off-host secrets copies and an hourly watchdog on staging; 56 tests, 7 mutants caught; Telegram delivery pending |
| 2026-11-26 | P0-14 | [Staging state recovery](./records/2026-11-26-P0-14-staging-state-recovery.md) | `auth-state` emptied again on 11-16; rebuilt with new keys, `main` deployed, acceptance 71/71, old keys retired; secrets not yet backed up |
| 2026-11-26 | P0-13 | [CI repair](./records/2026-11-26-P0-13-ci-repair.md) | Browser jobs pinned to Ubuntu 24.04, API reference regenerated, delegation marked shipped on the landing page; remaining docs copy belongs to P4-14 |
| 2026-11-26 | PF-14/16/17 | [Review of the parallel console work](./records/2026-11-26-PF-review-fixes.md) | Unconfirmed Project Grant creation, unparsable CI workflow and stale full-replacement editors fixed; 34/34 end-to-end pass; roles directory-denial scope and PF-13–15 bookkeeping open |
| 2026-11-26 | PF-17 | [SAML and policy forms](./records/2026-11-26-PF-17-saml-policy-forms.md) | Nested SAML errors, reviewed policy snapshot and scoped drafts; 631 console tests and 14 Chromium checks pass; live/manual acceptance pending |
| 2026-11-26 | PF-19 | [Checkbox and radio target sizes](./records/2026-11-26-PF-19-target-sizes.md) | Shared choice fields keep a 24px target with component and compiled-style regressions; PF-19 remains WIP pending manual and assistive-technology acceptance |
| 2026-11-26 | PF-17 | [Application and Project Grant forms](./records/2026-11-26-PF-17-application-grant-forms.md) | Parallel shared-form adoption over existing APIs; follow-up integration passes 631 console tests and 14 Chromium checks |
| 2026-11-26 | PF-16/17 | [Policy, user detail, and invitation continuation](./records/2026-11-26-PF-16-17-policy-detail-invite.md) | Parallel adoption: policy/user-detail denial and stale refresh handling plus shared invite form; 584 console tests and 13 Chromium checks pass; acceptance remains open |
| 2026-11-26 | PF-16 | [Applications, Authorizations and user security states](./records/2026-11-26-PF-16-detail-collections.md) | 29 regressions, 572 console tests and 13 browser checks pass; remaining screens and live/manual acceptance pending |
| 2026-11-26 | PF-16 | [Users, Roles and Project Grants states](./records/2026-11-26-PF-16-collection-adoption.md) | Parallel adoption, retained stale rows/drafts, request-local retry and HTTP 403 cache/dialog suppression; acceptance pending |
| 2026-11-26 | PF-16/17 | [Parallel screen adoption](./records/2026-11-26-PF-16-17-screen-adoption.md) | Projects/Audit collection states, role create/edit validation and draft isolation, closed-panel fetch and responsive fixture integration; parent tasks remain WIP |
| 2026-11-25 | PF-16/17 | [Cross-cutting console state and forms](./records/2026-11-25-PF-16-17-cross-cutting.md) | Central state priority, empty/permission/error recovery, form validation, API field mapping, focus and draft-preserving review; adoption and acceptance pending |
| 2026-11-25 | PF-08/10/11 | [Confirmation, search and supporting catalog](./records/2026-11-25-PF-08-10-11-catalog.md) | Exact confirmation, current async consequences, URL search, tabs/steps, feedback and cursor pagination; acceptance pending |
| 2026-11-25 | PF-06/07/09 | [Parallel component catalog](./records/2026-11-25-PF-06-07-09-catalog.md) | Dialog focus/scroll, tablet geometry, status contrast and route breadcrumbs; 405 console tests and five Chromium checks pass |
| 2026-11-25 | BL-11 | [Dependency remediation](./records/2026-11-25-BL-11-dependency-remediation.md) | OTel/compress/x-net updated to scanner-named fixed versions; full backend and vulnerability validation tracked in the record |
| 2026-11-25 | P4-10 | [VM provider configuration](./records/2026-11-25-P4-10-vm-social-config.md) | Both VM manifests now forward optional social settings; four Compose renders verify configuration and owner credential isolation; recovery runbook keeps live acceptance explicit |
| 2026-11-25 | PF-03–05 | [Console primitives](./records/2026-11-25-PF-03-05-primitives.md) | Button diagnostics, Table behaviors and accessible form inputs; browser acceptance pending |
| 2026-11-25 | PF-02 | [Initial component workbench](./records/2026-11-25-PF-02-workbench-scaffolding.md) | Development-only Button/Badge/Table examples, branded preview and primitive lint guard; full catalog remains WIP |
| 2026-11-25 | P4-10.3 | [Hosted social login](./records/2026-11-25-P4-10.3-hosted-social-login.md) | Browser-bound hosted callbacks resolve existing linked subjects; policy, account status and local MFA gate sessions; provider authentication methods survive challenge/enrollment; parent remains WIP pending release acceptance |
| 2026-11-25 | P4-10.2 | [Social provider and state foundation](./records/2026-11-25-P4-10.2-social-provider-foundation.md) | Redis single-use state binds browser/tenant/provider/intent; pinned OIDC discovery and JWKS plus GitHub OAuth pass mock TLS flows; no hosted callback yet; baseline BL-11 remains open |
| 2026-11-25 | P4-10.1 | [Social identity storage](./records/2026-11-25-P4-10.1-social-identity-storage.md) | Exact provider-subject lookup inherits tenant ownership from users; RLS, immutable runtime bindings, and database uniqueness protect existing-account links; parent federation task remains WIP |
| 2026-11-25 | PF-01 | [Motion tokens and reduced-motion contract](./records/2026-11-25-PF-01-motion-tokens.md) | Named motion primitives compile from shared duration/easing tokens; reduced motion removes animation and transition, while confirmations and table sort stay instant |
| 2026-09-08 | P0-11 | [Metrics, tracing, and alerting](./records/2026-09-08-P0-11-metrics-and-tracing.md) | 16 instruments on a separate internal listener, 15 promtool-validated alerts. Closes both P0-12 follow-ups. The principle worth keeping: absence is not health |
| 2026-09-08 | P0-11 | [Metrics endpoint authentication](./records/2026-09-08-P0-11-metrics-endpoint-authentication.md) | A bearer token in front of the metrics endpoint, and three deployment failures: a guard catching its own compose file, `chmod 400` on a directory the service cannot traverse, and a startup ordering that reported a closed database instead of an unreadable secret |
| 2026-09-08 | P0-16 | [The API contract becomes executable](./records/2026-09-08-P0-16-api-contract.md) | Spec-first, generating Go server interfaces so a contract mismatch is a compile error rather than a CI message. Found a probe vocabulary inconsistency by writing the spec against the running code, and a shell function shadowing `head` that had been discarding two failure paths' diagnostic output |
| 2026-09-08 | P0-17 | [The console shell](./records/2026-09-08-P0-17-console-skeleton.md) | Tokens, routing, navigation and accessibility, with the token discipline enforced by lint. Every type token was defined, named correctly, and generated no CSS at all — the tests passed because they read the source file rather than the compiler's output |
| 2026-09-08 | P0-18 | [The public site](./records/2026-09-08-P0-18-public-site-skeleton.md) | Docs versioning, local search, and an API reference generated from the same spec the backend and console are generated from. `docs/PLAN/20` and `docs/UI-UX/20` wanted different things; ADR-014 records which won. A dark mode that would have shipped unreadable, caught by computing contrast rather than looking |
| 2026-09-08 | P0-19 | [Site content and the capability audit](./records/2026-09-08-P0-19-site-content.md) | The DoD asked for an audit confirming no page claims an unshipped capability. A read confirms it today; the rule has to hold in six months — so it is a document plus two checks, one of which scans for verbatim phrases from the documents that must never be published |
| 2026-09-08 | P0-15 | [The test harness](./records/2026-09-08-P0-15-test-harness.md) | The integration suite reported success without running — it skipped every database test when none was reachable. Containers started by the tests themselves, all four pyramid layers with real tests, and a harness bug that broke the audit log's append-only guarantee, caught by a test the skip had been hiding |
| 2026-09-08 | P1-01 | [Argon2id password hashing](./records/2026-09-08-P1-01-password-hashing.md) | Parameters measured on the VM rather than copied — 90ms/hash, bounded by concurrency rather than latency. The not-found path does real work so response time cannot say which addresses have accounts, verified by short-circuiting it. First package the coverage floors applied to |
| 2026-09-09 | P1-03 | [Signing keys, JWKS and rotation](./records/2026-09-09-P1-03-signing-keys.md) | A four-state key lifecycle whose overlap window is the whole design. Found that 16 distinct token strings decode to the same signature — a trap set for P1-07's reuse detection — and that a runbook is a hypothesis until it is executed |
| 2026-09-10 | P1-23, P1-24 | [Users and audit log](./records/2026-09-10-P1-23-P1-24-console-users-audit.md) | Flow 1 keeps step 2 and gates it behind an explicit "no access yet" checkbox, because dropping the step would remove the moment where access is considered at all. Unavailable is not empty. The API client captured `fetch` at module load, which is a production bug as well as a test one — and the harness I wrote to catch it answered every call with the success body, including the POST whose failure the test existed to check |
| 2026-09-10 | P1-22 | [Console screens](./records/2026-09-10-P1-22-console-screens.md) | The components were the larger half, which is the shared-table rule paying immediately. The four states live in one file because they are a set, and both distinctions — filtered vs genuinely empty, retryable vs refused — are enforced by the types. The client secret dialog resists Escape and gates Done behind an acknowledgement, because the service genuinely cannot show it again. `color-danger` was tempting in two places that are not destructive |
| 2026-09-10 | P1-21 | [Console login](./records/2026-09-10-P1-21-console-login.md) | The measure of success is that it changed no backend code — the dogfooding constraint fails quietly, as one endpoint only the console calls. ADR-019 keeps the token in memory and recovers it with prompt=none; the claim is stated precisely rather than oversold, because in-memory is not immune to XSS, it removes persistence. The route guard says three times that it is not a control. A test hook nearly went into the one file that decides where authorization codes are sent |
| 2026-09-10 | P1-20 | [Audit log read](./records/2026-09-10-P1-20-audit-log-read.md) | One operation, asserted against what the ROUTER registers rather than what the package implements, and backed by the application role being unable to UPDATE or DELETE the table at all. Newest first, alone in this API, with the id in the cursor because events is partitioned and its key is the pair. Eleven filter combinations run against a neighbour seeded with the same type, actor and instant |
| 2026-09-10 | P1-19 | [Users](./records/2026-09-10-P1-19-users.md) | No password crosses this API in either direction, and the reset link is not in the response to the administrator who triggered it. The forgot endpoint's two answers are compared on BYTES, with a control proving one message was actually sent. Deactivation is three revocations plus a cache tombstone, tested through a real session and a real refresh token. Single use is one conditional UPDATE, raced by sixteen goroutines. ADR-018 closes OQ-04; PG-18 closes narrowly — an invitation verifies the address, a reset does not |
| 2026-09-10 | P1-18 | [Applications](./records/2026-09-10-P1-18-applications.md) | The secret leaves the process exactly twice, and the test asserts its characters appear in no other body rather than that a field is absent. Two boundaries the store could not know about: the project, which RLS cannot hold because `project_id` is not a tenant column, and P1-15's audit guard, which the store bypassed — a false alarm on every normal request is worse than a missing one. A caller's typo was a 500 because validation errors were told apart by matching on text |
| 2026-09-10 | P1-17 | [Projects](./records/2026-09-10-P1-17-projects.md) | No migration and no new control — the API in front of a table `P0-07` already got right. The tenant is enforced by shape rather than by check: `store.go` has no `org_id` parameter anywhere, which is also what makes the RLS test honest, since a predicate would make it pass whether or not the policy existed. Deletion refuses with the counts of what blocks it rather than with a foreign key's error message |
| 2026-09-10 | P1-16 | [Organizations](./records/2026-09-10-P1-16-organizations.md) | The first real `/v1` surface, and the endpoint that found `P1-15`'s cross-tenant reads returning an empty result rather than a refusal. `organizations` is the one table whose RLS is keyed on `id`, so listing and creating need SECURITY DEFINER functions that take no organization id. Three contract gaps made visible rather than quiet: prefixed ids versus uuids, a self-contradicting `Forbidden` description, and `additionalProperties: false` being documentation |
| 2026-09-10 | P1-15 | [Management API foundation](./records/2026-09-10-P1-15-management-api-foundation.md) | Every default is a refusal: `Requirement`'s zero value is unsatisfiable, so an unannotated route is unreachable rather than open. Roles are read from the database on every request, never from the token. Found a `404`-not-`403` control that existed only as a comment, a sweep that deleted nothing under RLS and reported success, and two bugs in the verification tooling that were making checks pass for no reason |
| 2026-09-10 | P1-14 | [Authentication audit events](./records/2026-09-10-P1-14-authentication-audit.md) | Mostly verification, and it found that `P1-13`'s lockout event was never written: `WithTenant("")` returns an error and the error was discarded. The DoD item had been ticked on a fake auditor - a check at the wrong layer for the claim it was supporting |
| 2026-09-10 | P1-13 | [Login rate limiting](./records/2026-09-10-P1-13-rate-limiting.md) | Counters keyed on the SUBMITTED ADDRESS rather than a resolved user, which is what lets the refusal say something true without confirming an account exists. A mutation found dead code in `Evaluate` that read like the allowance check and decided nothing. ADR-017: fail open, loudly |
| 2026-09-10 | P1-10 | [RP-initiated logout](./records/2026-09-10-P1-10-logout.md) | A GET logs somebody out only when the request proves it came from a party holding a token for THAT session; everything else is a confirmation click. Clearing the cookie is done as well as revoking the row, never instead — and the test asserts the consequence at /oauth/authorize rather than a revoked_at column |
| 2026-09-10 | P1-09 | [Token introspection and revocation](./records/2026-09-10-P1-09-introspect-revoke.md) | A client may only see or destroy its own tokens, and another client's is answered as unknown rather than forbidden. Two mutations were my own mistakes and both taught something: one substitute was not a weakening, and the other found that audit redaction matches key NAMES, so a leak under a novel key sails through |
| 2026-09-10 | P1-08 | [The userinfo endpoint](./records/2026-09-10-P1-08-userinfo.md) | The scope mapping is tested for ABSENCE with an exact key set — a handler returning every claim regardless of scope passes any presence test. Session liveness is checked because it rides free in the user read. A mutation showed the end-to-end id_token test was passing for the audience reason, not the typ reason; the fix was to correct the claim, not weaken the design |
| 2026-09-10 | — | [Reference documentation moved under `docs/`](./records/2026-09-10-reference-docs-under-docs.md) | The AI-execution structure from `wedding-saas`. The three doc folders turned out to be self-contained — 44 links, every one a sibling — so moving them together needed zero edits inside them. `go vet ./...` does not compile build-tagged files, so it passed while the integration build did not |
| 2026-09-09 | P1-12 | [The hosted login page](./records/2026-09-09-P1-12-login-page.md) | The last piece before a human can log in. The uniform-answer requirement is tested by submitting the SAME address twice with the account deleted in between — comparing two different addresses would have forced the assertion to be loosened until it tested nothing. Consuming the pending request on every submission would have given every account exactly one attempt at its password |
| 2026-09-09 | P1-07 | [The token endpoint](./records/2026-09-09-P1-07-token.md) | The flow closes: a consumer can complete a login, and `P1-04`'s deferred DoD items become true. The refresh token is opaque rather than a JWT partly because `P1-03`'s malleability finding would undermine `P3-06`'s reuse detection. Found a client authenticator that checked a secret was present and never checked it |
| 2026-09-09 | P1-06 | [The authorization endpoint](./records/2026-09-09-P1-06-authorize.md) | Two-phase validation, because an error reported before `redirect_uri` is validated is an open redirect delivered by the code meant to prevent one. Atomic code redemption proven with 32 racers — `GET`-then-`DEL` lets all of them succeed while the sequential test stays green. One documented exception to ADR-013 |
| 2026-09-09 | P1-11 | [Session management and the SSO cookie](./records/2026-09-09-P1-11-session-management.md) | `PG-14`: the cookie was specified to carry the primary key, which would have made the sessions API a credential-disclosure endpoint. Revocation is immediate because the cache is invalidated after the commit and a tombstone closes the repopulate race. Instance scope turns out to read no sessions at all, which is RLS working correctly |
| 2026-09-09 | P1-05 | [OIDC client registration and credentials](./records/2026-09-09-P1-05-application-registration.md) | Redirect matching is exact and every rule lives at registration, because validation belongs where a human is and matching belongs where an attacker is. ADR-016 chooses SHA-256 over Argon2id for client secrets and says what the choice depends on. Found that `fmt.Stringer` does not redact under `%d` |
| 2026-09-09 | P1-02 | [Password policy and breached-password rejection](./records/2026-09-09-P1-02-password-policy.md) | Policy values read from the database from day one, with a floor no administrator can configure below. ADR-015 decides fail-open and pays for it with an audit event, a metric and an alert. Found a parser whose success condition was satisfied by a failure — an error page read as a clean answer |
| 2026-09-09 | P1-04 | [Discovery document and JWKS endpoint](./records/2026-09-09-P1-04-discovery-jwks.md) | The document is derived from what the router actually serves, so advertising an unbuilt endpoint is not expressible rather than merely discouraged. Two DoD items left deliberately unticked because P1-06/P1-07 are what make them true. `curl -I` reported a caching bug that did not exist — chi answers 405 to HEAD, so the tool was reading a 405's headers |
| 2026-09-08 | P0-12 | [Audit event writer](./records/2026-09-08-P0-12-audit-writer.md) | Events commit with the action that caused them. Kills the partition time bomb flagged two records ago. Six stdlib vulnerabilities found and fixed. A check script that was silently discarding uncommitted work |
| 2026-09-08 | P0-08 | [Row-level security](./records/2026-09-08-P0-08-row-level-security.md) | Cross-tenant isolation becomes a database guarantee: 11 policies, a storage API with no unscoped query path, a startup assertion refusing an RLS-bypassing role, and a CI gate. Opens DV-02 |
| 2026-09-08 | P0-14, P0-20 | [Secrets conventions and VM deployment](./records/2026-09-08-P0-14-P0-20-secrets-and-vm-deployment.md) | OQ-03 answered (self-managed VM). Secret-reference abstraction, rotation runbooks, full VM deploy. Found and fixed an env_file bug handing the service RLS-bypassing owner credentials. Opens DV-01: single VM misses docs/PLAN/14's Multi-AZ requirement |
| 2026-09-08 | P0-01…P0-13 | [Phase 0 foundation, first eleven tasks](./records/2026-09-08-P0-phase-0-foundation-first-eleven.md) | Repo goes from docs-only to a running, tested service: Go skeleton, local stack, full 14-table schema, CI. 11/21 of Phase 0 done |
| 2026-09-08 | — | [Phase F frontend track added](./records/2026-09-08-phase-f-frontend-track.md) | 53 frontend tasks; resolves the tension with docs/PLAN/16's lockstep rule by gating each page on its backend task; found a 4-screen omission in docs/UI-UX/08 |
| 2026-09-08 | — | [Plan gap remediation](./records/2026-09-08-plan-gap-remediation.md) | All 11 gaps and both contradictions closed by amending the plan; docs/PLAN/04 grew 158 → 295 lines; 2 further gaps found while fixing them |
| 2026-09-08 | P0-21 | [TASKS and MEMORY scaffolding](./records/2026-09-08-P0-21-tasks-and-memory-scaffolding.md) | Execution layer established; 124 tasks across 7 phases; 2 plan contradictions and 11 plan gaps found while writing it |

---

## By Phase

### Pre-Phase-0 — Planning and plan amendments
- [Plan gap remediation](./records/2026-09-08-plan-gap-remediation.md) — closes PG-01…PG-11 plus two found during the work
- [Phase F frontend track added](./records/2026-09-08-phase-f-frontend-track.md) — 53 tasks covering every component and page

### Phase 0 — Foundation
- `P0-01`…`P0-13` — [Foundation, first eleven tasks](./records/2026-09-08-P0-phase-0-foundation-first-eleven.md) — service skeleton, local stack, schema, CI
- `P0-11` — [Metrics, tracing, and alerting](./records/2026-09-08-P0-11-metrics-and-tracing.md) — measurement before the thing measured
- `P0-11` — [Metrics endpoint authentication](./records/2026-09-08-P0-11-metrics-endpoint-authentication.md) — the endpoint authenticates on its own behalf, not only by where it is bound
- `P0-16` — [The API contract becomes executable](./records/2026-09-08-P0-16-api-contract.md) — the spec generates the code, so drift is impossible rather than merely detectable
- `P0-17` — [The console shell](./records/2026-09-08-P0-17-console-skeleton.md) — a test that reads the input to a compiler cannot tell you what the compiler did
- `P0-18` — [The public site](./records/2026-09-08-P0-18-public-site-skeleton.md) — when two plan documents disagree, the deviation is a decision, not a silence
- `P0-19` — [Site content and the capability audit](./records/2026-09-08-P0-19-site-content.md) — a governance rule that is only ever read is a rule that erodes
- `P0-15` — [The test harness](./records/2026-09-08-P0-15-test-harness.md) — a green suite that skipped its tests is a false statement everyone acts on
- `P0-12` — [Audit event writer](./records/2026-09-08-P0-12-audit-writer.md) — append-only log, partition maintenance
- `P0-08` — [Row-level security](./records/2026-09-08-P0-08-row-level-security.md) — isolation enforced by the database
- `P0-14`, `P0-20` — [Secrets conventions and VM deployment](./records/2026-09-08-P0-14-P0-20-secrets-and-vm-deployment.md)
- `P0-21` — [TASKS and MEMORY scaffolding](./records/2026-09-08-P0-21-tasks-and-memory-scaffolding.md)

### Phase 1 — MVP: Core Auth + SSO
- `P1-01` — [Argon2id password hashing](./records/2026-09-08-P1-01-password-hashing.md) — a defence you have not tried to break is a defence you are guessing about
- `P1-03` — [Signing keys, JWKS and rotation](./records/2026-09-09-P1-03-signing-keys.md) — the overlap window is the design; a runbook is a hypothesis until executed
- `P1-07` — [The token endpoint](./records/2026-09-09-P1-07-token.md) — consume the single-use credential before checking anything else
- `P1-06` — [The authorization endpoint](./records/2026-09-09-P1-06-authorize.md) — assert the absence of the header, not the presence of the status
- `P1-11` — [Session management and the SSO cookie](./records/2026-09-09-P1-11-session-management.md) — a cache defers revocation unless you deliberately make it not
- `P1-05` — [OIDC client registration and credentials](./records/2026-09-09-P1-05-application-registration.md) — put the cleverness at registration, where a rejection can be explained
- `P1-02` — [Password policy and breached-password rejection](./records/2026-09-09-P1-02-password-policy.md) — a check can be wrong about what success means, not only about whether it ran
- `P1-04` — [Discovery document and JWKS endpoint](./records/2026-09-09-P1-04-discovery-jwks.md) — a machine-readable document that claims an unshipped capability fails in someone else's logs

### Phase 2 — RBAC & Multi-Tenancy
_No records yet._

### Phase 3 — Advanced Security
_No records yet._

### Phase 4 — Enterprise Interoperability

**This section is stale** — `MEMORY/records/` holds records for `P4-01` through `P4-09`
that were never indexed here, and the Phase 2 and Phase 3 sections above are stale in the
same way. Recorded as `AU-19` in `TASKS/AUDIT-2026-09-30.md` rather than backfilled in a
commit about something else.

- `BL-08` — [The tables whose cleanup nothing could reach](./records/2026-09-30-BL-08-janitor.md) — looking for cleanup code with no caller finds less than looking for every column named `expires_at`

### Phase 4b — ABAC
_Conditional phase; not started._

### Phase 5 — Hardening
_No records yet._

---

## Phase Summaries

Written at each phase completion from `templates/PHASE-SUMMARY-TEMPLATE.md`.

| Phase | Summary | Completed |
|---|---|---|
| Phase 0 | — | — |
| Phase 1 | — | — |
| Phase 2 | — | — |
| Phase 3 | — | — |
| Phase 4 | — | — |
| Phase 4b | — | — |
| Phase 5 | — | — |
| Phase F (track) | — | — |

---

## Operational Events

Key rotations, DR drills, pentests, load tests, and production incidents — anything with lasting consequence that is not a code change.

| Date | Event | Record |
|---|---|---|
| 2026-09-08 | **Re-clone destroyed the signing key, the metrics token and every backup** — runtime state lived inside the code directory. Recovered; state moved out, so `git pull` is now safe | [record](./records/2026-09-08-clone-based-deploy-and-state-separation.md) |
| 2026-09-09 | **The nightly backup had been failing silently since 2026-09-08** — `P0-14` moved runtime state out of the checkout and the systemd unit's `ReadWritePaths` did not follow, so systemd refused to start the service before `backup.sh` ran a line. `systemctl list-timers` reported the timer healthy throughout, because the timer was. Paths fixed, a verified backup taken; `BL-01` opened for the freshness alert that would have caught it | [P1-02](./records/2026-09-09-P1-02-password-policy.md) |
| 2026-09-08 | **Backup restore verified** — staging dump restored into a throwaway database, 19 tables and every row count matching the source. Backups now run daily by timer | [P0-20](./records/2026-09-08-P0-20-backup-verification.md) |
