# PF-17 — Account password form

References: `docs/UI-UX/15-FORM-UX.md`, `docs/UI-UX/14-EMPTY-LOADING-ERROR-STATES.md`,
`docs/UI-UX/09-INTERACTION-DESIGN.md`, `docs/UI-UX/11-MICRO-INTERACTIONS.md`,
`docs/UI-UX/13-ACCESSIBILITY.md`, and `docs/PLAN/05-API-CONTRACT.md`
Standard Error Format.

| Step | Implementation |
|---|---|
| Design | Retain the existing single-column account page, password requirements and password inputs. |
| Component | `PasswordForm` uses shared `FormSystem`, `useExplicitForm` and `FormSummary`. |
| Interaction | Validate required fields and confirmation on blur; submit validates all fields and reads browser-filled DOM values. Invalid submissions remain possible so the form can explain and focus the error. Password-policy enforcement remains server-side. |
| API dependency | Existing `POST /v1/me/password` receives only current and new passwords; confirmation stays local. Standard `details[].field` values map to named inputs. No backend or API change. |
| Loading | Save locks inputs and submission; the shared hook prevents duplicate saves. |
| Error | API errors focus the first affected field after unlocking controls and announce a summary. Network/server failures keep entered values for explicit retry. |
| Recovery | Passwords remain only in the mounted form's memory. They are never persisted to local/session storage; success clears all three inputs and unmounting discards them. |
| Accessibility | Existing labels and password autocomplete stay connected. Field errors use descriptions and alerts; the shared live summary explains invalid submissions. |
| Responsive | Existing page width, single-column layout and token classes remain unchanged. |
| Test | `account.test.tsx` covers blur timing, submit focus/summary, mapped API errors, DOM autofill, network retry, success clearing, storage exclusion and remount clearing; existing profile and axe checks remain. |

PF-17 remains WIP for other forms and live/manual acceptance. These fetch-backed
component checks do not replace real-service or manual screen-reader acceptance.
