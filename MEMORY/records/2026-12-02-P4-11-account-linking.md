# P4-11 — Authenticated account linking (backend)

Date: 2026-12-02. Result: backend implemented; `P4-11` stays WIP.

## Changed

- `GET /v1/me/identities`, `POST /v1/me/identities/{provider}/link`,
  `DELETE /v1/me/identities/{provider}`, and the hosted `/login/social/{provider}/link`.
- The start handle is single-use and bound to user, organization, session and
  provider; the callback revalidates the live session and policy and locks the session
  row in the transaction that links and audits.
- Unlinking refuses to remove the last password or provider (ADR-032).
- New setting `AUTH_ACCOUNT_SETTINGS_URL`; no migration.

## Verified

- Backend integration suite and `gosec` at gate settings.
- Removing the revoked-session condition makes the mid-redirect abuse test fail.
- Generated server, console client and API reference regenerated.

## Found while verifying

The agent could not run anything. Its tests failed on first execution for fixture
reasons (a session cookie that is not shaped like a token, a trimmed newline, an
invalid sign-in binding), and the callback carried a branch that existed only for the
fake database; it is now an injectable lock that defaults to the database.

## Open

Console linked-identity screen and its end-to-end tests; the setting on staging;
`P4-10` acceptance, without which `P4-11` is not done.

Written by `agy` agents (Claude analysis, then Gemini implementation) with the owner's
decisions; fixes and verification by the orchestrator.
