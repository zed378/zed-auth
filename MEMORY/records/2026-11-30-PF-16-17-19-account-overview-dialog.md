# PF-16/17/19: Account isolation, Overview recovery and dialog focus

Date: 2026-11-30. Three parallel implementation agents completed disjoint console slices within the requested maximum of 20 turns each. Account implementation took 15 turns and Overview implementation took 9; subsequent verification follow-ups also stayed within each agent's cumulative cap. Root reviewed the combined source changes and completed integration validation. The starting working tree was clean.

PF-16: Overview now classifies browser fetch `TypeError` as a network failure across organization settings, KPI cards and recent activity. Four fetch-backed regressions verify connection guidance, suppression of raw exception text, request-local retry and unchanged navigation. Both Overview suites pass 12/12 tests.

PF-16/17: Account profile cache keys include the subject as well as organization context, and profile reads wait for restored claims. The password form is keyed by context, subject and profile identity, discarding credentials and feedback on identity/context changes even when the destination is already cached. Four new fetch-backed lifecycle regressions cover restoration, subject changes, cached context changes and late password-save success. All three Account suites pass 19/19 tests.

PF-19: Shared dialog registration now follows the open lifecycle while Escape reads the current dismissal policy through a ref. Pending-state changes retain focus, the original trigger and nested dialog ordering. Two behavioral regressions cover focus retention, live Escape policy, trigger restoration and ownership by the upper dialog. Dialog and confirmation suites pass 22/22 tests.

All ten new regressions failed against the original implementation before their fixes. Implementation chains: `console/docs/implementation-chain-PF-16-overview-recovery.md`, `console/docs/implementation-chain-PF-17-account-lifecycle.md`, and `console/docs/implementation-chain-PF-19-dialog-lifecycle.md`.

Integration validation: lint and production build including TypeScript pass. The full direct Vitest run passes 710/710 tests across 74 files in 578.93 seconds. Chromium workbench passes 14/14 in 14.9 seconds. Documentation checks pass across 188 documents and final diff whitespace checks pass. Existing jsdom canvas warnings remain non-failing.

Verification history: initial command-wrapper runs were interrupted without test summaries and are not counted as passes. Direct Vitest invocation completed the full component suite. Playwright first could not find Chromium in its sandbox cache; the installed browser cache resolved that lookup, but sandbox runs still stalled without a final summary. After explicit approval, the same Chromium suite completed outside the sandbox. No test configuration, timeout threshold or application code was changed to obtain that result. All verification sessions have ended.

References: `docs/PLAN/11-TESTING.md` component/E2E layers, and `docs/UI-UX/07-COMPONENT-SPECIFICATION.md`, `09-INTERACTION-DESIGN.md`, `13-ACCESSIBILITY.md`, `14-EMPTY-LOADING-ERROR-STATES.md`, `15-FORM-UX.md`, and `19-FRONTEND-IMPLEMENTATION-CHAIN.md`.

PF-16/17/19 remain WIP. Live API and manual assistive-technology acceptance remain open. No backend, API contract, authorization policy, reference specification, commit or deployment changed. These corrections implement the local console lifecycle specifications; no upstream protocol decision required copying ZITADEL behavior. The installed graph CLI failed to load saved runtime settings, and no graph MCP tool was exposed, so discovery used bounded local reads.
