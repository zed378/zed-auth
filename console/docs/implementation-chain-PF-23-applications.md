# PF-23: Application secret rotation and redirect editing

Date: 2026-11-30. This continuation implements the existing PF-23 rotation step; the full task remains subject to live API/browser and manual accessibility acceptance.

References: `TASKS/PHASE-F-FRONTEND-IMPLEMENTATION.md` PF-23; `docs/UI-UX/08-PAGE-SPECIFICATIONS.md` Applications tab; `docs/UI-UX/11-MICRO-INTERACTIONS.md` Copy-to-Clipboard; `docs/UI-UX/15-FORM-UX.md`; `docs/PLAN/09-SECURITY.md`.

| Chain step | Implementation |
|---|---|
| Design | Existing applications table adds credential rotation for web/API applications that have a secret. |
| Component | Existing `Button`, `ConfirmDialog` and `ClientSecretModal` handle action, consequence confirmation and one-time reveal. |
| State | Selected application and issued credential live in the organization/project scope. The mutation returns no credential, so its cached result cannot retain the secret. |
| Interaction | Rotation requires confirmation explaining the 24-hour overlap and updating every consumer deployment. The protected reveal requires storage acknowledgement before dismissal. |
| API dependency | Existing POST `/v1/organizations/{org_id}/projects/{project_id}/applications/{application_id}/rotate-secret`, with explicit `overlap_hours=24`; implementation evidence is `backend/internal/application/handler.go` `RotateApplicationSecret` and `openapi/openapi.yaml` `rotateApplicationSecret`. No contract/backend change. |
| Loading | Confirmation disables Cancel, duplicate action and Escape dismissal while the request is pending. |
| Error | Failed mutation retains confirmation with actionable generic retry copy, suppressing raw server diagnostics. A failed list invalidation cannot discard a committed secret. |
| Empty | No credential action for public clients or SAML applications. Existing application-list empty states remain in place. |
| Permission | Existing organization administration check gates the action, independently of backend authorization. Losing the owning dialog/scope prevents a late response from revealing its secret. |
| Responsive | Existing token classes and native table/dialog responsive behavior are reused; no new layout primitives. |
| Accessibility | Named action and confirmation, plain-language consequences, announced failure, and existing modal focus/dismissal behavior. Manual assistive-technology acceptance remains outstanding. |
| Test | `applications.rotation.test.tsx`: overlap confirmation and URL, protected one-time reveal, no plaintext mutation result, confidential-only action, administrator-only action, successful issuance despite invalidation rejection, failure/retry without raw diagnostics, pending dismissal lock, and isolation of late issuance after project navigation. |

Validation: the initial four regression cases failed before implementation because the rotation action was absent. Focused Applications/SAML suites, lint and TypeScript checks are reported to the integrating agent. No claim is made about service-backed E2E or browser visual acceptance in this continuation.

## Redirect editor continuation

The applications table now offers an organization-administrator-only redirect editor for OIDC application types, alongside the existing rotation action. It edits both callback and post-logout redirect lists through the existing PATCH `/v1/organizations/{org_id}/projects/{project_id}/applications/{application_id}`. Backend evidence: `backend/internal/application/handler.go` `UpdateApplication` replaces explicitly supplied lists, preserves omitted fields and invokes the client service validation; `backend/internal/application/application_integration_test.go` covers invalid redirect registration on create and update. No backend or contract was changed.

The editor reuses `Modal`, `TextAreaField`, `FormSystem`, and `useExplicitForm`. Initial values come from the selected application; one URI per line becomes trimmed nonempty array entries. Explicit Save is the only persistence point. Undo changes restores both original lists before saving, including removals. Empty post-logout input sends an explicit empty array. Only the two URI fields are patched, preserving grant types, names, and unrelated settings.

Pending saves disable fields, cancel, undo, duplicate submit, and Escape dismissal. Validation failures remain authoritative from the backend and retain the draft for correction. The existing backend reports invalid registrations under `application`, so these errors appear in the announced form summary rather than as a URI-specific field error. The editor unmounts on organization/project scope changes or permission loss. Existing table/loading/error/empty behavior and responsive modal styles are reused.

`applications.redirects.test.tsx` covers initial values, trimming and exact PATCH scope, clearing post-logout redirects, undo without submitting, rejected wildcard drafts using the backend's actual `application` error key, corrected retry, SAML exclusion, administrator permission gating, and draft isolation after project navigation. Three positive editor cases were observed failing before implementation because the action did not exist. Integration review also caught Undo submitting the form; an explicit button type fixes it.

Remaining PF-23 scope includes client/server shared redirect validation with blur checks, the specified per-item multi-value control and inline removal undo, and outstanding live/manual acceptance. This continuation provides whole-list undo using the existing form primitives. Emergency zero-overlap rotation remains available through the API; this UI adds the documented default-overlap path only.
