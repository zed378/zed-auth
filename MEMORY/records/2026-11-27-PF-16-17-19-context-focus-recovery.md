# PF-16/17/19 context, validation and focus recovery

Date: 2026-11-27. Three parallel frontend sessions, each capped at 20 turns, continued the existing Phase F foundation work. Existing local changes were preserved.

PF-16: Applications now reports a failed project-name read even when its application list succeeds. Recovery retries only the projects query, retains cached names with a stale-data explanation, and preserves application rows and registration drafts. Fetch network errors receive connection guidance. Two fetch-backed regressions cover uncached failure and cached refresh failure.

PF-17: Policies retains server field errors when an unchanged control loses focus. A corrected control revalidates on blur; explicit submission can retry. Rejection snapshots clear on submission, successful save and discard. A regression covers numeric, boolean and sign-in method controls. The four policy suites pass 33/33 tests, with the final lifecycle regression also passing after cleanup.

PF-19: Selecting an authorization search result moves keyboard focus to a named access region that remains mounted during delayed success or failure. Returning to search restores focus to the search input. Two keyboard regressions pass and both fail when the selection focus effect is removed.

Integration validation: the final single-worker component suite passes 699/699 tests across 73 files in 808.36 seconds, including all five new regressions. Final production build including TypeScript, lint, Chromium workbench 14/14, documentation checks across 188 documents and diff checks pass. Existing jsdom canvas warnings remain non-failing. The earlier concurrent build observed the accessibility agent's temporary mutation-check state; the restored final code passes. Applications' initial related run exposed missing network classification (45/46); the final full suite verifies the correction.

References: `docs/PLAN/11-TESTING.md` component/E2E layers; `docs/UI-UX/09-INTERACTION-DESIGN.md`, `13-ACCESSIBILITY.md`, `14-EMPTY-LOADING-ERROR-STATES.md`, and `15-FORM-UX.md`. Implementation chains: `console/docs/implementation-chain-PF-16-projects-applications.md`, `console/docs/implementation-chain-PF-17-orgsettings.md`, and `console/docs/implementation-chain-PF-19-authorizations.md`.

PF-16/17/19 remain WIP. Live API and manual assistive-technology acceptance remain open. No backend, API contract, authorization policy, reference specification, deployment or commit changed.
