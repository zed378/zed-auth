# PF-24 — invitation email availability

Date: 2026-11-30. References: `docs/UI-UX/15-FORM-UX.md` (async validation), `docs/UI-UX/14-EMPTY-LOADING-ERROR-STATES.md`, and `docs/PLAN/05-API-CONTRACT.md` (list users and invite user).

| Step | Implementation |
|---|---|
| Design | Check a syntactically valid address while the invite remains editable, and give a clear result before the review step. |
| Component | The shared two-step invite panel in `UsersPage.tsx`; inline checking, available, in-use, and lookup-unavailable feedback use the email field. |
| State | Results are scoped to the normalized current address. Editing invalidates prior and pending results; late responses cannot replace current feedback. |
| Interaction | A blur starts the advisory check. Continue waits for an in-flight check, focuses and retains an in-use address, and otherwise advances. A lookup failure does not block the invitation. |
| API dependency | Uses the existing organization-scoped, paginated `GET /v1/organizations/{org_id}/users?search=...`; exact normalized equality avoids treating substring matches as duplicates. No availability endpoint or schema change was introduced. The invite `POST` remains authoritative for concurrent creation conflicts. |
| Error | A failed availability read explains that the check was unavailable and allows the administrator to proceed; a later create conflict stays mapped to the field with the draft retained. |
| Accessibility | Inline progress and result are associated with the email field; an existing-address result marks the field invalid and restores focus there. |
| Test | `users.forms.test.tsx` verifies an editable input during lookup, stale response suppression after editing, exact matching on a later cursor page, and the authoritative POST-conflict path. |

Focused validation: `users.forms.test.tsx` passes (6 tests); console lint and TypeScript checks pass. A live API check remains part of E2E acceptance.
