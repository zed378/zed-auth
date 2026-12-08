# P5-17 — Bootstrap-admin branch record

| | |
|---|---|
| **Date** | 2026-12-04 |
| **Task** | [P5-17](../../TASKS/PHASE-5-HARDENING.md#p5-17--bootstrap-the-first-administrator) |
| **Phase** | Phase 5 record; bootstrap prerequisite, not phase-entry approval |
| **Surface** | backend, infra, docs |
| **Author** | Records maintenance; verification supplied by task handoff |
| **Commits / PR** | `git log main..HEAD`: `a532881` specification, `e940e0f` command, `9c7a020` integration/abuse tests, `b706517` branch merge, `3c9c8d9` first-sign-in MFA enforcement and A12 integration test, `20b580a` tenant-scoped queries and instance-scope exception reasons, `e7cb535` self-host guide MFA timing, `bf324f7` and `2449a5f` merges into `feat/PF-54-records`; no merge to main or deployment |
| **Status** | Partially completed — **WIP**, not DONE |

## What Changed

The branch adds the supported `bootstrap-admin` operator path for a new deployment's first owner and console registration. This resolves PG-26's missing procedure on the branch; it does not provide PG-31's manager-role management API.

## Why

The quickstart otherwise requires pre-existing administrative data. The [feature specification](../../docs/superpowers/specs/2026-12-04-bootstrap-admin-design.md) defines the operator path against the authorization and security requirements in `docs/PLAN/08-AUTHORIZATION.md` and `docs/PLAN/09-SECURITY.md`.

## How

The specification separates an owner-credential command from the HTTP service, creating the initial owner and console registration atomically and issuing a set-password link. It specifies refusal on an in-use database and restricted link reissue; this record does not substitute specification requirements for verified outcomes.

## Files and Components Touched

| Path | Change |
|---|---|
| `backend/internal/bootstrap`, `backend/cmd/bootstrap-admin`, `backend/Dockerfile` | Bootstrap package, command and image integration described by the feature specification |
| `docs/superpowers/specs/2026-12-04-bootstrap-admin-design.md` | Feature specification |
| Self-host guide, English and Indonesian | Bootstrap instructions; MFA timing now agrees with the code (`e7cb535`, `3c9c8d9`) |
| `TASKS/`, `MEMORY/`, `scripts/hooks/commit-msg` | This records task: cards, board, PG-26, index, changelog, accepted decision and documented ID range only |

## Decisions Made

No new behavior decision is made. [ADR-036](../DECISIONS.md#adr-036--first-administrator-mfa-enrolment-timing) was **accepted on 2026-12-04**: the bootstrap owner enrols MFA at first sign-in, implemented by `3c9c8d9`. PG-31 remains open.

## Deviations from the Plan

The original finding was that the first administrator could sign in during the organization mandate's 14-day grace period (`authn.MFAGracePeriod`); enrolment after the grace period was verified by backdating. **Corrected by `3c9c8d9`: with the default MFA mandate, the bootstrap owner must enrol MFA at first sign-in; the organization grace period does not apply to that account.** The commit backdates the bootstrap mandate and adds `TestBootstrapA12MFARequiredAtFirstSignIn`, which checks the runtime login policy, the deadline boundary and opt-out. Both self-host guides (`e7cb535`) and the code now agree; clean Compose acceptance remains outstanding.

## Tests Added

The branch contains unit, integration and abuse tests. **Supplied verification, not rerun by this records task:** P5-17 unit, integration and abuse tests pass against real PostgreSQL; a clean Compose run created the owner, reissue invalidated the old link, a second bootstrap was refused, the console signed in and `POST /v1/organizations` returned 201.

## Abuse Cases Covered

Supplied outcomes demonstrate refusal of a second bootstrap and invalidation of the old link after reissue. The specification lists A1–A12 against `docs/SECURITY/02-ATTACK-SURFACE-AND-SCENARIOS.md` and `docs/PLAN/10-THREAT-MODEL.md`; the supplied passing abuse-test result is not an independent per-case audit by this records task.

## Verification

Re-run on `feat/PF-54-records` after merging both branches (2026-12-08): `go vet ./...` and `go build ./...` are clean. Unit tests pass, and the `integration`-tagged tests pass against real Postgres and Redis for `internal/bootstrap`, `internal/user`, `internal/storage/postgres`, `tests/security` and `cmd/bootstrap-admin`. The public site builds both locales (`en`, `id`) after `npm ci`; the build warns about Indonesian plural forms. Not verified: a clean Compose run of first-sign-in MFA enrolment.

## Definition of Done Verification

- [x] Supplied real-PostgreSQL unit, integration and abuse test result recorded.
- [x] Supplied clean Compose owner/reissue/refusal/console/201 result recorded.
- [x] MFA timing decision accepted on 2026-12-04 (ADR-036), implemented by `3c9c8d9`; both self-host guides agree (`e7cb535`).
- [ ] `make` targets exercised — not installed, not exercised.
- [ ] Remaining global and task-specific DoD established, including complete abuse-case mapping, audit/redaction checks and CI gates; no new claims are made here.
- [ ] Merge to main and deployment — neither has happened; not inferred from merges within the branch.

The specification adds no HTTP API contract; no generated-client verification is claimed. Record maintenance is not a waiver of any global DoD item.

## What Did Not Work

Before `3c9c8d9`, the expected first-sign-in MFA enforcement did not occur during the grace period. `make` targets could not be exercised because `make` is not installed.

## Follow-Ups and Open Questions

Re-run verification on the merged branch, complete clean Compose acceptance of first-sign-in MFA enrolment and finish P5-17's unchecked DoD items. [PG-26](../../TASKS/BACKLOG.md) records the implementation and acceptance limits; PG-31 stays open. Nothing is merged to main or deployed.

## What to Watch

An organization mandate does not prove MFA was enrolled before privileged work. Do not describe the successful organization-creation request as proof of immediate MFA enforcement. Bootstrap remains an initial-deployment path, not an ongoing manager-role administration or recovery API.

## Update 2026-12-04

ADR-036 is accepted: first-sign-in enrolment, implemented by `3c9c8d9` on `fix/P5-17-bootstrap-admin`. The original grace-period finding above describes the behaviour before that commit.

- Go build, integration-tag vet, unit tests and gosec passed; integration tests for bootstrap, the command and `tests/security` passed against real PostgreSQL. A12 failed when the change was deliberately broken.
- The unit suite had been failing `TestInstanceScopeTenantTables` on bootstrap queries; they were moved to tenant scope where possible and six exceptions carry written reasons. The scanner is unchanged.
- Outstanding: clean Compose acceptance of first-sign-in enrolment. The task stays WIP.
