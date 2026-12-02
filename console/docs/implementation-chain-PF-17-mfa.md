# PF-17 — Authenticator confirmation form

References: `docs/UI-UX/15-FORM-UX.md` Validation Timing and Error Presentation;
`docs/UI-UX/13-ACCESSIBILITY.md` Keyboard Navigation and Screen Reader Support;
`docs/UI-UX/09-INTERACTION-DESIGN.md` Error Recovery. Existing MFA operations and
server authorization remain unchanged.

| Step | Implementation |
|---|---|
| Design | Existing QR/setup-key instructions and single code confirmation retain their order. |
| Component | `MfaTab.tsx` enrollment dialog uses `FormSystem`, `useExplicitForm` and `FormSummary`. |
| State | Six digits are checked on blur and submit; partial typing is not validated on every change. |
| Interaction | Confirm submits the native form; Enter works from the code field. Controls and dismissal are disabled while confirmation is pending, and the shared submission guard prevents duplicate requests. |
| API dependency | Existing `POST /v1/me/mfa/totp` and `POST /v1/me/mfa/totp/{factor_id}/confirm`; raw error envelopes preserve field details for the shared mapper. |
| Loading | Existing setup skeleton remains; confirmation uses the existing button's pending feedback. |
| Error | API `details[].field=code` appears under the field with focus and an announced summary. Missing validation details use the existing mismatch guidance. Expiry and rate limits keep recovery guidance; other failures offer retry and preserve the entry. |
| Empty | A fresh dialog starts with an empty confirmation code. |
| Permission | Existing factor access and reauthentication checks remain authoritative; this slice adds no permission or MFA capability. |
| Responsive | Existing token-based dialog and input geometry remain. |
| Accessibility | Visible input label, one-time-code autocomplete, numeric input mode, linked field error, polite summary and native form submission. |
| Sensitive values | Code remains only in the mounted form and existing mutation request state. No draft/session/local storage is added. Closing/remounting resets the code; success proceeds to the existing one-time recovery-code dialog. |
| Test | `mfa.forms.test.tsx` exercises blur/submit, first-invalid focus, field errors, DOM autofill values, network retention, no browser storage, cancel/remount reset, pending locks and duplicate-submit prevention through the generated client with fetch fixtures. Existing `mfa.test.tsx` retains the enrollment/recovery-code flow. |

Validation: targeted tests, lint and typecheck are reported by the parent after
combined verification. Real-service E2E and manual assistive-technology acceptance
remain pending; PF-17 remains WIP.
