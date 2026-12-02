# P4-11 — Authenticated Account Linking and Identity Reconciliation

**Status:** implementation spec · **Task:** `P4-11`
**References:** `TASKS/PHASE-4-ENTERPRISE-INTEROP.md`; `MEMORY/DECISIONS.md` ADR-028 and ADR-030; `docs/PLAN/04-DATA-MODEL.md`; `docs/PLAN/05-API-CONTRACT.md`; `docs/PLAN/07-BACKEND-ARCHITECTURE.md`; `docs/PLAN/08-AUTHORIZATION.md`; `docs/PLAN/09-SECURITY.md`; `docs/PLAN/11-TESTING.md`; `docs/PLAN/13-OBSERVABILITY.md`; `docs/UI-UX/08-PAGE-SPECIFICATIONS.md`; `docs/SECURITY/02-ATTACK-SURFACE-AND-SCENARIOS.md`.

## 1. Business Objective

Let an already provisioned user sign in through more than one method while ensuring provider identities cannot be attached to a different local account through email matching, callback tampering, or cross-tenant access.

## 2. User / System Actors

- An authenticated member managing only their own account.
- The configured Google, Microsoft, or GitHub provider.
- The hosted login callback, provider/state adapters, account API, identity store, audit writer, and current local session.

## 3. Functional Requirements

1. List the caller's linked provider identities.
2. Begin linking only from an authenticated, live local session; bind single-use OAuth state to provider, organization, user, session, browser cookie, callback URI, PKCE, and nonce where supported.
3. Complete linking only after validating the provider identity, then attach its stable provider subject to the caller's existing user. Never provision or resolve an account by email.
4. Reject a subject already linked to any user, including another tenant, without disclosing the owner's identity.
5. Unlink only the caller's identity and reject removal when no other usable primary login credential would remain (local password or another linked provider; passkeys are not primary sign-in methods).
6. Record link and unlink actions in the append-only audit log.
7. Keep provider access tokens ephemeral and out of API responses, database rows, and logs.

## 4. Non-Functional Requirements

OAuth link state expires within the existing social-state lifetime, is single-use under concurrency, and must not be reusable across browser, provider, organization, user, or session. Account reads/writes remain tenant-scoped and complete within existing account API latency targets.

## 5. Dependencies

P4-10 provider adapters, state store, and `user_identities` schema; P1-11 session store; P1-14 audit; P3-12 account API/UI; P3-09 session validation. P4-10's integration and external acceptance remains an independent rollout gate; P4-11 must not change P4-10's status or claim provider acceptance.

## 6. Database Changes

Use `user_identities` with its existing stable `(provider, provider_subject)` uniqueness and user-derived tenant RLS. No email column or mutable in-place subject reassignment. Add a migration only if required for audit indexes or constraints; it must follow expand/contract deployment ordering and preserve tenant RLS.

## 7. API Contract

Add self-service API operations under `/v1/me/identities`: `GET` lists provider/name/link time; `POST /{provider}/link` starts a link transaction and returns only a same-origin/allow-listed hosted authorization URL or opaque transaction handle; `DELETE /{provider}` unlinks the caller's provider. Provider callbacks remain on `/login/social/{provider}` and use `LinkIntent`, never a user id or organization supplied by callback query parameters. Define errors using the existing envelope, including generic identity conflict and last-method protection. Update OpenAPI and regenerate backend and console clients.

## 8. Frontend Changes

Replace the linked-social-logins placeholder in Personal Account Settings with a tenant-safe list, provider-specific link action, and unlink confirmation that explains the remaining sign-in methods. Handle loading, empty, error, provider-cancel, already-linked, and last-method states accessibly. Maintain the `docs/UI-UX/19` chain for the screen.

## 9. Backend Changes

Extend `internal/account` for list/start/unlink self-service routes and `internal/login`'s social callback for link intent. Reuse `internal/social` state/provider/identity validation, `internal/session` live-session checks, existing secret-free provider adapters, and `internal/audit` writer. All identity mutations and audit records must share one tenant transaction.

## 10. Authorization Rules

Only a valid, non-revoked session whose subject and organization match the transaction may list, start, or remove an identity. No manager role is required for self-service. A caller cannot provide a target user id, use an organization selector to link across tenants, or change the owner of an existing subject. Provider subject is the only matching key. The callback must validate that the originally bound session remains live and still belongs to the bound user and organization.

## 11. Validation

Accept only configured provider identifiers. Validate canonical bounded provider subjects using the existing social validator. Require HTTPS configured callback, valid browser-bound single-use OAuth state, PKCE, and nonce for OIDC providers. Require a currently authenticated local session to initiate linking. Unlink accepts no body or target user identifier. Use parameterized SQL and constraint handling for concurrent duplicate-link attempts.

## 12. Error Handling

Unauthenticated or expired session returns the established unauthorized envelope. Unknown provider or malformed state returns the generic social failure. A subject already linked returns a generic conflict that reveals neither the other user's id nor organization. Attempting to remove the last login method returns conflict with a clear recovery action. Provider cancellation returns a retryable generic account-settings state; internal provider tokens, subject values, and callback secrets never appear in errors.

## 13. Edge Cases

Concurrent linking of one subject to two accounts; duplicate link on same account; session revoked during provider redirect; account disabled during callback; provider email changes; provider sends an email equal to another local user's email; provider consent canceled; final method unlink race with password clearing or another unlink; account with a passkey but no password and no other linked provider; cross-organization token/state mismatch.

## 14. Abuse Cases

- Attacker signs into their own account then attempts to bind a victim's provider session (login CSRF/account swap); browser and session binding must reject.
- Attacker replays or races a callback state; one callback only may consume it.
- Attacker edits callback `user_id`, `org_id`, provider, return URL, or callback URI; these values are state-bound or fixed server-side.
- Attacker links a subject already owned by another tenant; uniqueness and RLS reject without disclosing ownership.
- Attacker submits a matching provider email to claim a local account; email is never used for reconciliation (ADR-030).
- Attacker removes the last usable primary sign-in method (even when an active passkey exists); two-step lock-then-check guard denies it.
- Attacker supplies a crafted provider/subject or invokes another user's unlink route; strict validation and self-derived identity prevent IDOR.

## 15. Logging / Audit Requirements

Write `user.identity.linked` and `user.identity.unlinked` with actor user id, organization id, provider key, and identity row id where safe. Do not store or log OAuth code, access/refresh token, state, PKCE verifier, raw callback query, provider email, or provider subject. Audit failure aborts the mutation.

## 16. Security Controls

Host-only secure HttpOnly SameSite callback cookie; short TTL; atomic Redis consume; PKCE; OIDC nonce and signature/issuer/audience validation; current-session revalidation; provider allow-list and organization login policy; exact fixed callback/return destination; database uniqueness/RLS; no email matching; transactionally enforced last-method guard; per-account/IP rate limiting for starts; no credentials in logs.

## 17. Testing Strategy

- Unit: provider allow-list, state binding, callback intent, last-method truth table, error redaction.
- PostgreSQL/Redis integration: successful link/unlink, audit atomicity, uniqueness race, RLS tenant isolation, active-session revocation during callback, concurrent last-method protection.
- HTTP integration: OpenAPI routes through management chain and hosted callback.
- Abuse tests: every scenario in §14 must have an automated regression test.
- Console component/E2E: linked identities empty/loading/error/list, link callback return, and last-method confirmation.

## 18. Acceptance Criteria

The six P4-11 task-card DoD items pass: authenticated linking; last-method protection; email collisions require authenticating the existing local account and never auto-link; stable subject matching; link/unlink audit; identities shown in account settings. Cross-tenant, replay, callback-swap, and concurrent mutation abuse tests pass.

## 19. Definition of Done

All acceptance criteria and global task conventions pass, including OpenAPI/client/reference generation, backend and console checks, relevant integration/E2E coverage, abuse-case tests, security scan, audit behavior, MEMORY record/index/changelog, and progress update. P4-11 is not marked DONE while the P4-10 dependency's required implementation evidence is missing.

## 20. Implementation Sequence

1. Confirm provider state/user/session binding and current-session validation.
2. Add account identity API and transactional store methods.
3. Extend social callback for `LinkIntent` and audit mutation atomically.
4. Update OpenAPI and regenerate clients; add abuse/integration tests.
5. Add linked-identity UI and implementation-chain evidence.
6. Run focused and full required verification; record outstanding deployment acceptance.

## 21. Rollback Strategy

Disable identity-link starts and unlink operations by route/feature switch while keeping existing subject mappings readable for sign-in. Do not drop mappings on rollback. If schema expansion is necessary, retain it during rollback and remove only after no code version references it.

## 22. Technical Risks

The primary risk is account takeover through OAuth login CSRF or an unbound callback. Session revalidation and a one-time binding to the browser, user, tenant, provider, and session mitigate it. Concurrent credential changes can create last-method races; the user row must be locked before checking remaining primary credentials in a separate statement under PostgreSQL `READ COMMITTED`. Provider email and subject lifecycle behavior must follow ADR-028/030 and never infer identity from email.

## Decisions since

- **Passkeys are not primary sign-in methods (§3.5, §13, §14):** Unlinking a social identity requires a local password (`password_hash IS NOT NULL`) or another linked social provider; active WebAuthn passkeys do not satisfy the last-method guard.
- **Fixed account-settings return destination (`AUTH_ACCOUNT_SETTINGS_URL`):** Server setting (`SocialConfig.AccountSettingsURL`), HTTPS required outside local development, linking fails closed when unset. Redirects carry outcome `?social_link=success|cancelled|conflict|failed`.
- **Two-statement lock-then-check guard & primary-method scope:** `social.Store.Unlink` locks the `users` row in statement 1 (`SELECT 1 FROM users WHERE id = $1 FOR UPDATE`) and checks remaining primary credentials in statement 2 so `READ COMMITTED` snapshot timing cannot race concurrent primary-method changes. Passkey removal (`mfaapi.RemoveMyFactor`) is not guarded as a primary-method removal because passkeys are not primary methods; `user.Store.ClearPassword` acquires the `users` row lock during its `UPDATE` (emergency compromise containment with password-reset recovery).
- **Hosted link-start page (`/login/social/{provider}/link`):** `POST /v1/me/identities/{provider}/link` mints a single-use server-side link-start handle and returns a same-origin hosted start URL; the hosted start page verifies the caller's live browser `session` cookie matches the bound session, user, and organization before issuing OAuth state and setting the host-only binding cookie.
