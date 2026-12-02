# PF-16/17 — Delegated-role and MFA forms; policy impact retry

Date: 2026-11-26. Status: WIP; wider adoption and live/manual acceptance remain open.

Three parallel agents worked on disjoint page slices and finished within the requested
20-cycle session cap. Existing uncommitted changes were preserved. No commit or
deployment was performed. No backend, API contract or authorization policy changed.

The existing Granted Projects assignment form adopts FormSystem/useExplicitForm:
blur and submit validation, API field mapping, focus and live summary, retained
person/role choices on failure, and duplicate-submit/dismissal protection while
saving. Tests exercise the real generated client with fetch fixtures.

MFA enrollment confirmation adopts the same shared form behavior and supports
native keyboard submission and DOM autofill. Authenticator codes remain only in
mounted memory and clear after success or dismissal; no credential draft storage
was added. Existing server requirements and MFA endpoints remain authoritative.

The independent policy MFA-impact query now offers request-local retry and retains
last-known counts on transient failures. Permission denial hides cached impact
counts, including confirmation copy, without removing independently authorized
policy settings. A regression caught ErrorState's retry button implicitly
submitting its surrounding form; an explicit type="button" fixes the shared control,
and the policy regression asserts that retry makes no policy mutation.

Evidence: console/docs/implementation-chain-PF-17-grantedpanel.md,
console/docs/implementation-chain-PF-17-mfa.md, and
console/docs/implementation-chain-PF-16-policies.md. References:
docs/UI-UX/09-INTERACTION-DESIGN.md, 13-ACCESSIBILITY.md,
14-EMPTY-LOADING-ERROR-STATES.md, 15-FORM-UX.md and the existing API contract.
No plan deviation. Graph tools and graph CLIs were unavailable in this session;
discovery used bounded local evidence instead.

Validation: full backend suite passes 1,727 tests in 45 packages; production build,
lint, typecheck, documentation citation check (188 documents), diff whitespace
check, and 14 Chromium workbench checks pass. Targeted console runs pass 53 tests
across delegated-role, MFA and policy pages and 11 SAML form tests. Project Grant
and SAML targeted checks were repeated with a 15-second limit after the first
four-worker run hit the default 5-second timeout in unrelated accessibility and
form checks. The full console suite was stopped after a prolonged single-worker
run; full-suite completion remains open. Real-service E2E and manual acceptance
also remain open.
