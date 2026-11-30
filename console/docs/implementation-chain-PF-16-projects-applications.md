# PF-16 — Applications project-context recovery

Status: focused implementation complete; live API and manual assistive-technology acceptance remain open. PF-16 remains WIP.

References: `docs/UI-UX/14-EMPTY-LOADING-ERROR-STATES.md` Error States;
`docs/UI-UX/09-INTERACTION-DESIGN.md` Error Recovery and request-local retry;
`docs/PLAN/11-TESTING.md` component layer.

| Chain step | Implementation |
|---|---|
| Design | Applications retains its breadcrumb, project navigation and table; failed project context adds an inline shared error banner. |
| Component | `ApplicationsScope` uses `ErrorState` independently of its applications `CollectionStateBoundary`. |
| State | Non-permission project-list failures are visible even when the applications request succeeds. Cached project names remain visible with a stale-data explanation. |
| Interaction | Retry refetches only projects; applications remain mounted and registration drafts remain intact. |
| API Dependency | Existing `GET /v1/organizations/{org_id}/projects` and application endpoints; no contract or server changes. |
| Loading | Existing initial skeletons remain; recovery preserves the applications table while project context reloads. |
| Error | Network failure gives connection guidance; server failure gives retry guidance; both identify the failed project name read. |
| Empty | Application empty-state handling remains with its collection boundary. |
| Permission | Existing access refusal from either query suppresses cached project names, rows, management actions and dialogs. The new banner is suppressed on access refusal. |
| Responsive | Banner uses existing wrapping, spacing and design tokens; table columns and breakpoints are unchanged. |
| Accessibility | Shared error uses `alert` with a native retry button. |
| Test | Fetch-backed regressions exercise an uncached network failure, targeted retry without application refetch, table preservation, and a server refresh failure with cached context and an unsaved registration draft. |

Both new regressions failed before implementation because no error or recovery action existed for a failed project-context request. Related Applications, Projects and SAML suites are included in focused validation. Projects itself required no additional change for this slice.
