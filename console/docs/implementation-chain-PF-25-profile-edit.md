# PF-25 — user profile editing

Date: 2026-11-30. References: `docs/UI-UX/08-PAGE-SPECIFICATIONS.md` (User detail — Profile tab), `docs/UI-UX/15-FORM-UX.md`, and `docs/PLAN/05-API-CONTRACT.md`.

| Step | Implementation |
|---|---|
| Design | Keep the profile read view and expose an explicit-save edit form to organization administrators. |
| Component | `ProfileTab` switches between its read-only summary and `ProfileEditor`; the form uses the shared explicit-save form system. |
| State | Draft values stay local until save. On success the returned profile updates the detail cache, the users list is invalidated, and an announcement confirms the save. Cancel restores focus to Edit profile. |
| Interaction | Email, username, and display name are validated and trimmed before submission. Empty optional username and display name values are sent as null. |
| API dependency | Uses generated `PATCH /v1/organizations/{org_id}/users/{user_id}` and the existing generated user read; no API contract change. |
| Permission | Editing stays gated by the existing `ORG_ADMIN`, `ORG_OWNER`, or `INSTANCE_OWNER` check, and is absent for permission-denied and deactivated accounts. The backend enforces authorization independently. |
| Error | Server field details map to the corresponding field, focus moves to the rejected field, and the submitted draft remains available for correction. |
| Accessibility | Every field has a visible label and validation association; save feedback is announced, and cancel restores the invoking control. Existing URL-backed tabs and history behavior remain. |
| Test | `userdetail.profile.test.tsx` covers explicit save, trimmed request data, updated profile/cache, server field rejection, retained input, and focus restoration. `e2e/userdetail.spec.ts` covers the API round-trip and tab history for a real seeded user. |

Component tests pass (2 tests). The browser E2E test was added but requires the configured live E2E service and credentials to execute. PF-25 remains WIP pending that run and broader acceptance.
