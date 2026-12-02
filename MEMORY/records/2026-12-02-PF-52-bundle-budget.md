# PF-52 — Console bundle size budget

| | |
|---|---|
| **Date** | 2026-12-02 |
| **Task** | `TASKS/PHASE-F-FRONTEND-IMPLEMENTATION.md` § PF-52 |
| **Phase** | Phase F |
| **Surface** | console, infra |
| **Author** | Codex session (20-turn limit), reviewed and corrected by Claude |
| **Commits / PR** | `9830eba` on `feat/PF-52-bundle-budget` |
| **Status** | Partially completed |

---

## What Changed

CI now fails when the console's entry graph or a route exceeds its gzip budget, when a budgeted route or the build is missing, or when a lazy page has no budget. Detail and measured baseline: `console/docs/implementation-chain-PF-52-budget.md`.

## Review Findings

The delegated checker measured only the routes listed in the budget file, so a new lazy page passed unmeasured. Fixed; the new test fails with the loop disabled.

## Verification

Branch: `npm run check` 757 tests before the fix; after it, 7 script tests, lint, build and `check:bundle` pass.

Run on the three branches merged together: `npm run e2e` 35/35; `scripts/check.sh` 48 passed, 3 skipped, 1 failed. The failure is already on `main`: `public-site/scripts/check-console-docs.mjs`, `public-site/scripts/check-phase4-docs.mjs` and `scripts/check-vm-social-config.py` lack the executable bit.

## Open

Large-dataset behaviour, layout shift, query staleness, public-site budget and real-device measurement.
