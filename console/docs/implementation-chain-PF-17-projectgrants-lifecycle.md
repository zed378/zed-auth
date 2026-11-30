# PF-17 — Recover Project Grant role loading within the draft

Status: implementation and focused validation complete. Live API, browser and manual assistive-technology acceptance remain open.

References: `docs/UI-UX/09-INTERACTION-DESIGN.md` Error Recovery and inline fetch retry; `docs/UI-UX/14-EMPTY-LOADING-ERROR-STATES.md` Error States; `docs/UI-UX/15-FORM-UX.md` Multi-Step Flows; PF-17 step 7 in `TASKS/PHASE-F-FRONTEND-IMPLEMENTATION.md`; component testing in `docs/PLAN/11-TESTING.md`.

| Chain step | Implementation |
|---|---|
| Design | Existing two-step Project Grant modal and design tokens retained. |
| Component | `CreateGrantModal` receives a retry callback from the existing roles query. |
| State | A failed role read exposes retry in the current draft. Reopening the modal is no longer suggested as a recovery action because it does not remount the query. |
| Interaction | Retry fetches only this project's roles. The organization draft remains editable and is retained while waiting and after recovery. |
| API Dependency | Existing generated `GET /v1/organizations/{org_id}/projects/{project_id}/roles`; request shapes and grant creation payload are unchanged. |
| Loading | The existing role-loading message replaces the retry action while fetching, preventing repeated clicks. |
| Error | Factual inline role-loading error offers retry. A later failure leaves retry available. |
| Empty | Existing no-project-roles guidance is shown if a successful retry returns no roles. |
| Permission | Existing grants access handling and server authorization are unchanged. |
| Responsive | Existing modal scrolling, fieldset and shared button styling are retained. |
| Accessibility | Retry is a named native button with `type="button"`, so it cannot submit the form or advance review. The existing role-loading alert remains available. |
| Test | `projectgrants.lifecycle.test.tsx` exercises a failed role request followed by delayed recovery, isolated GET requests, pending loading feedback, preserved partner draft, and continuation to the review step without creating a grant. |

The regression failed before the implementation because no retry action existed. Validation: `rtk npx vitest run --maxWorkers=1 src/pages/projectgrants.lifecycle.test.tsx src/pages/projectgrants.forms.test.tsx src/pages/projectgrants.states.test.tsx src/pages/projectgrants.test.tsx` passes 28 tests across four files. Scoped ESLint and `git diff --check` pass. The integrating session owns full-console validation. PF-17 remains WIP.
