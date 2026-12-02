# Implementation chain — PF-27

`docs/UI-UX/19-FRONTEND-IMPLEMENTATION-CHAIN.md`, run for Organization Settings (`/settings`).

"Not applicable" is an acceptable answer; silence is not.

---

## Screen: Organization Settings

| Step | Answer |
|---|---|
| **Design** | `docs/UI-UX/08` § Organization Settings, scoped strictly to what `openapi/openapi.yaml` supports (`GET`/`PATCH /v1/organizations/{org_id}`): read-only organization ID and status, editable display name and tenant-resolution domain, and explicit unavailable notices for domain verification and branding (logo + accent colour). |
| **Component** | Reuses `Badge`, `Button`, `TextField`, `FormSystem`, `FormSummary`, `CopyButton`, `InlineSuccess`, `ErrorState`, `LoadingRegion`, and `Skeleton`. Contrast checking and non-overridable reserved tokens (`--color-danger`, `--color-warning`, `--color-success`) stay in `console/src/branding/branding.ts`. |
| **State** | Loading, empty (no selected org; no domain configured), loaded, editing, invalid per field, unchanged (Save disabled with `disabledReason`), saving, save error (validation mapped to field, conflict/permission/network preserving draft), saved, refresh error preserving last-known data, and permission-denied hiding cached state. |
| **Interaction** | Explicit Save (`FormSystem pattern="explicit"`). Edits remain local until `Save settings` is submitted; `Discard changes` resets to server state. Clearing `domain` and saving sends `domain: null` to release it. No fake save buttons or file/colour inputs exist for unsupported API features. |
| **API Dependency** | `GET /v1/organizations/{org_id}` (`getOrganization`) and `PATCH /v1/organizations/{org_id}` (`updateOrganization`) with `{ name, domain }`. Blocked by missing API: logo upload endpoint/field, branding/accent-colour endpoint/field (`additionalProperties: false`), and domain ownership verification status/token/verify endpoints. |
| **Loading** | Single `Skeleton` inside `LoadingRegion` matching the form card height. |
| **Error** | `ErrorState` distinguishes `permission` (no retry), `network`, and `server`. Save failures keep user input intact, map `details` to `name` or `domain`, focus the first invalid field, and announce via `FormSummary` / field `role="alert"`. |
| **Empty** | `orgId === null` renders an explicit "No organization selected" state; `domain === null` renders a `Not configured` badge and factual copy explaining how to register one. |
| **Permission** | Route `/settings` is guarded to `ORG_OWNER` and `INSTANCE_OWNER` (`RequireAuth` + `hasRole` check), matching `PATCH /v1/organizations/{org_id}`. The API enforces independently regardless (`403` handled cleanly on both read and write). |
| **Responsive** | `max-w-2xl` on all sections and forms, `max-w-prose` on explanatory copy, 1-to-2 column `dl` summary at `tablet:` breakpoint. |
| **Accessibility** | Single `h1`, named `section` regions, real `fieldset`/`legend`, `TextField` `aria-invalid` + `aria-describedby` replacing helper text with errors, `disabledReason` on disabled buttons, `CopyButton` status region, `InlineSuccess` `role="status"`, and `axe-core` verification in `organizationSettings.test.tsx`. |
| **Test** | `console/src/pages/organizationSettings.test.tsx`, `console/src/branding/branding.test.ts`, `console/src/app/RequireAuth.test.tsx`, and `console/src/app/shell/AppShell.test.tsx`. |
