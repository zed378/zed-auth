# PF-19 — User detail tab URL and panel lifecycle

References: `docs/UI-UX/13-ACCESSIBILITY.md`, `docs/UI-UX/09-INTERACTION-DESIGN.md`, and the PF-19 task card.

| Chain step | Implementation |
|---|---|
| Design | Keep the selected tab addressable so returning from re-authentication or browser history restores the same user-detail context. Each tab's controlled panel remains a stable ARIA target. |
| Component | `UserDetailPage` derives its active tab from the router's `tab` query parameter and keeps sibling query parameters intact when selection changes. Inactive panel shells remain mounted with `hidden`; their data-backed contents mount only while selected. |
| Interaction | Pointer and existing arrow/Home/End keyboard selection update the query string without resetting scroll. Browser Back restores the preceding tab. |
| Accessibility | Every `aria-controls` resolves to a panel whose `aria-labelledby` points back to that tab. Inactive panels stay hidden from the accessibility tree. |
| Test | `userdetail.a11y.lifecycle.test.tsx` verifies query preservation, history restoration, and all tab/panel references; `userdetail.keyboard.test.tsx` covers roving focus and keyboard navigation. The fixtures assert tab changes issue only GET requests. |

The focused tests pass: four tests across both files. This is component-level evidence only; manual screen-reader and browser assistive-technology acceptance remains pending.
