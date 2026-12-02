# PF-16 - Account profile and Granted Project panel states

Date: 2026-11-26. Status: WIP; remaining adoption and live/manual acceptance open.

Two parallel agents owned separate pages, tests and implementation-chain tables,
each instructed to finish within 20 turns. Existing Overview and Account password
form work, and the unrelated RTK rule change, were preserved. No backend, API
contract, authorization policy, commit or deployment change.

Account profile uses announced skeleton rows, shared failure treatments and
request-local retry. Transient refresh failure keeps the last-known profile and
mounted password draft. An authoritative HTTP 403 hides cached identity and
password policy, unmounting the password form and discarding its memory-only
draft. Independent MFA and Sessions reads keep their own states.

Granted Project management handles assignment and member reads independently.
Transient failures retain cached content and offer query-local retries. An
assignment denial hides cached assignments and an open removal confirmation.
A directory denial hides cached names and the person picker while authorized
assignment IDs, delegated roles and removal remain available. Existing subset,
revocation and confirmation behavior is preserved.

Evidence: `console/docs/implementation-chain-PF-16-account.md` and
`console/docs/implementation-chain-PF-16-grantedpanel.md`, with fetch-backed
component tests beside each page. References: `docs/UI-UX/14`, `09`, `13`, `16`
and the existing PF-16 task. No plan deviation.

Validation: the final full console suite passed 657 tests across 59 files with
`rtk proxy node node_modules/vitest/vitest.mjs run --maxWorkers=1` (778.64s).
All assertions and default timeouts were retained. This includes 14 new
regressions. Final lint and production build (including typecheck), 14 Chromium
workbench checks, the documentation check (188 documents), and
`git diff --check` passed. The panel's final focused run passed 25 tests across
three files, including existing subset, removal, revoked-grant and axe coverage.

Earlier runs were not green: the initial root `npm run check`, started before
the two new test files existed, reported 630 passed and 13 failed across 57
files (578.87s): 12 five-second timeouts and one Roles lookup that still showed
a loading skeleton. The Account focused run passed all seven new tests but
timed out in two existing tests. These runs overlapped other validation jobs.
After those jobs finished, the full single-worker rerun passed without source,
assertion or timeout changes for those failures. The initial failures remain
recorded here; they are not described as a passing run.

PF-16 remains WIP. Live-service, device layout and manual assistive-technology
acceptance are not established by component/workbench checks.
