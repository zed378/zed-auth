# PF-17 — Validation summary recovery

References: `docs/UI-UX/15-FORM-UX.md` (Validation Timing and Error Presentation),
`docs/UI-UX/13-ACCESSIBILITY.md` (Screen Reader Support), and
`docs/UI-UX/09-INTERACTION-DESIGN.md` (Error Recovery).

| Step | Implementation |
|---|---|
| Design | A submitted validation summary describes the errors still present after blur validation. |
| Component | `useExplicitForm` derives the named-field summary from current errors and retains form-level feedback separately. |
| State | The field summary appears after submit or explicit validation, updates when a field is blurred, and clears once its last error is corrected. |
| Interaction | Typing does not validate. Blur validates its field without moving focus; failed submit still focuses the first invalid control. |
| API dependency | Existing `error.details[].field` mapping is retained. Unmapped server issues remain visible after mapped-field corrections. |
| Loading | Existing save and duplicate-submission handling is unchanged. |
| Error | Previously, correcting all fields could leave the live summary naming errors that had disappeared. The summary now follows the displayed errors. |
| Empty | Once all mapped errors are corrected, the summary is empty unless independent form-level feedback remains. |
| Permission | No authorization behavior or API contract changes. |
| Responsive | Existing summary markup and layout classes are unchanged. |
| Accessibility | The existing polite live region reports the current field count; blur preserves the user's next focus target. |
| Test | Two regressions first failed against the original implementation, then passed: corrected counts and clear state without focus theft; mixed mapped/unmapped server feedback surviving correction. |

Validation: `npx vitest run --maxWorkers=1 src/components/FormSystem.test.tsx`
passes all 10 tests. Parent integration verifies broader console consumers.
This is component evidence using server-error fixtures, not a live API or manual
screen-reader acceptance result. PF-17 remains WIP pending its wider acceptance.
