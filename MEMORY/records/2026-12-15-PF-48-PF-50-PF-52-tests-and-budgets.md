# PF-48, PF-50, PF-52: untested pages, accessibility in the browser, site budget

Date: 2026-12-15. Commits: `5f34d32` (PF-48), `85d0a10` (PF-50) and the PF-52 commit. All three stay WIP. Not deployed.

## PF-50

`console/e2e/accessibility.spec.ts` runs axe in Chromium on every route in the permission table, the account and not-found pages, and the hosted login, failed login, forgotten password and logout pages, at 1440 and 768 px. No violation and no excluded rule. A modal, a panel and a typed confirmation pass by keyboard alone.

Open: the manual audit against `docs/UI-UX/17`, screen readers, and the screens under organization branding.

## PF-48

Tests for five pages and one editor that had none or few, and a contract test that fails when the console calls something `openapi.yaml` does not declare.

Fixed: the redirect URI editor left Undo active during a save, so an undone removal looked restored but was not sent.

Open: a disabled button without a reason only logs a warning. The card asks for a failing test.

## PF-52

- The public site check weighs six pages and fails on growth over 10%. **The plan's stricter bar is not met**: the landing page is about 440 kB compressed and the console about 140 kB of script. The largest parts are one 193 kB stylesheet, which every page loads, and the 170 kB Docusaurus script.
- Four lists are tested at 100 rows, with a bounded page size and no refetch of earlier pages.
- Fixed: the loading tables of Roles, Audit Log, Project Grants and Granted Projects lacked the actions column.

Open: layout shift in a browser, the sign-in round trip, and a mid-range device.
