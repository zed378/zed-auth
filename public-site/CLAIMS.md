# Capability Audit

Every claim on every published page, and what it maps to.

`P0-19`'s Definition of Done asks that this "confirms every claim on every published page maps to something either shipped or explicitly labelled as planned". `docs/UI-UX/21` § Content Governance and `CLAUDE.md` make it a standing rule rather than a launch task: **copy never describes a capability beyond the shipped phase.**

**Landing re-audited**: 2026-12-03 (PF-44). Hero and closing actions both open the quickstart; the secondary hero action opens the docs. The hero states self-hosting and no hosted signup. Social login, account linking and webhooks are explicitly unavailable; ABAC is planned and conditional. No client-side interactions, assets or dependencies were added. First-paint performance and rendered accessibility remain unmeasured in this scoped pass.

**Earlier audits**: 2026-11-30, existing-backend user lifecycle guide and console/delegation documentation continuation. Documentation builds and contract/source review do not replace live acceptance. Previously 2026-11-27, delegation, SAML and social-login status (`P4-14`; social login remains gated on P4-10 acceptance and P4-11 account linking). Previously 2026-11-26, landing page only, for delegation (`P4-01` to `P4-06`). Previously 2026-09-15, at `P3-15`, against Phases 1–3 as deployed. Previously 2026-09-14, at `P3-13`, against Phases 1–3 as built. Previously 2026-09-11 at `P1-25` against Phase 1, and 2026-09-08 at `P0-18`/`P0-19` against Phase 0. `P2-15` audited the docs pages but not this file, which is how the landing status went on saying roles were "not started" for a whole phase.

Two mechanical checks are available for built output — `scripts/check-claims.mjs` (phase labels match the roadmap board; webhook mentions are gated on P4-12; SAML mentions require P4-07 through P4-09 and cannot appear in Phase 1 cards) and `scripts/check-no-internal-leak.mjs` (nothing verbatim from the documents `docs/PLAN/20` forbids publishing). Other prose still needs human review. **This document is the part a person has to keep true.**

---

## The rule, and the failure it prevents

`docs/UI-UX/21`'s landing-page blueprint writes four capabilities in the present tense — "Log in once, access every registered application", "Everything the console can do, your scripts and CI/CD can do too". Through Phase 0, copying it as written would have claimed four things that did not exist, so all four sat on the page as *design*, each labelled with the roadmap phase that delivers it.

**Two of them are now true.** Phase 1 built single sign-on and the management API; `P1-26` demonstrated SSO across two separate applications on staging, and `P1-25` executed the quickstart end to end against the running service. Those two cards now read "Shipped — Phase 1". Delegation subsequently shipped after its own acceptance checks; attribute-based policies remain conditional and unavailable.

The rule has a second direction, and this is the first audit to exercise it: **a card still labelled as planned after its prerequisites shipped is as inaccurate as one claiming something that does not exist.** It just fails in the direction nobody complains about. `check-claims.mjs` now fails the build for either.

What is *not* claimed, and what the status sentence exists to say: there is no hosted offering. "Shipped" here means built, deployed and demonstrable — not that a visitor can sign up. Standing up a new deployment still needs database access for the first organization and administrator (`PG-26`).

---

## Landing (`/`)

| Claim | Status | Basis |
|---|---|---|
| "One login. Every app. Full control over who can do what." | **Positioning** | The hero headline from `docs/UI-UX/21`, verbatim. Describes what the product is *for*, not what a visitor can do today. |
| "A centralized identity and access service with single sign-on, a complete REST API, and role-based access control…" | **Positioning** | Same reading. Immediately followed by the status statement below. |
| "Status: Phases 1 to 3 are built and running. There is no hosted signup: run it yourself, from source." | **Accurate** | Phases 1–3 are built and deployed, with acceptance recorded at P3-15. No hosted signup is offered. P4-12 is WIP, disabled on staging, with real-receiver and staging acceptance still open. |
| "Stop rebuilding login for every service." + problem framing | **Problem statement** | Describes the reader's situation, claims nothing about the product. |
| Single sign-on | **Shipped** | The card reads "Shipped: Phase 1". `P1-06` issues codes, `P1-07` exchanges them, `P1-12` is the page a person types a password into, `P1-18` registers applications, `P1-19` creates users — and `P1-26` is on the task list because it is the proof rather than another endpoint: two applications, two client IDs, one login, verified against staging. Twice before, this row said the capability was unavailable while its protocol was complete. The distinction the list encodes is *usable*, not *implemented*, and that is what made this the revision that could finally be marked shipped. |
| A complete REST API | **Shipped** | The card reads "Shipped: Phase 1". `P1-15` is the envelope and the bearer middleware; `P1-16` through `P1-20` are organizations, projects, applications, users and the audit log. The generated reference covers every one of them. |
| Roles that scale to delegation | **Shipped: Phase 4** | `P4-01` to `P4-06` are done; deployed to staging on 2026-09-21, where `scripts/acceptance-delegation.sh` reported 14 passed, 0 failed. The card states what is not built: partner users cannot sign in to your applications, so delegated roles are not in tokens (ADR-025). |
| Policies when roles are not enough | **Planned: Phase 4b** | Labelled, and conditional — Phase 4b happens only if `P4B-00`'s justification gate is satisfied. |
| "Single sign-on and the management API are shipped. Phase 4 adds delegation and SAML 2.0 sign-in. Attribute-based policies are planned and conditional. Social login, account linking and webhooks are not available yet." | **Accurate / explicitly scoped** | Phase 1 delivers SSO and the management API; delegation (`P4-01`–`P4-06`) and SAML (`P4-07`–`P4-09`) are DONE. SAML is not part of the Phase 1 card. Social login acceptance (`P4-10`), authenticated linking (`P4-11`), and webhook acceptance (`P4-12`) remain outstanding. |
| "One OpenAPI spec defines the API contract and generates the console client and published API reference." | **Accurate** | `openapi/openapi.yaml` is the shared contract. Some Go operations are hand-registered; `scripts/openapi-shipped-paths.py` checks their methods and paths against the spec in both directions. |
| "Connect your first application." / "Follow the quickstart to register an application and run a login flow." | **Shipped** | P1-25 executed the quickstart against staging. Both primary links point to /docs/quickstart; source inspection links to the repository. No setup-time guarantee is made. |

**No social-proof section.** `docs/UI-UX/20`: include it "only once genuinely available", because "an empty or fabricated social-proof section is worse than omitting it entirely". There is nobody to quote.

---

## About (`/about`)

| Claim | Status | Basis |
|---|---|---|
| "built API-first and standards-based, designed to grow… without a rewrite" | **Design intent** | Stated as intent. `docs/PLAN/02` FR-14 and `docs/PLAN/00`. |
| "Standards over invention. OIDC and OAuth 2.1, not a proprietary protocol." | **Design principle** | A principle the implementation is held to, not a shipped feature. The endpoints arrive in Phase 1. |
| "Every capability in the management console is available through the same public REST API." | **Design principle** | `docs/PLAN/02` FR-14, and enforced by `CLAUDE.md`. Neither surface exists yet, so nothing contradicts it. |
| "cross-tenant isolation is a property of the database rather than of the code that queries it" | **Shipped** | `P0-08`: row-level security on every tenant-scoped table; the service refuses to start as a role that can bypass it. |
| "an architecture decision record for every significant choice live in the repository" | **Shipped** | Fourteen ADRs in `MEMORY/DECISIONS.md`. |
| "Zed Auth is in active development. Shipped capabilities include single sign-on … project delegation, and SAML identity-provider sign-in. Users from a partner organization cannot yet sign in to your applications, so delegated roles do not appear in tokens." | **Accurate** | `PF-45`. Phases 1 to 3 as above; delegation `P4-01` to `P4-06`; SAML `P4-07` to `P4-09`, accepted on staging. Social login and webhooks are not listed. The limit is ADR-025. |

---

## Contact (`/contact`)

| Claim | Status | Basis |
|---|---|---|
| `security@zedth.my.id` is the responsible-disclosure channel | **Live** | `docs/PLAN/20` requires a documented path to exist — a researcher with nowhere to report goes public instead. |
| "We will confirm receipt, tell you what we found, and let you know when it is fixed." | **Commitment** | A promise about behaviour, not a product claim. It has to be kept. |
| GitHub issues for everything else | **Live** | |

---

## Docs

| Page | Status | Basis |
|---|---|---|
| `/docs` home | **Accurate** | Phases 1–3 are built; Project Grants and SAML are built and accepted on staging; social sign-in remains in development pending acceptance and authenticated linking; webhook delivery is not available; attribute-based policies remain conditional Phase 4b work. |
| `/docs/quickstart` | **Executed, not written** | Every command was run against staging, in order, on 2026-09-11 (`P1-25`). The run corrected three things the page had got wrong from reading the specification: a `refresh_token` that is only issued when `offline_access` is requested, an invented `error_description`, and a `request_id` in the error envelope that is really the `X-Request-Id` header. The page's opening claim — "if one of them does not work for you, that is a bug in this page" — is only safe to print because of that run. |
| `/docs/concepts/*` | **Model, with per-section phase labels** | Direct and project grants are built. `delegation.md` documents the grant boundary, subset validation, no-transit rule, and 30-second cache backstop, with links to the shipped flows. `sessions.md` retains the `amr`/`auth_time`, rotation, and revocation details. |
| `/docs/guides` | **Twelve available; two visibly gated** | The prior eleven available guides remain, including Project Grants, delegated assignment and SAML. The new user-management guide covers invitation delivery recovery, profiles, password resets and deactivation/reactivation through existing endpoints. It distinguishes an invitation from password-reset recovery, including verification and account-state effects. Social login is explicitly gated: P4-10 acceptance is pending and P4-11 authenticated linking is not shipped, so its page is not an enablement recipe. The webhook page explicitly says delivery, signature headers, retry timings, and endpoint management are not available yet. Neither placeholder is listed as an available how-to. |
| `/docs/console` | **Updated for implemented Phase 4 screens and current console actions** | Includes Project Grants, Granted Projects, SAML, project deletion, one-time secret rotation, profile editing and recovery paths. Documents the explicit-save OIDC callback and post-logout redirect editor backed by the existing application-update API. Keeps cross-organization sign-in and delegated live tokens unavailable, along with ABAC, branding and instance screens. Social login and webhooks remain in development. `check:console-docs` guards these availability statements and guide links. |
| `/docs/api-reference` | **Generated** | From `openapi/openapi.yaml`. It cannot describe an endpoint the service does not serve, because `scripts/openapi-shipped-paths.py` fails CI if the spec documents one. |

---

## Changelog (`/changelog`)

Four entries.

"Phase 0 — foundation" opens by saying "Nothing user-facing has shipped", which was the accurate framing for a release note about foundations.

"Phase 1 — single sign-on and the management API" carries a **Known limits** section, and that section is the part of it this audit cares about: no hosted signup, roles not in tokens, refresh tokens that do not rotate, and one virtual machine against a plan that requires more. A release note listing only additions is a sales page, and `docs/UI-UX/21`'s governance rule is about the impression a page leaves as a whole, not only its individual sentences.

"Phase 3 — two-step verification, sessions you can see, and refresh tokens that rotate" is published before the phase's acceptance run, as the Phase 2 entry was, and says so in its last paragraph together with "none of this is on the live demonstration deployment yet". Its **Fixed** section lists three defects that made a security control silently absent — the breach check, passkeys at sign-in, and a mandate whose grace never ended — because a release note that lists only additions hides exactly the history a security reader needs.

---

## Pages that deliberately do not exist

| Page | Why |
|---|---|
| `/security` | `docs/PLAN/20` § Deployment & Roadmap Placement puts the public trust page alongside Phase 5. Publishing one now would mean describing controls at a maturity the project has not reached. `/contact` carries the disclosure path in the meantime, which is the part `docs/PLAN/20` requires immediately. |
| `/pricing` | `docs/PLAN/20`: "Only if a commercial/paid tier exists; omit entirely otherwise." |

---

## What this audit cannot do

It confirms the pages as they stand today. `check-claims.mjs` checks structure, labels, webhook availability and SAML status and phase attribution. Other present-tense claims in prose still require review.

**Re-audit when**: a phase completes, a capability card is added or reworded, or `/security` is published. Update this file in the same commit as the copy change. A capability audit that lags the site by one release is a document describing a site that no longer exists.

**What the Phase 1 audit added to that list**: re-audit when a capability *ships*, not only when copy changes. Nobody edits a page to introduce the "still says planned" failure. It appears on its own, on the day a task is marked done, in a file nobody opened.
