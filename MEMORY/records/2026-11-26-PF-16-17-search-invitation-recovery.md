# PF-16/17 — Search and invitation recovery

Date: 2026-11-26. Status: focused implementation complete; PF-16 and PF-17 remain WIP pending wider and live/manual acceptance.

Two parallel implementation sessions, each capped at 20 turns, repaired independent existing-console defects. An integration session verified their combined changes. Existing uncommitted work was preserved. No backend, API contract, authorization policy, commit or deployment changed.

PF-16: Global Search now announces a definitive failure while a sibling directory is still loading. It uses the shared neutral network/server/permission treatment, keeps the search text, and retries only failed idle directory requests. The alert sits outside the results listbox. Cached matches remain unavailable during failure; the permission regression verifies that cached private names and raw server details are hidden and no retry is offered for denial.

PF-17: a successful invitation no longer produces an unhandled rejection when its subsequent user-list invalidation rejects. The existing successful close/reset behavior is preserved and the invitation POST is not repeated. Projects, Roles and Applications already used this invalidation-recovery convention; the invitation form now follows it.

Focused evidence: four Global Search regressions failed before its repair, then the search/state/result suites passed 12 tests in three files. The invitation suite failed before its repair due to an unhandled `Refresh failed` rejection, then passed four tests with no unhandled error. Chain tables: `console/docs/implementation-chain-PF-16-global-search.md` and `console/docs/implementation-chain-PF-17-invitation-refresh.md`.

References: `docs/UI-UX/06-VISUAL-LANGUAGE.md`, `09-INTERACTION-DESIGN.md`, `13-ACCESSIBILITY.md`, `14-EMPTY-LOADING-ERROR-STATES.md`, `15-FORM-UX.md`, `19-FRONTEND-IMPLEMENTATION-CHAIN.md`, and the PF-16/PF-17 task cards. No plan deviation.

Combined validation: focused Search 12 tests and invitation 4 tests pass, as do final lint, production build/typecheck, documentation checks (188 documents), whitespace checks, and 14 Chromium workbench tests (serial, 1.6 minutes). Both the four-worker baseline and corrected single-worker full suite were interrupted after prolonged execution without a summary; neither is a pass. The first single-worker attempt through `npm test` was rejected because the script already supplies `--maxWorkers=4`. Only the identified test-process trees from this session were stopped; unrelated projects' processes were left untouched.

Full-suite, live API, feature-specific browser/screen-reader interaction and remaining cross-screen acceptance stay open. Workbench checks validate shared components, not these features against a live service. Placeholder Organization Settings and Instance screens were not expanded into new features.
