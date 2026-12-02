# PF-16/17/19 lifecycle continuation

Date: 2026-11-27. Status: focused implementation and regression tests complete; full console validation is being run separately. The user asked to continue implementation in parallel, with no more than 20 turns per agent session. Three disjoint frontend slices completed within that cap; existing local changes were preserved.

PF-16: a failed organization list now offers a retry scoped to that query. Switching organization clears the prior query cache, so the switcher restores keyboard focus after its trigger remounts. Fetch-backed tests cover retry isolation and focus restoration.

PF-17: a save may finish after the caller resets its form. A delayed server field rejection now checks that the draft has not been reset before applying field errors, preventing stale errors from appearing on the new draft. The change adds no extra password or authenticator-code retention.

PF-19: User Detail tabs use the URL as their selection state, preserve unrelated query parameters, and let browser history restore the prior tab. All tab controls retain valid `aria-controls` targets while inactive panel contents remain unmounted. Regression coverage checks selection, history and panel relationships.

Validation: the focused suites passed 34 tests across six files (FormSystem 14/14, OrgSwitcher 16/16, User Detail 4/4). Combined lint, typecheck, production build, and workbench pass 14/14; documentation checks pass across 188 documents and `git diff --check` is clean. The first full component run completed 686/687 tests across 67 files in 933.66 seconds. Its sole failure was an existing User Detail keyboard test timing out after one second while awaiting asynchronously fetched profile content; that file passes in isolation. The test now allows five seconds for this fetch, and both User Detail suites pass 4/4. A full-suite rerun is pending. Manual assistive-technology acceptance is still open.

References: `docs/UI-UX/09-INTERACTION-DESIGN.md`, `docs/UI-UX/13-ACCESSIBILITY.md`, `docs/UI-UX/14-EMPTY-LOADING-ERROR-STATES.md`, `docs/UI-UX/15-FORM-UX.md`, `docs/UI-UX/17-UX-ACCEPTANCE-CRITERIA.md`, and the component layer in `docs/PLAN/11-TESTING.md`. Implementation chains: `console/docs/implementation-chain-PF-16-orgswitcher.md`, `console/docs/implementation-chain-PF-17-lifecycle.md`, and `console/docs/implementation-chain-PF-19-detail-tabs.md`.

No backend, API contract, authorization policy, deployment or commit was changed. PF-16/17/19 remain WIP; the focused tests do not establish live API behavior or manual assistive-technology acceptance. The single initial full-suite timeout must be followed by the pending rerun before claiming the full suite passes.

Follow-up: the [parallel recovery continuation](./2026-11-27-PF-16-17-18-parallel-recovery.md) completes that pending rerun. Its final single-worker run passes 694/694 tests across 70 files, including both User Detail suites and the subsequent regressions. Earlier results above are retained as run history; live/manual acceptance remains open.
