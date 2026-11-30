# PF-17 — Organization policy rejection lifecycle

References: `docs/UI-UX/15-FORM-UX.md` § Validation Timing and Error Presentation,
`docs/UI-UX/09-INTERACTION-DESIGN.md` § Error Recovery, and the component layer of
`docs/PLAN/11-TESTING.md`.

| Chain step | Implementation |
|---|---|
| Design | A server field rejection remains attached to the rejected value until the administrator changes that field or explicitly retries. |
| Component | `PoliciesPage` records submitted settings and mapped server field errors in a mounted ref. Its custom blur handler compares the current field value with the rejected value. |
| State | Unchanged blur retains server feedback; changed blur applies local validation. New submissions, successful saves and discard clear the prior rejection snapshot. Other fields retain their independent errors. |
| Interaction | Numbers, boolean controls and the sign-in method group use the same rule. Explicit Save can retry an unchanged server-rejected value; changing unrelated fields does not clear its error. |
| API | Existing organization PATCH and `details[].field` mapping are reused. No server validation, authorization or contract changes. |
| Accessibility | Unchanged blur preserves `aria-invalid` and the field's accessible error description; changed fields update on blur. Existing first-invalid focus behavior is retained. |
| Test | `policies.lifecycle.test.tsx` exercises fetch-backed rejection, unchanged blur on three field types, correction on blur, independent errors and successful retry. The regression failed before the fix. |

Component verification does not establish live API acceptance or manual screen-reader sign-off.
