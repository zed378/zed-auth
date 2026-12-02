# P4-12 — Webhook store and async delivery worker

**Date**: 2026-12-02  
**Task**: `P4-12` (Phase 4 — Webhooks for Important Events)  
**Status**: `WIP`  
**Branches**: `feat/P4-12-webhook-store`, `feat/P4-12-webhook-worker`

## What was built

1. **Tenant-scoped PostgreSQL store** (`backend/internal/webhook/store.go`, `store_integration_test.go`):
   - `NewStore(db, box)` fails closed when the database or `SecretBox` is missing or unusable.
   - `CreateEndpoint` generates a 32-byte random signing secret, seals it with AEAD bound to the endpoint ID, persists the ciphertext under `WithTenant`, and returns the plaintext secret once. `GetEndpoint` and `ListEndpoints` never return secret material.
   - `EnqueueDeliveries` / `EnqueueDeliveriesTx` fans out pending rows for active subscribed endpoints idempotently (`ON CONFLICT DO NOTHING`).
   - `ListDueDeliveries` recovers due pending deliveries for active endpoints and opens the sealed signing key. `MarkDelivered`, `MarkAttemptFailed`, `DisableEndpoint`, and `ListDeliveries` update and expose tenant-scoped delivery status without storing or returning response bodies.
   - Integration tests verified against real PostgreSQL (`-tags=integration`): secret-once disclosure, fail-closed `SecretBox`, cross-tenant isolation via RLS, idempotent enqueue skipping disabled endpoints, and retry/failure/delivered state transitions.
   - Defect caught during verification: scanning `text[]` directly into `*[]string` failed under `database/sql` + `pgx`; switched `GetEndpoint` and `ListEndpoints` to `to_jsonb(event_types)` + `json.Unmarshal` (matching `session/store.go`).

2. **Async delivery worker** (`backend/internal/webhook/worker.go`, `worker_test.go`):
   - Narrow `DeliveryStore`, `DeliverFunc`, and `DisableNotifier` interfaces decoupled from Postgres.
   - `Backoff` computes 1s exponential backoff capped at 1h without overflow; `allow` enforces per-endpoint rate limits without consuming delivery attempts.
   - `ProcessOrg` claims due rows, enforces per-delivery timeout, marks delivered/failed, and disables the endpoint + calls `DisableNotifier` once `MaxAttempts` is reached.
   - `Run` bounds per-org concurrency and drains in-flight tasks on context cancellation.
   - Seven unit tests verified monotonic capped backoff, delivery success, failure/disable/notify transitions, per-endpoint rate limiting, per-delivery timeout, cancellation/error propagation, and bounded concurrency.

## What remains open

- Align `DueDelivery.ID` (`int64` in `store.go` vs `string` in `worker.go`) and hydrate `Event` payloads when wiring `Store` and `Worker` together.
- Management API endpoints, OpenAPI contract updates, `audit`/`cmd/authservice` wiring, and `scripts/check.sh`.
- Open implementation gate decisions in `TASKS/specs/P4-12-webhooks.md` (non-local allow-list config source, endpoint-disable notification channel, delivery table partitioning).
