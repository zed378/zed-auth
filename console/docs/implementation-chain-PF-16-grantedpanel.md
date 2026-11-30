# PF-16 — Granted Project management panel states

References: `docs/UI-UX/14-EMPTY-LOADING-ERROR-STATES.md`, `docs/UI-UX/09-INTERACTION-DESIGN.md`, `docs/UI-UX/13-ACCESSIBILITY.md`, task PF-16. Gate P4-02/P4-06 is already shipped; this slice adopts existing state components without changing API authorization or assignment workflows.

| Step | Implementation |
|---|---|
| Design | Retains the receiving organization's existing side panel, assignment rows, role-source badges and removal confirmation. |
| Component | `GrantedProjectsPage.tsx` wraps assignment and member reads in `CollectionStateBoundary`; uses shared `Skeleton` placeholders. |
| State | Assignment and directory requests resolve independently. Definitive failures precede loading/empty; successful zero assignments retain their contextual explanation. |
| Interaction | Retry refetches only its failed query. Existing selection, role assignment and consequence-before-removal flows remain. |
| API Dependency | Existing received-grant, delegated-assignment and organization-member read hooks; existing assignment POST/DELETE operations remain unchanged. |
| Loading | Announced assignment-row and member-picker skeletons replace unannounced text. The assignment action cannot submit before its required data exists. |
| Error | Transient refresh failures retain last-known rows or members with the shared warning. No-cache failures do not invent a successful empty result. Existing independent assignment removal remains usable when member lookup fails. |
| Empty | Successful zero assignments keep “Nobody in this organization holds a role through this grant yet.” No filter is present, so filtered-empty is not applicable. |
| Permission | Existing hook mapping recognizes HTTP 403 independently of envelope code. Assignment denial hides cached assignments, assignment controls and removal confirmation. Directory denial hides cached names/options and assignment controls while independently allowed assignment IDs, delegated roles and removal remain available. Permission responses do not expose server details or offer futile retries. |
| Responsive | Existing fluid panel width, scrolling body, wrapped rows and footer layout remain; skeletons use existing tokens and full available width. |
| Accessibility | Shared busy/live loading regions and error alerts announce read status; existing dialog focus management, labels, role-source text and keyboard buttons remain. |
| Test | `grantedprojects.panel.states.test.tsx` exercises pending/no-empty flash, no-cache failure, stale assignments/directory with query-local retry, assignment denial over an open removal dialog, and directory denial with cached names removed while assignment IDs/removal remain. Existing `grantedprojects.test.tsx` covers role subsets, assignment payloads, removal consequences, revoked grants and axe. |

PF-16 remains WIP. Fetch-backed component tests do not establish live-service, browser-layout or manual assistive-technology acceptance.
