# P4-12 — Webhook storage with row-level security

| | |
|---|---|
| **Date** | 2026-12-02 |
| **Task** | `TASKS/PHASE-4-ENTERPRISE-INTEROP.md` § P4-12 |
| **Phase** | Phase 4 |
| **Surface** | backend |
| **Author** | Codex session (20-turn limit), reviewed and corrected by Claude |
| **Commits / PR** | `8bbccd2` on `feat/P4-12-webhook-storage` |
| **Status** | Partially completed |

---

## What Changed

Migration `20261202000048_webhooks` adds `webhook_endpoints` and `webhook_deliveries` with row-level security and least-privilege grants. Nothing reads or writes them yet, so no webhook capability is available. The outbound primitives (`backend/internal/webhook/ssrf.go`, `delivery.go`, `secrets.go`) were already on `main` from the [earlier partial implementation](./2026-11-27-P4-12-webhook-security-primitives.md) and are not yet called by the service.

**Correction (2026-12-02):** the board entry written with this record said the sender was not built. It was.

## Review Findings

The foreign key to `events` let one organization queue another organization's event, because referential checks ignore row-level security. An `AFTER` trigger now requires the event to belong to the delivery's organization, for the schema owner too; its test failed on the original schema. The delegated test file did not compile although the session reported a successful `go vet`.

## Verification

Branch: full backend integration suite passes on rerun. One earlier full run failed in package `user`; it passed alone (34/34) and in the rerun, and the cause was not captured.

Run on the three branches merged together: `npm run e2e` 35/35; `scripts/check.sh` 48 passed, 3 skipped, 1 failed. The failure is already on `main`: `public-site/scripts/check-console-docs.mjs`, `public-site/scripts/check-phase4-docs.mjs` and `scripts/check-vm-social-config.py` lack the executable bit.

## Open

Attempt bound of 10 is provisional (the spec gives none). `webhook_deliveries` is not partitioned although `docs/PLAN/04` describes partitioning. Deliveries must expire before an `events` partition is dropped. Allow-list configuration source and disable-notification channel are undecided; endpoint creation must fail closed until they are.
