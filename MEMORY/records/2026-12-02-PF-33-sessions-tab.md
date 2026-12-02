# PF-33 — User detail Sessions tab

| | |
|---|---|
| **Date** | 2026-12-02 |
| **Task** | `TASKS/PHASE-F-FRONTEND-IMPLEMENTATION.md` § PF-33 |
| **Phase** | Phase F |
| **Surface** | console |
| **Author** | Codex session (20-turn limit), reviewed and corrected by Claude |
| **Commits / PR** | `08db51a` on `feat/PF-33-sessions-tab` |
| **Status** | Partially completed |

---

## What Changed

The Sessions tab marks the current session "This device", shows last activity as relative time, uses the secondary variant for revoke, and keeps a busy control visible while an optimistically removed row is being revoked. Comparison table: `console/docs/implementation-chain-PF-33-sessions.md`.

## Review Findings

The badge text changed without updating `console/e2e/sessions.spec.ts`, which selected the current row by the old text. Spec updated before the E2E run. Open design question: the busy control sits outside the table because the specification asks both for optimistic removal and for a spinner at constant width.

## Verification

Branch: `npm run check` 755 tests and build pass.

Run on the three branches merged together: `npm run e2e` 35/35; `scripts/check.sh` 48 passed, 3 skipped, 1 failed. The failure is already on `main`: `public-site/scripts/check-console-docs.mjs`, `public-site/scripts/check-phase4-docs.mjs` and `scripts/check-vm-social-config.py` lack the executable bit.

## Open

Spinner geometry and phone-width appearance not checked visually; role-based visibility not verified for every role.
