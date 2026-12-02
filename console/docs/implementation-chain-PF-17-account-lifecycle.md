# PF-16/17 — Account identity and password draft lifecycle

References: `docs/UI-UX/09-INTERACTION-DESIGN.md` § Error Recovery,
`docs/UI-UX/13-ACCESSIBILITY.md`, `docs/UI-UX/14-EMPTY-LOADING-ERROR-STATES.md`,
and `docs/UI-UX/15-FORM-UX.md`.

| Chain step | Implementation |
|---|---|
| Design | Personal profile data and password drafts belong to the current identity and organization context. |
| Component | `AccountPage` scopes its profile query by organization and subject; the password form is keyed by context, subject and profile identity. |
| State | Context or subject changes unmount the old password form, clearing memory-only credentials, validation and success state. Same-scope refresh failures retain the current draft. |
| Interaction | A cached destination context still receives a fresh password form; completion of an old save cannot affect its successor. |
| API dependency | Existing `GET /v1/me` and `POST /v1/me/password`; no backend, authorization or request-shape changes. |
| Loading | Profile requests wait for current claims even if an organization was already selected. Existing loading feedback remains in place. |
| Error | Existing server field mapping and same-identity retry behavior remain; a stale submission cannot publish feedback in the next identity's form. |
| Empty | Not applicable: `/v1/me` represents one profile rather than a collection. |
| Permission | Existing denial handling continues to suppress cached profile information and password controls. Query keys prevent a new subject from receiving the previous subject's cached profile. |
| Responsive | Existing single-column account layout and mobile exemption remain unchanged. |
| Accessibility | Existing labeled password controls, error focus and status announcements remain; discarded identity feedback is no longer announced for the next identity. |
| Test | `account.lifecycle.test.tsx` covers restoration with an existing organization, same-organization subject changes, cached organization switches, and delayed password-save success. Tests use the real generated API client with fetch responses; identity context and unrelated security sections are isolated. |

Validation: all four lifecycle regressions failed against the original implementation.
After the change, all four pass. The existing account state and account form suites
also pass (15 tests). These are component regressions; live API and manual
assistive-technology acceptance remain open. No ZITADEL-specific protocol behavior
was introduced in this local frontend lifecycle correction.
