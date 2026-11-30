# PF-17/19 — Server rejection retention and search feedback

Date: 2026-11-26. Status: focused implementation complete; integration validation recorded below. PF-17 and PF-19 remain WIP.

Two parallel agent sessions, each capped at 20 turns, continued the existing frontend work. Existing uncommitted changes were preserved. No backend, API contract, authorization policy or reference plan changed.

PF-17: blurring a server-rejected field without changing its value previously cleared the API error through local-only validation. The shared form retains that rejection until correction, explicit resubmission or reset. Only rejected field names are tracked in the new ref; no additional password or authenticator-code values are retained. Regression coverage includes unchanged blur, edit/blur, DOM autofill and explicit retry.

PF-19: Global Search now announces the current selectable result count in a stable polite live region outside the listbox. Counts clear during debounce, fetch and failure. Composition arrow and Enter keys remain owned by the input method; normal result navigation resumes afterward. Regression coverage includes singular/plural counts, retained focus, stale-count removal on failure and composition handling.

Evidence: `console/docs/implementation-chain-PF-17-recovery.md` and `console/docs/implementation-chain-PF-19-global-search.md`. References: `docs/UI-UX/13-ACCESSIBILITY.md`, `14-EMPTY-LOADING-ERROR-STATES.md`, `15-FORM-UX.md`, `17-UX-ACCEPTANCE-CRITERIA.md`, and the PF-17/PF-19 task cards. Component regression tests are the unit/component layer of `docs/PLAN/11-TESTING.md`; they do not establish live-service or manual assistive-technology acceptance. No plan deviation.

Validation: the full console suite passes **679 tests across 64 files** with `rtk npx vitest run --maxWorkers=1` (636.29 seconds). Focused runs pass 13 FormSystem tests and 12 tests across the three Global Search suites; the new regressions failed before their fixes. Final production build (including TypeScript checking), lint, documentation checks across 188 documents, and `git diff --check` pass. jsdom emits its existing unimplemented canvas-context warnings during the full suite; they do not fail tests. Browser, live API and manual assistive-technology acceptance were not run in this session.

Both parallel sessions finished below the 20-turn cap (approximately 12 and 14 tool turns). No commit or deployment was made.
