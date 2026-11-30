# PF-19 — Global Search result announcements and composition keys

Status: focused implementation complete; manual assistive-technology and browser acceptance remain open. Continues PF-14/PF-16 without changing API or authorization behavior.

References: `docs/UI-UX/13-ACCESSIBILITY.md` Keyboard Navigation and Screen Reader Support; `14-EMPTY-LOADING-ERROR-STATES.md` State Priority; `17-UX-ACCEPTANCE-CRITERIA.md` per-screen checklist; PF-10 step 4 and PF-19 step 4 in `TASKS/PHASE-F-FRONTEND-IMPLEMENTATION.md`; `docs/PLAN/02-REQUIREMENTS.md` WCAG 2.1 AA requirement.

| Chain step | Implementation |
|---|---|
| Design | Existing search modal, result groups and tokens retained. Result feedback is visually hidden. |
| Component | `GlobalSearch` uses a persistent status region outside its listbox. Shared `Modal` and `ErrorState` remain unchanged. |
| State | A successful current query announces the number of selectable matches, with singular/plural wording. The status content clears as soon as results cease to be current. |
| Interaction | Input-method composition owns its arrow and Enter keys. Ordinary arrow navigation and Enter selection resume outside composition. |
| API Dependency | Existing generated organization/project/user reads and exact-ID lookups only. No endpoints or request shapes added. |
| Loading | No previous count is announced while debounce or fetching makes matches unavailable. Existing delayed loading feedback remains. |
| Error | Failed refresh clears the successful count; existing factual alert, retry behavior and retained query remain. |
| Empty | Existing no-matching-resources announcement remains. The count region stays empty when there are no selectable results, avoiding duplicate zero-result feedback. |
| Permission | Existing role gates and hidden stale results on permission failure remain. No new resource details are announced. |
| Responsive | No visible geometry or layout change; existing scrollable modal and result list remain. |
| Accessibility | Polite atomic live region announces asynchronous result counts without moving input focus. Composition keystrokes cannot change the selected result or navigate. |
| Test | `GlobalSearch.keyboard.test.tsx` covers plural/singular feedback, focus retention, cleared counts during debounce and failed refresh, and composition arrow/Enter handling followed by ordinary navigation. Existing search/state suites cover access scoping, recovery and keyboard closure. |

The initial two regressions failed before the implementation: no result-count status existed, and a composing ArrowDown changed the selected result. Automated tests do not establish screen-reader or browser sign-off.

Validation: `npx vitest run --maxWorkers=1 src/app/shell/GlobalSearch.keyboard.test.tsx src/app/shell/GlobalSearch.states.test.tsx src/app/shell/GlobalSearch.test.tsx` passes all 12 tests across three files. Full-console build, lint and acceptance checks are tracked by the integrating session.
