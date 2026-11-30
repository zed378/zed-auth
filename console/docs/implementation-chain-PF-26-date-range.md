# PF-26 — Audit Log date range boundary

Date: 2026-11-30. References: `docs/UI-UX/08-PAGE-SPECIFICATIONS.md` (Audit Log), `docs/PLAN/05-API-CONTRACT.md` and generated `listEvents` contract.

| Step | Implementation |
|---|---|
| Design | The date-only “To” filter includes the whole selected UTC date. |
| Component | `AuditLogPage` sends the midnight after that date as the API's exclusive `to` bound. |
| State | Filter changes continue resetting cursor history; clearing filters removes both date bounds. |
| API dependency | Existing generated `GET /v1/organizations/{org_id}/events`; no API changes. The contract defines `to` as exclusive. |
| Test | The audit log state suite verifies the next-midnight query value and displays a result at `23:59:59.999Z`; it also retains the clear-filter regression. |

Validation: `auditlog.states.test.tsx` passes (6/6); console TypeScript check passes. This fixes the previously omitted final second of a selected day without changing event rendering or payload handling.
