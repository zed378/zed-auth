# PF-16/17 — Overview states and Account password form

Date: 2026-11-26. Status: WIP; remaining adoption and live/manual acceptance open.

Two parallel agents owned disjoint console pages, tests and implementation-chain
documents. The root reviewed the changes and ran the combined console checks.
The existing change to `.agents/rules/antigravity-rtk-rules.md` was preserved.
No commit or deployment was performed.

Overview uses shared collection boundaries for KPI cards, recent activity and
organization settings. Refresh failures retain last-known data; retry fetches
only the failed query. A denied organization hides the cached dashboard, while
denied user access hides user counts and pending-invitation details. Regression
tests verify that KPI retry cannot navigate to its drill-down destination.

Account's existing password operation uses `FormSystem` and `useExplicitForm`:
blur/submit validation, field-level API errors, focus and live summary, DOM
autofill support and disabled controls while saving. Failures retain values only
in the mounted form's memory; success clears all password inputs, and remounting
starts empty. Passwords are never persisted as navigation drafts. Password-policy
enforcement and the API operation are unchanged.

Evidence: `console/docs/implementation-chain-PF-16-overview.md` and
`console/docs/implementation-chain-PF-17-account.md`. Plan references:
`docs/UI-UX/14-EMPTY-LOADING-ERROR-STATES.md`, `15-FORM-UX.md`,
`09-INTERACTION-DESIGN.md`, `11-MICRO-INTERACTIONS.md`, `13-ACCESSIBILITY.md`,
and `docs/PLAN/05-API-CONTRACT.md` Standard Error Format. No plan deviation.

Validation: `npm run check` passes lint, typecheck and 643 unit/component tests
across 57 files. `npm run build` passes. Documentation citations pass across 188
documents, and `git diff --check` passes. Chromium workbench passes 14/14 with
`npm run test:workbench -- --max-failures=1` outside the sandbox. The initial
sandbox browser run failed; its first external rerun hit the still-occupied Vite
port. Stopping the original run freed the port, and the final run passed.
Real-service E2E and manual acceptance have not been established in this session.
No backend or API contract changes.

PF-16/17 remain WIP. Account profile loading/error states remain outside this
slice; the password change adopts shared form behavior only.
