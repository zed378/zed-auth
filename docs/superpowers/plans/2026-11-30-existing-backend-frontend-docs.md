# Existing Backend Frontend and Public Documentation Implementation Plan

> Status: Partially implemented. Task ownership and verification plan for the 2026-11-30 continuation; final results are recorded in MEMORY.

> For agentic workers: execute the existing Phase F specifications in ten disjoint agent assignments, at most twenty turns per agent. The session supports three workers plus the coordinator concurrently, so assignments run in waves.

**Goal:** Complete concrete console workflow gaps and prepare public documentation for capabilities the backend already implements.

**Architecture:** Keep the generated OpenAPI client, existing React components, design tokens and TanStack Query conventions. Change no backend policy or API contract. Public task guides describe implemented endpoints and link to the generated reference.

**Tech stack:** React 19, TypeScript, Vite, TanStack Query, Vitest, Docusaurus, Playwright.

**Spec:** `TASKS/PHASE-F-FRONTEND-IMPLEMENTATION.md`, `TASKS/PHASE-4-ENTERPRISE-INTEROP.md`, and each assignment's referenced `docs/UI-UX/` screen specifications.

## Global constraints

- Existing endpoint implementation and accepted task gates are prerequisites.
- Do not modify `docs/PLAN/`, `docs/UI-UX/` or `docs/SECURITY/`.
- No social sign-in, webhook, SCIM or ABAC availability claims ahead of acceptance.
- Workers own disjoint files, do not commit or change shared trackers, and report within twenty turns.
- New behavior requires a failing regression followed by focused passing tests.
- Keep manual/live acceptance pending unless actually verified.

## Assignments

1. PF-22: project deletion through the existing owner-only endpoint, conflict recovery and organization isolation. Own Projects page/tests and its implementation chain.
2. PF-23: application secret rotation through the existing endpoint, explicit confirmation, one-time reveal and context isolation. Own Applications page/tests and its chain.
3. PF-30: role deletion consequences follow the current collection, not a stale snapshot. Own Roles page/tests and its chain.
4. PF-36/37: identify and complete a bounded delegation UI gap. Own Project Grants and Granted Projects pages/tests and their chain.
5. PF-33/34: identify and complete a bounded Sessions/MFA UI gap. Own the two tabs/tests and their chain.
6. Public guides: document an implemented administration workflow absent from public task guides. Own non-Phase-4 guides and sidebar registration.
7. PF-31/32: identify and complete a bounded Authorizations/Policies UI gap. Own these pages/tests and their chain.
8. P4-14: verify and correct the delegation/SAML guides against implemented behavior. Own Phase-4 public guides and concepts/delegation only.
9. PF-13/15: complete a bounded shell/navigation gap against existing route/context behavior. Own shell components/tests and their chain; do not change backend permission policy.
10. PF-46: improve public console documentation against the implemented UI and available APIs. Own public-site/docs/console and its regression guard.

For each assignment: read the relevant task and endpoint evidence; add a behavioral regression where code changes; run it before and after; update the implementation chain; return files, checks, remaining acceptance and turn count.

## Integration verification

- Review all combined changes, especially destructive actions, credentials, permission hints and late responses.
- Run console lint, TypeScript, production build and complete component suite.
- Run public-site documentation/claims/leak guards, TypeScript and production build.
- Exercise available browser/workbench checks; report any environment blockers accurately.
- Run documentation and whitespace checks, add a MEMORY record/index/changelog entry and update Phase F progress without overstating completion.

## Review continuation

The next ten assignments review the uncommitted checkpoint: Applications redirect editor; Projects/Roles destructive dialog lifecycle; delegation lifecycle; stale authorization selections; MFA reset recovery; empty organization directory; user lifecycle guide; Phase 4 guide audit; console documentation; read-only contract review. Existing designs remain authoritative. Each worker is limited to twenty working turns, in waves of three. The coordinator owns integration, trackers, claims and final verification. Gateway-omitted assignments are retried rather than counted as completed work.
