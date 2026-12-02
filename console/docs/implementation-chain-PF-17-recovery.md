# PF-17 — Preserve server field errors during recovery

References: `docs/UI-UX/15-FORM-UX.md` (Validation Timing and Error Presentation),
`docs/UI-UX/11-MICRO-INTERACTIONS.md` (Inline Validation Timing),
`docs/UI-UX/13-ACCESSIBILITY.md` (Keyboard Navigation and Screen Reader Support),
`docs/UI-UX/09-INTERACTION-DESIGN.md` (Error Recovery), and
`docs/PLAN/05-API-CONTRACT.md` (Standard Error Format).

| Step | Implementation |
|---|---|
| Design | A field rejected by the API keeps its error when the user leaves it unchanged. |
| Component | `useExplicitForm` tracks rejected field names without retaining extra copies of entered values. |
| State | Server rejections survive unchanged blur; an edit followed by blur runs local validation, while explicit submission and reset clear the prior rejection markers. |
| Interaction | Typing does not validate or remove displayed errors. Blur never moves focus. An explicit retry can submit the same value again. |
| API Dependency | Existing `error.details[].field` mappings and endpoint contracts are unchanged. |
| Loading | Existing pending-save disabling and duplicate-submission guard remain in place. |
| Error | Previously, tabbing out of the automatically focused rejected field removed its error because its locally valid format passed. The server rejection now remains visible and in the summary. |
| Empty | The field summary clears after correcting the last rejected field, unless independent form feedback remains. |
| Permission | No request, authorization policy, or permission behavior changes. |
| Responsive | Existing field and summary markup, geometry, and tokens are unchanged. |
| Accessibility | Rejected fields keep their accessible descriptions and live-summary entry on unchanged blur; correction retains the user's next focus target. |
| Test | Regression coverage exercises unchanged blur, correction by typing, correction through DOM autofill without a change event, retained sibling input, no extra save on blur, and successful explicit retry of an unchanged rejected value. |

Validation: the unchanged-blur regression failed before the fix because the field
lost its accessible error description. The focused FormSystem suite passes all
13 tests with `rtk npx vitest run --maxWorkers=1 src/components/FormSystem.test.tsx`.
Parent integration owns the broader console checks. These are component tests
using API-error fixtures; live API and manual screen-reader acceptance remain
open, and PF-17 remains WIP.
