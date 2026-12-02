# PF-16 — Overview network recovery

Date: 2026-11-30. References: `docs/UI-UX/09-INTERACTION-DESIGN.md`, `docs/UI-UX/13-ACCESSIBILITY.md`, `docs/UI-UX/14-EMPTY-LOADING-ERROR-STATES.md`, and `docs/PLAN/11-TESTING.md` component layer.

| Step | Implementation |
|---|---|
| Design | Preserve the Overview dashboard hierarchy and existing shared failure treatment. |
| Component | Organization settings, KPI cards and recent activity share the local network-error classifier in `OverviewPage.tsx`. |
| State | Browser fetch `TypeError` and typed network failures receive connection guidance. Other failures retain server guidance; permission priority is unchanged. |
| Interaction | Retry refetches only the failed query and retains the current location. Both user KPI cards recover from the same users request. |
| API Dependency | Existing organization, projects, users and events requests through the generated API client; no contract or authorization changes. |
| Loading | Existing named loading regions and skeleton geometry are unchanged. |
| Error | Initial offline reads explain that the service could not be reached and ask the user to check the connection. Raw exception text is not displayed. Existing cached-data handling remains in the shared boundary. |
| Empty | Existing zero KPI counts and seven-day empty activity explanation remain distinct from failed reads. |
| Permission | Existing organization-wide and request-local denial suppression remains covered by the state suite. |
| Responsive | No layout, grid, breakpoint or styling changes. |
| Accessibility | Network failures use the existing alert and keyboard-operable retry button. |
| Test | Four fetch-backed cases reject organization, projects, users and events reads with `TypeError`; each checks connection copy, hidden exception text, isolated retry, unchanged route and restored settings. All four failed before the fix. Overview suites pass 12/12 tests. |

PF-16 remains WIP. Component fixtures do not establish live API, browser layout or manual assistive-technology acceptance.
