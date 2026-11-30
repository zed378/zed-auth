# PF-16/19 — Organization switcher recovery and focus

References: `docs/UI-UX/14-EMPTY-LOADING-ERROR-STATES.md`,
`docs/UI-UX/09-INTERACTION-DESIGN.md` (Error Recovery and Keyboard & Focus),
`docs/UI-UX/13-ACCESSIBILITY.md`, and `P2-13`.

| Chain step | Implementation |
|---|---|
| State | A failed `GET /v1/me/organizations` keeps the active-organization label and adds an inline error with a retry. It does not invent an empty organization list. |
| Retry | The action refetches only the administered-organization query; it does not reload the page or alter the active URL context. |
| Focus | Opening the choices moves focus to the filter. Escape returns focus to the trigger. Choosing an organization also returns focus after the cache clear and query refresh recreate the trigger. Click-away does not steal focus from the destination. |
| Tests | `OrgSwitcher.states.test.tsx` exercises list failure then successful retry, Escape focus return, and focus return after switching. Existing `orgswitcher.test.tsx` continues to cover the server-provided choices, URL scope and cache clearing. |

No API, backend authorization, or permission behavior changes. The retry reports an unavailable choice list; it does not claim whether the active organization is authorized. Validation: focused switcher suites pass 16/16 tests across two files with one Vitest worker. Browser, live API, and manual assistive-technology acceptance remain unverified.
