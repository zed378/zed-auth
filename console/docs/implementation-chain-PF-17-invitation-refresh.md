# PF-17 — Invitation success and list refresh recovery

References: `docs/UI-UX/09-INTERACTION-DESIGN.md` Error Recovery,
`docs/UI-UX/11-MICRO-INTERACTIONS.md`, `docs/UI-UX/13-ACCESSIBILITY.md`,
`docs/UI-UX/15-FORM-UX.md`, and `docs/PLAN/05-API-CONTRACT.md`
Standard Error Format. This is a narrow correction to the existing invite flow.

| Step | Implementation |
|---|---|
| Design | Existing two-step invitation panel and explicit confirmation stay in place. |
| Component | Existing `InvitePanel`, `FormSystem`, `useExplicitForm`, `FormReview` and `FormSummary`. |
| State | The invitation POST succeeding is distinct from the users-list refresh succeeding. A rejected refresh no longer escapes as an unhandled promise rejection. |
| Interaction | Successful submission closes and resets the invitation panel once; reopening starts a fresh draft. A failed refresh does not invite another POST. |
| API dependency | Existing generated POST for organization users and centralized users-query invalidation. No contract, authorization or backend change. |
| Loading | Existing pending submission and query behavior is unchanged. |
| Error | Actual invitation failures still map through the shared form system. List refresh failure is handled by the existing list-query error treatment, rather than being an unhandled save callback error. |
| Empty | Existing users empty and filtered-empty states are unchanged. |
| Permission | Existing invitation visibility and server authorization are unchanged. |
| Responsive | Existing SidePanel sizing and single-column form retain their current breakpoint behavior. |
| Accessibility | Existing labels, live summary, review step and confirmation checkbox are unchanged. |
| Test | `users.forms.test.tsx` rejects users-query invalidation after a successful POST, checks one write, panel closure, and a fresh draft on reopen. Existing tests cover invalid email, back-navigation retention, trimmed payloads and API field mapping. |

The regression fails before the fix with an unhandled `Refresh failed` rejection.
PF-17 remains WIP pending broader adoption and live/manual acceptance. Component
tests do not establish live API or screen-reader acceptance.
