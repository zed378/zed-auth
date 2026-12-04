# Capability audit — PF-54

Reviewed 2026-12-04 against `TASKS/PROGRESS.md`, the bilingual public-site
spec (`docs/superpowers/specs/2026-12-04-bilingual-public-site-design.md`),
`docs/UI-UX/21` Content Governance, and `docs/self-hosting.md`.
This manifest covers the new landing pages `/` and `/id/`. It does not claim
that the mechanical landing audit verifies every other documentation page.

## Status table and capability panels

Both locales must contain exactly one status table with all eight rows.
The checker reads the status column of each prerequisite on the board, accepts
only DONE as shipped, and rejects missing or unrecognized task rows. WIP is
unavailable even when the implementation exists. Labels are checked in both
directions: a shipped capability cannot still be described as planned.

| Capability (English / Indonesian) | Current label | Required tasks |
|---|---|---|
| OIDC single sign-on / Single sign-on OIDC | Shipped / Sudah tersedia | P1-06, P1-07, P1-12, P1-18, P1-19, P1-26 |
| REST management API and RBAC / REST management API dan RBAC | Shipped / Sudah tersedia | P1-15 through P1-20 |
| Project Grants | Shipped / Sudah tersedia | P4-01 through P4-06 |
| SAML 2.0 | Shipped / Sudah tersedia | P4-07 through P4-09 |
| Social login / Login sosial | Not available yet / Belum tersedia | P4-10 and P4-11 |
| Account linking / Penautan akun | Not available yet / Belum tersedia | P4-11 |
| Webhooks / Webhook | Not available yet / Belum tersedia | P4-12 |
| Attribute-based policies / Kebijakan berbasis atribut | Conditional / Bersyarat; explicitly unavailable | P4B-00 through P4B-07 |

SSO requires registered applications and integration. Delegation supports role
management and live authorization checks, but partner users cannot sign in to
the granting organization's applications and delegated roles do not appear in
issued access tokens (ADR-025). The delegation panel must retain this limitation
in both languages. SAML is Phase 4 work, not Phase 1; Single Logout is unsupported
and IdP-initiated sign-in requires explicit opt-in.

The hero retains its honest status: Phases 1 to 3 are built and running, with
no hosted signup. The primary action opens the self-host guide; the secondary
opens the quickstart. Neither is a hosted registration offer.

## Self-hosting claims

The supplied Compose stack is for local development. The operator supplies TLS
termination and deployment-specific credentials. There is no supplied production
Compose profile, TLS configuration, supported Compose backup/restore command,
or tested Compose restore runbook. Operations copy describes operator duties,
not bundled tooling or a verified capacity/high-availability guarantee.

After migrations, `bootstrap-admin` creates the first administrator on an empty
database using the schema-owner credential. Its one-time link sets the password;
the guide describes console setup and the default MFA requirement. Bootstrap
cannot add another administrator to an existing deployment. The landing FAQ and
requirements now point to this procedure rather than implying manual provisioning
is the only path. Bootstrap does not add a manager-role management API.

## Enforcement and proof

`npm run check:claims` audits `build/index.html` and `build/id/index.html`, then
automatically runs its negative self-test. `node scripts/check-claims.mjs
--self-test` explicitly invokes the same audit and proof. No package script
change is needed: self-tests are unconditional in the existing npm command.

The audit rejects missing table/section/rows/statuses, status/board disagreement,
missing honesty or delegation limitations, and unfinished-feature mentions
outside the exact reviewed unavailability rows, API limitation, and project
note. That closed vocabulary also covers hidden SSR panels and attribute/URL
mentions, so new wording requires review rather than silently passing a
heuristic availability detector. Removing a known sentence does not license
an additional overclaim elsewhere.

There are no testimonials, customer logos, adoption metrics, or endorsements.
The checker rejects social-proof phrases, numeric adoption claims, quote blocks,
and testimonial/logo markers, including image attributes. Human review remains
necessary for novel paraphrases, factual claims about shipped behavior, and
claims on pages outside these two landing pages.

Self-tests start from each real built page, require a passing baseline, and
independently mutate every capability status and row, unfinished-feature prose
and attributes, mandatory limitations, table/section markup, and fabricated
social proof. Each mutation must change the input and fail the relevant rule;
an unrelated error is not accepted as proof. Board downgrades are also tested.
Re-audit this manifest and checker whenever copy, status, or prerequisites change.
