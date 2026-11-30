# PF-19 — Authorization search and access focus

References: `docs/UI-UX/09-INTERACTION-DESIGN.md` keyboard/focus rules, `docs/UI-UX/13-ACCESSIBILITY.md` keyboard navigation and screen reader support, and PF-19.

| Chain step | Implementation |
|---|---|
| Design | Choosing a user replaces the search results with their access. Focus follows that change, and returning to search restores the search field. |
| Component | `AuthorizationsPage` retains a reference to the search input. `UserAccessPanel` keeps its named section mounted around loading, failure and loaded grant states. |
| Interaction | Enter on a result focuses the access region once. Tab reaches the profile link and access controls, or the retry action after failure. Find someone else returns focus to search. |
| Accessibility | The access region names the selected email, accepts programmatic focus with `tabIndex=-1`, and uses the existing accent focus outline. Query completion does not reset focus. |
| Test | `authorizations.keyboard.test.tsx` covers delayed successful and failed grant responses, keyboard selection, focus retention, return to search and GET-only requests. |

Component evidence does not establish manual screen reader or live API acceptance. No API, authorization rule or grant mutation changed.
