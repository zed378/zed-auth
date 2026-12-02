# PF-52: console bundle budget (first slice)

Implements PF-52 step 1's console size gate from
`TASKS/PHASE-F-FRONTEND-IMPLEMENTATION.md`. Routes were already lazy-loaded.
No dependencies or route behavior changed.

Run from `console/`: `npm run build` then `npm run check:bundle`.
The checker exits 1 for an exceeded budget, missing build/manifest, missing
budgeted source path, missing manifest dependency, or missing emitted JS file.
It prints source, measured gzip bytes, budget bytes, and pass/failure status.
Optional positional arguments select a build directory and budget JSON for fixtures.

Vite emits `dist/.vite/manifest.json`. The entry budget counts the entry JS
and its transitive static imports, once per emitted file. Each route budget
counts its JS and transitive static imports minus the entry graph already
downloaded. Shared route-only files count on each route that needs them.
Dynamic imports, CSS, HTML, source maps, and assets are outside these JS budgets.
Explicit source paths in `scripts/bundle-budgets.json` survive chunk hash changes;
renaming or removing a budgeted page fails until deliberately reconciled.
A lazy page under `src/pages/` without a budget also fails.
CI runs `npm run check:bundle` after the console build.

## Baseline

Measured locally on 2026-12-02 with `npm run build`, Node v26.10.0,
Vite 8.2.2, and `node:zlib`'s default gzip settings. Limits are
`ceil(measured bytes * 1.15)` (15% headroom); the checker never rewrites them.
To rebaseline, review the build changes, measure again, and deliberately edit
the JSON and this table. Do not automatically raise limits on failure.

| JS graph | Measured gzip bytes | Budget bytes |
| --- | ---: | ---: |
| Entry + static imports | 113501 | 130527 |
| CallbackPage | 696 | 801 |
| SilentCallbackPage | 325 | 374 |
| OverviewPage | 2412 | 2774 |
| ApplicationsPage | 7999 | 9199 |
| AuditLogPage | 2255 | 2594 |
| AuthorizationsPage | 5302 | 6098 |
| GrantedProjectsPage | 5317 | 6115 |
| PlaceholderPage | 470 | 541 |
| PoliciesPage | 5684 | 6537 |
| ProjectGrantsPage | 6673 | 7674 |
| ProjectsPage | 3295 | 3790 |
| RolesPage | 5138 | 5909 |
| UserDetailPage | 5530 | 6360 |
| UsersPage | 5251 | 6039 |

## Fixture tests and failure sensitivity

`npm run test -- scripts/check-bundle-budget.test.mjs` runs the real CLI
against temporary directories; `npm run test` also discovers this suite.

- Exact-limit success asserts exit 0 and the report: double-counting shared
  imports, including dynamic imports, or rejecting equality makes it fail.
- Entry overflow lowers the entry graph limit by one byte: omitting the
  entry or its transitive static imports makes the expected exit 1 fail.
- Route overflow lowers its additional graph limit by one byte: omitting
  route code or its additional dependency makes the expected failure fail.
- Renamed route moves a manifest key: silently skipping an absent budgeted
  source makes the expected exit 1 and MISSING row fail.
- Absent build deletes the fixture directory: treating no output as success
  makes the expected exit 1 fail.
- Absent static file deletes a transitive dependency: ignoring missing
  emitted files makes the expected exit 1 fail.

## Still open in PF-52

CI wiring belongs to the integrator; this slice supplies an executable gate.
Large datasets and virtualization, query staleness tuning, loading layout shift,
OIDC redirect timing, public-site budgets, and representative real-device/tablet
measurements are not implemented or measured here. This byte budget does not
prove the Users route avoids a future dynamically imported Rego editor; that
dependency isolation needs a separate check when applicable.
