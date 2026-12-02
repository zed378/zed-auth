# PF-17 — Async save and draft reset lifecycle

References: `docs/UI-UX/09-INTERACTION-DESIGN.md` § Error Recovery,
`docs/UI-UX/13-ACCESSIBILITY.md` § Asynchronous Feedback, and
`docs/UI-UX/15-FORM-UX.md` § Error Presentation.

| Chain step | Implementation |
|---|---|
| Design | A caller reset makes the form a fresh draft. A delayed response for the submitted draft must not restore an error or success message onto it. |
| Component | `useExplicitForm` tracks caller resets during an in-flight save using its existing reset lifecycle flag. |
| State | Existing entries, secrets and validation data remain in component memory only; no persistence or copied secret snapshot was added. |
| Interaction | If the caller resets before a pending save rejects, the rejection is ignored for the fresh draft. The `finally` path still releases the saving state. |
| API | No request shape, server validation, or authorization behavior changes. |
| Accessibility | A stale field error cannot reappear or pull attention into a deliberately cleared form. |
| Test | `FormSystem.lifecycle.test.tsx` delays a fetch-like rejection until after reset and asserts the new draft stays clear. The test failed before the guard and passes after it. |

Validation: the lifecycle regression and existing `FormSystem.test.tsx` pass (14 tests, 2 files) with one Vitest worker. This is component-level coverage only; callers still own disabling dismissal during writes where required.
