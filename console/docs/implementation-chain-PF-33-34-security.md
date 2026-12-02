# PF-34: MFA connection failure recovery

Date: 2026-11-30. Scope: existing self-service and member MFA reads, plus self-service factor removal and recovery-code replacement. PF-33 session behavior is unchanged.

References: `TASKS/PHASE-F-FRONTEND-IMPLEMENTATION.md` PF-34; `docs/UI-UX/08-PAGE-SPECIFICATIONS.md`, `13-ACCESSIBILITY.md`, `14-EMPTY-LOADING-ERROR-STATES.md` and `19-FRONTEND-IMPLEMENTATION-CHAIN.md`.

| Chain step | Implementation |
|---|---|
| Design | A failed connection says what happened and how to recover without claiming that MFA changed. |
| Component | Existing `CollectionStateBoundary`, confirmation dialogs and inline alert. |
| State | Member/self read errors distinguish transport failures; removal/replacement errors stay visible until the next attempt. |
| Interaction | Read retry repeats only the failed read; a mutation can be opened and confirmed again after checking the connection. Opening a fresh action clears older mutation feedback. |
| API dependency | Existing `GET /v1/me/mfa`, member MFA GET, `DELETE /v1/me/mfa/factors/{factor_id}` and `POST /v1/me/mfa/recovery-codes`; no contract changes. |
| Loading | Existing MFA skeleton and mutation busy states remain. |
| Error | Browser fetch `TypeError` uses connection guidance; other unexpected mutation errors use a factual retry message. Raw transport exception text is not rendered. API failures and reauthentication behavior remain distinct. |
| Empty | A failed mutation does not invent an empty factor list or newly issued recovery codes. Existing factor metadata remains visible. |
| Permission | Existing self/member split and denial boundary remain; no authorization policy changes. |
| Responsive | Existing page/table/dialog layout and token classes remain. |
| Accessibility | Existing error `role="alert"` announces the failure; retry controls retain accessible names. |
| Test | Four fetch-backed regressions fail before the fix and pass afterward: self/member reads and failed removal/replacement with successful retry. |

## Evidence and verification

The OpenAPI contract declares the self-service MFA routes under `/v1/me/mfa`; existing `backend/internal/mfaapi/` and `backend/internal/user/mfareset.go` implement the user/admin split. This change only fixes console feedback around these existing calls.

`mfa.network.test.tsx`: 4/4 pass after all four failed against the original component. Combined MFA, Sessions and user security state suites: 41/41 pass across six files. Existing jsdom canvas messages are non-failing. Parent integration owns full console, browser and live API validation.

PF-34 remains open for its wider enrollment, browser and manual acceptance criteria. No backend or session behavior changed.

## Follow-up review: administrator reset transport failures

The administrator reset already uses `POST /v1/organizations/{org_id}/users/{user_id}/mfa-reset`, implemented by `backend/internal/user/mfareset.go`. Its error UI still exposed raw browser transport exceptions after the self-service feedback was corrected. Reset failures now distinguish API refusals, connection failures and unexpected errors, with an explicit retry instruction. The confirmation dialog and existing factor data remain available; a retry targets the same member. No reset success is inferred from a failed response.

The new fetch-backed regression in `mfa.network.test.tsx` failed before the change because the alert contained `Private transport failure`. It checks safe connection guidance, retained dialog and factor data, retry target and successful error dismissal. Sessions behavior is unchanged. Wider live and manual acceptance remains pending.
