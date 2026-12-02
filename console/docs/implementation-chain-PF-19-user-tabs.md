# PF-19 — User detail keyboard tabs

References: `docs/UI-UX/09-INTERACTION-DESIGN.md` § Keyboard & Focus Behavior,
`docs/UI-UX/13-ACCESSIBILITY.md` § Keyboard Navigation, and
`docs/UI-UX/17-UX-ACCEPTANCE-CRITERIA.md` § Per-Screen Checklist.

| Chain step | Implementation |
|---|---|
| Design | All four user detail tabs are operable with the keyboard. |
| Component | Existing `UserDetailPage` tablist, matching the navigation convention in `Supporting.Tabs`. |
| State | Only the selected tab has `tabIndex=0`; other tabs remain reachable with navigation keys. |
| Interaction | Left/right arrows wrap across tabs; Home/End select the first/last tab. Selection and keyboard focus move together. Ordinary Tab and Shift+Tab retain browser navigation. |
| API | Existing read queries for the selected panel; no mutation is triggered by navigation. |
| Loading | Existing selected-panel loading behavior is retained. |
| Error | Existing panel error handling is retained. |
| Empty | Existing panel empty states are retained. |
| Permission | Existing server authorization remains authoritative. |
| Responsive | Existing layout and spacing are retained. |
| Accessibility | Explicit accent focus outline; tab selection, roving tab stop and panel label/control associations stay aligned. |
| Test | `userdetail.keyboard.test.tsx` exercises every tab, both wrap boundaries, Home/End, a deep-linked initial selection and keyboard entry/exit. Recorded fetch methods assert navigation only makes GET requests. |

PF-19 remains WIP pending broader adoption and manual assistive-technology acceptance.
