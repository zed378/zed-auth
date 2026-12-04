# P1-13 and a parallel batch: address bounds, audit addresses, guards, console and site work

Date: 2026-12-03. Result: integrated on `fix/P1-13-ip-bound-password`; not merged to `main`, not deployed.

## Backend and contract

| Work | What changed |
|---|---|
| `BL-14` (`P1-13`) | Password change counts against the client address; `/login/forgot` 30 per hour per address; `/oauth/token` 600 per minute per address for public clients and failed client authentication (ADR-035). A `client_id` that is not a UUID is "unknown client" instead of a server error that went uncounted |
| `BL-12` (`P1-14`) | Hosted-login, OAuth and SAML audit events and the access log carry the client address; the logout handler was missing the resolver in `main.go` |
| `P0-12` | `tests/security/instance_scope_test.go` fails when instance-scoped code names a tenant table |
| `P4-12` | The webhook worker listed organizations with a query that row-level security answered with nothing, so no webhook was ever delivered; it now pages through `organizations_page` |
| `BL-04` (`P1-25`) | OpenAPI descriptions no longer cite `docs/` paths; `scripts/openapi-shipped-paths.py` checks it |

## Console and public site

| Card | Done | Still open |
|---|---|---|
| `PF-12` | One module declares route permissions; guards and navigation read it | Destination kept across silent renewal, refresh stability |
| `PF-23` | Redirect URIs edited per row; API rejections shown on the row they quote | Shared validation source, live end-to-end acceptance |
| `PF-28` | Organization list, create, suspend (typed), reactivate for `INSTANCE_OWNER` | Instance policies and instance audit: no endpoint serves either |
| `PF-35` | Narrow-width layout for account settings | Testing on real devices |
| `PF-44` | Landing page claims and calls to action | Measured first paint, rendered accessibility |
| `PF-45` | About page states shipped capabilities and the delegation limit | Monitoring of the disclosure address is unverified |
| `P4-14` | Delegation and SAML guides corrected against the code | Social login guide waits for `P4-10`/`P4-11` |

## Instance-scope guard: what it cannot see

Ambiguous methods across packages, interface and reflection calls, forwarded callbacks and
function fields, qualified constants, runtime or embedded SQL, external or generated code,
stored function bodies, comma-separated `FROM`, and later removal of row-level security.

## Not covered

- No behaviour test for the address on password and "this was not me" events; the literal
  check in `internal/login` covers their presence. Events written without a request keep no address.
- Introspection and revocation have no per-address bound.
- Description of project grant creation in the OpenAPI still says assignment "arrives with `P4-02`".

## Process

Codex sessions with a 20-turn limit, one worktree each; most ran out before verifying, and
verification was done by the orchestrator. It found and fixed: a webhook fix that moved the
query without correcting it, a test line inserted into the wrong test, indexed server errors
the API never sends, a removed password rule the server enforces, removed disclosure
commitments, and an ambiguous test that had never run.
