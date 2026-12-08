# PF batch 2: hosted login, MFA, password, logout screens, component tests and renewal

Date: 2026-12-08 (work committed 2026-12-04). Result: integrated on `feat/PF-12-batch2-integration`; not merged to `main` when this record was written, not deployed.

## What is on the branch

| Card | Done | Still open |
|---|---|---|
| `PF-12` | The destination is kept across silent renewal and refresh (`a6c5fa6`) | Live acceptance against a deployed console |
| `PF-39` | Login page: error summaries linked to their fields, focus on the first invalid field, mobile styling (`b415858`) | Manual and device acceptance |
| `PF-40` | MFA challenge and enrolment screens (`f9f4eaf`); the static QR colour no longer trips the branding guard (`1ae5b0d`) | Manual and device acceptance |
| `PF-41` | The password policy is shown before submission, invalid links recover (`84931f4`); token-leak abuse tests, and the token is redacted from logged errors (`5ef16a3`) | Manual acceptance |
| `PF-42` | Logout and authorization error screens (`1d5fbc4`) | Consent screen, manual acceptance |
| `PF-48` | Component state tests, then fixes for loading state, the pagination reason, row-menu focus and scroll lock (`e8d4dfa`, `eb8191b`, `b0bfadf`) | Coverage of the remaining pages |

## Verification (2026-12-08, on `b0bfadf`)

- Console: `npm run lint`, `typecheck`, `test` (920 of 920 tests pass) and `build` all exit 0.
- Backend: `go vet` and `go build ./...` are clean. Unit tests pass for `internal/login` and `internal/oauth/...`. The `integration`-tagged tests for `internal/login` and `internal/oauth/authorize` pass against real Postgres and Redis.
- A Codex run of the same suite saw one timeout in `scripts/check-bundle-budget.test.mjs` while four checks shared the machine. The test passed in isolation and in the run above, so it is load-sensitive, not broken.
- `git merge-tree` against `main`: clean.

Not verified: live end-to-end runs against staging, and manual or device acceptance. Every card stays WIP until those are done.
