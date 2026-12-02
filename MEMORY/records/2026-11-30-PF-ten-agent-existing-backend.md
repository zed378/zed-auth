# Phase F: existing-backend console and public documentation continuation

Date: 2026-11-30. Ten worker assignments ran in waves because the session supports the coordinator plus three active workers. Each assignment was limited to twenty turns. Workers shared disjoint file ownership; the starting tree was clean. Work is on `feat/PF-existing-backend-frontend-docs`; no commit, push or deployment is part of this continuation.

## Implemented changes

| Worker | Scope | Result and evidence |
|---|---|---|
| 1 | PF-22 Projects | Owner-only deletion calls the existing `deleteProject` operation after confirmation. Resource conflicts list every returned application/role blocker with recovery links. Component state resets per organization. Evidence: `backend/internal/project/handler.go` and project integration tests. |
| 2 | PF-23 Applications | Confidential clients can rotate their secret after confirming the explicit 24-hour overlap. Reuses the protected one-time reveal; no plaintext is returned into the mutation cache. Late responses cannot reveal credentials in another project. Evidence: `RotateApplicationSecret`, `openapi/openapi.yaml`, `MEMORY/specs/P1-18-applications.md`. |
| 3 | PF-30 Roles | An open deletion dialog uses current role/grant counts after refresh and disappears if its target disappears. Evidence: existing role collection `grant_count`, computed by `GrantCounts`. |
| 4 | PF-36/37 Delegation | Revocation follows the current holder count and typed-confirmation requirement. Receiving panels reflect externally-ended grants and isolate drafts per organization/grant. Evidence: project grant list and received-grant endpoints plus their integration tests. |
| 5 | PF-34 MFA | Network read and factor/recovery-code action failures are announced with recovery guidance; no success or changed factor/code state is claimed on failure. Evidence: existing self/member MFA API and `backend/internal/mfaapi/`. Sessions semantics did not change. |
| 6 | Public user guide | Added the existing user lifecycle: invite and delivery result, search/profile update, reset recovery, deactivate and reactivate. Explains that reset is not a fabricated resend endpoint, and an account without a password returns to `invited`. Evidence: user handlers and `TestReactivationReturnsAnInvitedUserToInvited`. |
| 7 | PF-31/32 Access | Native fetch connection failures receive request-local recovery for authorization users/grants/roles, organization policies and MFA impact while preserving drafts. No permission or policy decision changed. |
| 8 | P4-14 documentation | Corrected delegation revocation's cache-failure bound and live token/sign-in limits; documented full replacement via PATCH, conflict recovery, ended-assignment authority, and supported SAML ACS/attributes/certificates. Content guards expanded. |
| 9 | PF-13/29 Organization context | A refreshed directory containing fewer than two organizations closes the switcher popup; later expansion does not silently reopen it. Uses the existing `/v1/me/organizations` read. |
| 10 | PF-46 Console documentation | Updated the available console workflows, owner-only project deletion, rotation/reveal, user profile/security, policies and delegation. Explicitly says OIDC redirect editing uses the API, not a nonexistent console editor. Added and wired a content guard. |

Each console worker added or updated an implementation-chain document in `console/docs/`. The coordinator reviewed the combined diff, wired `check:console-docs`, refreshed `CLAIMS.md`, corrected the authorization-check guide's stale receiving-console sentence and UUID example, and updated Phase F tracking without marking parent tasks done.

## Verification checkpoint

Worker regressions were demonstrated failing before their respective fixes. Focused results reported by workers: Projects 13, Applications/SAML 40 plus the final six rotation tests, Roles 34, delegation 58, MFA/Sessions 41, access network regressions 5 and organization-switcher regressions 5. These overlap with the combined suite and are not added together as a distinct test count.

Console lint and production build including TypeScript pass. The approved Chromium workbench run exits successfully: 14/14 in 2.1 minutes. Initial sandbox runs lacked a successful final exit and are not counted as passes. The in-app browser connection failed before use with missing sandbox-policy metadata; the repository's existing Playwright workbench provided the browser regression evidence.

The public-site combined check passes token consistency, 28 contrast checks, cross-project code boundary, TypeScript, static build, Phase 4 and console content audits, claims and the internal-leak scan. Final documentation changes and complete console/backend verification are pending at this checkpoint.

The first full backend run reported 1753 passing, two failing and three skipped tests: both failures were documentation guards, not runtime changes. They exposed missing per-section Phase 4 labels in the expanded console guide and ambiguous `project grants` wording in the user-reactivation guide. The documents were corrected without changing the guards. Focused and full rerun results are recorded below when complete.

## Remaining acceptance and boundaries

- PF parent tasks remain WIP; live API E2E and manual assistive-technology/full-page acceptance are not claimed. No E2E credential configuration was available, and `.e2e.env` was absent.
- PF-23's OIDC redirect editor is still outstanding and is now accurately described as an API-only edit in the public guide.
- PF-30's built-in-role wording differs from the existing backend: rekey/delete are refused, but display-name/permission changes are permitted. This continuation does not silently impose a new policy.
- Cross-organization sign-in is not built and no live issuance path produces delegated role claims. The authorization endpoint evaluates delegated access. Social sign-in remains gated, webhooks and ABAC unavailable, and the Phase 5 trust page remains gated.
- No backend source, API contract, generated reference, dependency, authorization policy or frozen reference specification changed.
- Graph discovery was attempted through the installed CLI but failed to load saved runtime settings; graph MCP tools were not exposed. Targeted file reads supplied bounded fallback evidence.

References: `TASKS/PHASE-F-FRONTEND-IMPLEMENTATION.md`; `docs/PLAN/11-TESTING.md`; the screen and interaction/state/form/accessibility requirements in `docs/UI-UX/07`, `08`, `09`, `13`, `14`, `15`, `18` and `19`; the existing backend feature specifications named above. Execution plan: `docs/superpowers/plans/2026-11-30-existing-backend-frontend-docs.md`.
