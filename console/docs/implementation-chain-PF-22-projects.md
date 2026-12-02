# PF-22: project deletion

Status: implemented locally; live API and browser/manual acceptance remain open.

| Chain stage | Implementation |
|---|---|
| Design | Existing project list and shared table; PF-22 and `docs/UI-UX/08`. |
| Component | Shared Table row actions and ConfirmDialog, preserving project-name navigation. |
| State | Organization-keyed page owns the selected project identity; dialog data follows the current collection, including renamed projects, and disappearance closes confirmation. Mutation state belongs to that selection. |
| Interaction | Owner opens the row action, reads the permanent-deletion consequence, then confirms Delete project. |
| API dependency | Existing typed DELETE `/v1/organizations/{org_id}/projects/{project_id}`; `backend/internal/project/handler.go` refuses attached resources and supplies all counts. |
| Loading | Pending confirmation prevents dismissal and duplicate submission. |
| Error | Conflict details remain inline, include every blocking resource and link to Applications or Roles; other failures use safe retry guidance. |
| Empty | Existing initial-empty and filtered-empty states retained; successful deletion invalidates the organization project list. |
| Permission | Delete offered only to ORG_OWNER/INSTANCE_OWNER; read denial removes the dialog. Backend remains authoritative. |
| Responsive | Existing shared table and responsive modal behavior retained. |
| Accessibility | Named row-action summary, action-specific dialog title and button, inline alert, shared focus management. |
| Test | Fetch-backed component regressions cover confirmation before DELETE, 409 resource details/links, successful deletion/list refresh and absence of delete for ORG_ADMIN. `projects.states.test.tsx` also covers refreshed names and disappearance without DELETE. Existing form/state suites retained. |

Backend evidence: OpenAPI `deleteProject`, `backend/internal/project/handler.go` and `backend/internal/project/project_integration_test.go` implement/test owner-only deletion, dependency refusal and resource counts. No API or backend change is required.
