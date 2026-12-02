# PF-30: Current role deletion consequences

Status: Partially implemented; live and manual acceptance remain open.

This continuation implements PF-30's accurate affected-grant count requirement without changing the API or authorization rules. The existing Roles page retained the selected role object when opening deletion confirmation. A later successful list refresh updated the table but left that confirmation's count unchanged.

| Step | Implementation |
|---|---|
| Design | Existing Roles table and deletion confirmation; PF-30 and `docs/UI-UX/08-PAGE-SPECIFICATIONS.md`. |
| Component | Existing `RolesInProject`, `DeleteRoleDialog` and shared `ConfirmDialog`. |
| State | Deletion selection identifies the role; its current data comes from the latest roles collection. Keying the dialog by the resolved role identity resets mutation/error state when that role disappears or changes. |
| Interaction | Opening deletion shows the current role. Background refresh updates its affected-user count; disappearance closes confirmation without issuing DELETE. |
| API dependency | Existing `GET /v1/organizations/{org_id}/projects/{project_id}/roles` returns `grant_count`; existing DELETE remains unchanged. `backend/internal/role/handler.go` renders the count and `backend/internal/role/store.go` calculates `GrantCounts`. |
| Loading | Existing collection skeleton remains unchanged. No additional request or loading state is introduced. |
| Error | Existing stale-data warning and retry remain; the last successful collection is retained after a refresh failure. |
| Empty | Existing genuine/filtered empty states remain. An empty successful refresh removes confirmation for the missing role. |
| Permission | Existing permission denial suppresses the table and confirmation. Server authorization remains authoritative. |
| Responsive | Existing shared table/modal behavior and token classes remain unchanged. |
| Accessibility | Existing labelled modal, action verb and focus ownership remain; no disabled or unreachable replacement control is introduced. |
| Test | Fetch-backed regressions in `roles.states.test.tsx` cover count changes, disappearance with zero DELETE requests, and removal of a vanished role's failed-deletion message before another role is selected. Existing role suites cover forms, collection states, refusals and axe checks. |

## Remaining acceptance

Live API/browser and assistive-technology acceptance are not claimed by this continuation. PF-30 also calls for built-in roles to be non-editable, while the existing backend explicitly protects built-in keys/deletion but permits display-name and permission edits. That discrepancy requires an explicit decision rather than silently changing the established behavior here.

Code discovery attempted the installed `codebase-memory-mcp cli search_graph` first; it failed to load saved runtime settings, so bounded source reads were used.
