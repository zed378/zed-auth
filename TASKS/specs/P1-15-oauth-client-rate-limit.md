# P1-15 — Per-client bound on the OAuth protocol endpoints (`BL-06`)

Date: 2026-12-03. References: `TASKS/BACKLOG.md` BL-06, `docs/PLAN/05-API-CONTRACT.md`
§ Rate Limiting, `docs/PLAN/09-SECURITY.md`, `docs/SECURITY/02-ATTACK-SURFACE-AND-SCENARIOS.md`,
ADR-017.

## Objective

Bound what a compromised confidential client can ask of `/oauth/token`,
`/oauth/introspect` and `/oauth/revoke`.

## Requirements

- Per client per minute: token 600, revoke 600, introspect 6000 (owner decision,
  2026-12-03). The numbers are estimates, not load-test results.
- Each endpoint counts in its own namespace, so introspection traffic cannot spend the
  allowance a revocation needs.
- `X-RateLimit-Limit`, `-Remaining` and `-Reset` on every counted response; over the
  bound `429`, `Retry-After`, and the OAuth error body with `temporarily_unavailable`.
- The check runs after client authentication and before any code, refresh token or
  revocation is touched.
- Fails open when Redis is unreachable (ADR-017). No database change.

## Authorization and abuse cases

| Case | Handling | Test |
|---|---|---|
| A stranger spends an application's allowance using its public `client_id` | Counted only after a confidential client proves its secret | `TestAWrongSecretCannotSpendAClientsAllowance` |
| The same against a public client, locking out every user of a browser app | Public clients are not counted | `TestAPublicClientIsNeverCounted` |
| A refused exchange burns the authorization code | Refusal precedes redemption | `TestARateLimitedExchangeDoesNotBurnTheCode` |
| A refusal leaks something about a token | Body carries only the rate limit error | `TestIntrospectionAndRevocationHaveSeparateBounds` |

## Not covered

- Public clients stay unbounded per client. Bounding them needs a key an outsider cannot
  spend, which means a trusted client address (`BL-05`).
- Failed client authentications are not counted here; guessing is the cooldown limiter's
  job, and whether it covers these endpoints was not examined in this task.

## Logging, rollback, risk

Refusals use the existing `client` bound metric; no token or secret is logged. Rollback is
redeploying the previous image. Risk: a legitimate service above a bound sees `429`;
the headers let it pace itself, and the values are constants in `internal/ratelimit`.
