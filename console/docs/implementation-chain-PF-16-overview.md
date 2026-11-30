# PF-16 — Organization Overview states

References: `docs/UI-UX/14-EMPTY-LOADING-ERROR-STATES.md`, `docs/UI-UX/09-INTERACTION-DESIGN.md`, task PF-16.

| Step | Implementation |
|---|---|
| Component | `OverviewPage.tsx` uses `CollectionStateBoundary` for each KPI, recent activity, and the organization-settings summary. |
| State | Shared priority resolves definitive failures before pending/empty. Successful zero counts remain meaningful figures; successfully empty activity retains its existing seven-day explanation. |
| Loading | Each request has an announced loading region and its existing skeleton geometry. Defaults are not presented as actual settings while the request is pending or has failed without data. |
| Error | Failed refreshes keep last-known figures, activity and settings alongside the shared failure notice. A section with no cached result shows only the failure treatment. |
| Interaction | Each retry calls only the corresponding query's refetch, preserving the rest of the dashboard and avoiding page navigation or scroll calls. |
| Permission | Organization denial removes the cached name, dashboard and resource links. Users denial removes cached counts and the pending-invitation banner; projects/events denials stay local to their sections. Permission messages omit API details and offer administrator recovery rather than retry. |
| API Dependency | Existing organization, projects, users and events queries; no new operations or authorization decisions. |
| Responsive | Existing card grid, spacing and fluid activity/settings layout are retained. |
| Accessibility | Loading uses the shared busy region; failures use alerts and shared keyboard-accessible retry buttons. Existing region names and activity table remain intact. |
| Test | `overview.states.test.tsx` exercises pending sections, no empty/default flash, request-local activity retry, stale activity/settings retention, user-denial isolation and organization-denial suppression through the generated client with fetch fixtures. `overview.test.tsx` retains policy, destination, empty-organization and axe checks. |

PF-16 remains WIP. Live API, browser layout and manual assistive-technology acceptance are not established by these fetch-backed component tests.
