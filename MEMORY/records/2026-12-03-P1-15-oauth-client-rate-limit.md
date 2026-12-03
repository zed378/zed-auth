# P1-15 — Per-client bound on the OAuth protocol endpoints (`BL-06`)

Date: 2026-12-03. Result: implemented; deployed and checked on staging the same day.

## Changed

- `/oauth/token` 600, `/oauth/revoke` 600 and `/oauth/introspect` 6000 requests per
  minute per authenticated confidential client, each in its own Redis namespace.
- `429` with `Retry-After`, `X-RateLimit-*` headers and an OAuth error body, before any
  code, refresh token or revocation is touched. Public clients are not counted (ADR-033).
- Contract, `docs/PLAN/05` Part B, clients and reference updated. No migration.

## Verified

- Backend integration suite (38 packages) and `gosec` at gate settings; browser suite 35/35.
- Moving the check after redemption makes the burned-code test fail.
- On a running local stack: headers on all three endpoints, none for a wrong secret, `429`
  on revocation past the bound while introspection still answers.

## Open

Public clients remain unbounded until a trusted client address exists
(`BL-05`). The bounds are the owner's estimates, not load-tested.
