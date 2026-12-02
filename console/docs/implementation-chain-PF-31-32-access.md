# PF-31/32 — Access screen connection recovery

Date: 2026-11-30. References: `docs/UI-UX/09-INTERACTION-DESIGN.md`, `docs/UI-UX/14-EMPTY-LOADING-ERROR-STATES.md`, the PF-31/32 cards in `TASKS/PHASE-F-FRONTEND-IMPLEMENTATION.md`, and `docs/PLAN/11-TESTING.md` component layer.

| Step | Implementation |
|---|---|
| Design | Retain existing Authorizations and Access policies layouts and their shared error treatment. |
| Component | Local error classifiers in `AuthorizationsPage.tsx` and `PoliciesPage.tsx` identify native fetch `TypeError` as a connection failure. |
| State | Network errors explain connection recovery; server, validation and permission errors retain their existing handling. |
| Interaction | Try again refetches only the failed search, role directory, user grants, organization or MFA-impact query. Role selection remains open during role-directory recovery. |
| API Dependency | Existing organization GET, users GET, project roles GET, user grants GET and organization MFA-impact GET operations from `openapi/openapi.yaml`; no new endpoint, contract or policy. |
| Loading | Existing loading regions and skeleton geometry are unchanged. |
| Error | Offline reads announce that the service could not be reached and ask the user to check their connection. Raw transport exception text is hidden. |
| Empty | Existing search prompt, empty results, no-role and no-access states are unchanged. |
| Permission | HTTP refusal handling and protected-cache suppression are unchanged. |
| Responsive | No layout, styling or breakpoint changes. |
| Accessibility | Existing alert regions and keyboard-operable retry buttons carry the recovery feedback. |
| Test | Five fetch-backed regressions fail before the classifier fix and pass after. They cover users, grants, roles, organization and MFA-impact connection failures, single-endpoint retries, hidden transport details, retained policy drafts and an open role dialog. |

PF-31/32 remain open for wider live API, browser and manual assistive-technology acceptance. This continuation changes failure presentation only; authorization decisions and stored policy semantics remain with the existing service.

## Review follow-up: roles removed during assignment

The role assignment dialog now compares its selected keys with the refreshed role directory. If a selected role disappears or is rekeyed, the dialog blocks Save and announces how to recover by closing and reopening it. It does not silently submit an invisible role or alter the administrator's selection. Reopening starts from the current grant and available roles.

This mirrors existing unknown-role rejection in `backend/internal/grant/handler.go` and the corresponding unknown-role integration cases in `backend/internal/grant/grant_integration_test.go`; the backend remains authoritative and no API or permission behavior changes. A component regression reproduces selecting an additional role, removing it during directory refresh, blocked submission and recovery on reopening. It failed before the guard because the dialog exposed no warning and retained an enabled Save button.
