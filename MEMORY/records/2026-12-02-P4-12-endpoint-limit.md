# P4-12 — Endpoint limit and list pagination

Date: 2026-12-02. Result: done on `feat/P4-12-endpoint-pagination`; `P4-12` stays WIP.

## Changed

- `GET /v1/organizations/{org_id}/webhooks` is cursor-paginated (`page_size`, `page_token`).
- An organization holds at most 20 endpoints (owner decision), set by
  `AUTH_WEBHOOK_MAX_ENDPOINTS` (1 to 100). The next create answers 409.
- Creation takes a per-organization advisory lock, then counts in a second statement.

## Verified

- `webhook`, `config`, `docsdrift` and `cmd/authservice` tests pass with the
  integration tag.
- Twelve concurrent creations against a limit of 3 produce exactly 3; with the lock
  removed the same test produced 5.

## Open

Real-receiver and staging acceptance.

Pagination was written by a Codex session whose build and tests timed out in its
sandbox; they were run afterwards by the orchestrator.
