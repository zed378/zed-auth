# PF-36/37 — Live delegation consequences

Status: partially implemented continuation, 2026-11-30. Existing delegation screens remain subject to live/browser/manual acceptance.

This change implements the live blast-radius and externally-ended-grant requirements in `docs/UI-UX/04-USER-FLOWS.md` Flows 2–3, `08-PAGE-SPECIFICATIONS.md`, `18-DETAILED-PAGE-SPECIFICATIONS.md`, and the PF-36/37 task cards. Selected grants now resolve against the latest collection result instead of the row snapshot captured when the action opened.

| Chain step | Implementation and evidence |
|---|---|
| Design | Existing granting-side revocation dialog and receiving-side assignment panel, retaining their established layout. |
| Component | `ProjectGrantsPage` resolves the active revoke target from current rows; `GrantedProjectsScope` resolves the panel target from current rows. |
| State | Current holder counts update an already-open revoke dialog; revoked grants close that action. Receiving panels show an externally-ended grant immediately after collection refresh. |
| Interaction | Increasing the holder count from zero to four adds the existing typed-confirmation requirement. An ended receiving grant removes assignment controls while preserving cleanup actions. |
| API dependency | Existing GET `/v1/organizations/{org_id}/projects/{project_id}/grants` and GET `/v1/organizations/{org_id}/project-grants`; no new endpoint or policy. Server count evidence: `backend/internal/projectgrant/projectgrant_integration_test.go` and `received_integration_test.go`. |
| Loading | Existing collection boundaries and retained rows continue to govern pending/refetch states. |
| Error | Existing request-local recovery remains; this change does not clear last-known rows on transient failures. |
| Empty | When a selected row is no longer in the current collection, its action closes. Existing explanatory empty states remain. |
| Permission | Existing denial suppression and independent server authorization remain. Panel state is remounted per organization and per selected grant to discard context-specific drafts and mutation feedback. |
| Responsive | Existing modal, side panel, and table primitives retain tablet behavior; no geometry changes. |
| Accessibility | Consequences stay in the existing dialog structure; current ended status is announced by the existing status region. Typed confirmation disables the destructive button until the required name is entered. |
| Test | Fetch-backed regressions in `projectgrants.states.test.tsx` and `grantedprojects.panel.states.test.tsx` cover live holder count, externally-ended grants, removed assignment controls, retained cleanup, and no unsolicited write. |

Both regressions fail against the former row-snapshot behavior. Query notifications are awaited before assertions. Browser/live API verification and broader Phase F acceptance remain open; this is not a claim that PF-36/37 are fully complete.

Receiving-side cleanup also resolves its selected assignment from the current assignment collection. An open removal confirmation updates its role consequence after refresh and closes if another administrator already removed the assignment. This follows existing GET/DELETE `/v1/organizations/{org_id}/project-grants/{grant_id}/user-grants` behavior (`backend/internal/projectgrant/delegated.go`: `ListDelegated`, `RemoveDelegated`); deleting a missing assignment returns not found. The fetch-backed regression in `grantedprojects.panel.states.test.tsx` fails against the captured assignment snapshot and verifies refreshed roles, disappearance, and no unsolicited write.
