# PF-17 — Delegated role assignment form

References: `docs/UI-UX/15-FORM-UX.md` (validation and error presentation),
`docs/UI-UX/13-ACCESSIBILITY.md` (keyboard and screen-reader support),
`docs/UI-UX/09-INTERACTION-DESIGN.md` (error recovery), and
`docs/PLAN/05-API-CONTRACT.md` (standard error format). This continues the
existing P4-06 assignment capability without changing authorization or the API.

| Step | Implementation |
|---|---|
| Design | Existing Person selector and delegated role checkboxes retain their layout and explicit Assign roles action. |
| Component | `GrantPanel` in `GrantedProjectsPage.tsx` uses shared `FormSystem`, `useExplicitForm`, and `FormSummary`; role selection follows the existing Project Grant checkbox adapter. |
| State | Person and checked roles remain in mounted memory after rejection; success clears both. Assignment submission disables the controls and Cancel; panel dismissal waits for the pending write. |
| Interaction | Validation runs on blur and native submit. Submit validates untouched fields and reads the Person selector from the DOM. Duplicate submissions are suppressed. |
| API Dependency | Existing `POST /v1/organizations/{org_id}/project-grants/{grant_id}/user-grants`; body remains `user_id` and all selected `role_keys`. Successful writes invalidate the existing delegated-grant query set. |
| Loading | Existing PF-16 assignment/member boundaries remain; submission is unavailable until both collections have loaded. |
| Error | `details[].field` maps `user_id` and `role_keys` to their controls, following the existing backend field names. Unmapped/server/network errors use the shared announced summary. Rejection preserves the draft for retry. |
| Empty | Existing assignment-empty copy and member directory behavior remain. At least one role and a person are required before assignment. |
| Permission | Existing query-denial boundaries hide the form and cached sensitive contents; ended grants expose no assignment form. Server-side subset and membership enforcement are unchanged. |
| Responsive | Existing fluid panel, wrapping labels and shared button tokens remain. |
| Accessibility | Field errors have associated descriptions; the summary is polite and atomic. Invalid submit focuses Person first, then the first role checkbox when only Roles is invalid. Role-group errors describe the fieldset. |
| Test | `grantedprojects.forms.test.tsx` exercises fetch-backed API mapping, exact multi-role payload, validation/focus, draft retention, duplicate-write suppression and pending dismissal. Existing Granted Projects and panel state suites guard delegation and cached-denial behavior. Live-service and manual assistive-technology acceptance remain open. |

PF-17 remains WIP pending remaining form adoption and live/manual acceptance.
