# PF-19 dialog dismissal lifecycle

References: `docs/UI-UX/07-COMPONENT-SPECIFICATION.md` Modal / Side Panel; `docs/UI-UX/09-INTERACTION-DESIGN.md` Keyboard & Focus; `docs/UI-UX/13-ACCESSIBILITY.md` Keyboard Navigation; `docs/UI-UX/19-FRONTEND-IMPLEMENTATION-CHAIN.md`.

| Step | Implementation |
|---|---|
| Design | Preserve the existing modal, panel and confirmation appearance. |
| Component | Shared `useDialog`, used by Modal, SidePanel and ConfirmDialog. |
| State | An open dialog retains its focus and stack registration when dismissal policy changes. |
| Interaction | Escape reads the current dismissal policy; pending actions block dismissal, and completion can permit it again. |
| API dependency | None; callers supply action and pending state. |
| Loading | Changing a pending flag does not reopen the dialog or move focus from a still-mounted control. |
| Error | Callers retain their existing errors and recovery actions; failure can restore dismissal without resetting focus. |
| Empty | Closed dialogs render no overlay and release their registration. |
| Permission | No change to route, API or authorization checks. |
| Responsive | Existing modal geometry and panel takeover behavior remain unchanged. |
| Accessibility | Only the top dialog owns Escape and focus containment, even if a lower dialog changes dismissal policy. Closing restores the original connected trigger. |
| Test | Two behavioral regressions exercise focus retention, live Escape policy, trigger restoration and nested ownership. Both fail before the hook correction. Existing dialog and confirmation tests remain applicable. |

This is a bounded PF-19 foundation correction. Manual keyboard and assistive-technology acceptance of complete page flows remains open.
