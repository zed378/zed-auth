# PF-18 admin skip-link boundary

Status: focused keyboard-navigation correction complete; PF-18 remains WIP and
full responsive acceptance remains open.

References: `docs/UI-UX/12-RESPONSIVE-BEHAVIOR.md` Testing and Grid System;
`docs/UI-UX/16-MOBILE-UX.md` mobile scope; `docs/UI-UX/13-ACCESSIBILITY.md`
Keyboard Navigation; the component layer in `docs/PLAN/11-TESTING.md`.

| Step | Implementation |
|---|---|
| Design | Keep the existing 768px admin boundary and larger-screen explanation. |
| Component | `AppShell` places `SkipLink` inside `UnsupportedWidth` beside its admin content. |
| State | The existing CSS guard hides the skip link and its target together below tablet width. |
| Interaction | Supported widths retain the skip link as the first link; unsupported widths no longer offer a link to hidden admin content. |
| API Dependency | None. |
| Loading | Existing shell and page loading behavior is retained. |
| Error | The unsupported-width explanation remains outside the hidden admin subtree. |
| Empty | Page empty states remain inside the admin boundary. |
| Permission | No authorization decision changes. |
| Responsive | Existing 4/8/12/12-column grid and 768/1024/1440px breakpoints are unchanged. |
| Accessibility | Skip link and target share the same display boundary; `AccountShell` retains its independent mobile skip link and main target. |
| Test | `UnsupportedWidth.test.tsx` checks shared guard ancestry, link target, first-link order, separate explanation, and the personal account exemption. |

The admin regression fails before the correction because the skip link is outside
the hidden subtree. These are structural component checks: JSDOM does not prove
computed CSS visibility, device usability, screen-reader behavior, or complete
PF-18 acceptance. Existing workbench viewport coverage is documented in
`implementation-chain-PF-18.md`; a fresh full responsive audit remains open.

The 768px boundary follows `docs/UI-UX/16`, which excludes admin screens below
tablet size. The roughly 600px sample in `docs/UI-UX/12` and the task is a required
testing width inside that unsupported range; this change introduces no new
breakpoint or reference-spec modification.

Validation on 2026-11-27: the focused command
`rtk npx vitest run --maxWorkers=1 src/app/shell/UnsupportedWidth.test.tsx src/app/shell/AppShell.test.tsx src/components/ResponsiveGrid.test.tsx`
passes 23 tests across three files. `git diff --check` passes. The integrating
session separately reports 14/14 Chromium workbench checks, including the grid
viewports and boundary fixture; those do not establish full shell or manual
assistive-technology acceptance.
