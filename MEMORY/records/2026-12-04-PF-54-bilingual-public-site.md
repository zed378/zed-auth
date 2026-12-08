# PF-54 — Bilingual public site and self-hoster landing page

| | |
|---|---|
| **Date** | 2026-12-04 |
| **Task** | [PF-54](../../TASKS/PHASE-F-FRONTEND-IMPLEMENTATION.md#pf-54--bilingual-public-site-and-self-hoster-landing-page) |
| **Phase** | Phase F |
| **Surface** | public-site, docs |
| **Author** | Records maintenance; verification supplied by task handoff |
| **Commits / PR** | `git log main..HEAD`: `cad5b83` design, `be235e5` foundation, `e9d3754` guide/license, landing and translation commits, `44c5421` bilingual claim audit; no merge to main or deployment |
| **Status** | Partially completed — **WIP**, not DONE |

## What Changed

The branch implements English and Indonesian public-site content and a landing page for self-hosters, together with self-host instructions and the repository license. The [design](../../docs/superpowers/specs/2026-12-04-bilingual-public-site-design.md) is the authority for scope and remaining acceptance.

## Why

Self-hosters need a deployment entry point and matching documentation in both languages. The work follows `docs/PLAN/20-PUBLIC-SITE-ARCHITECTURE.md` and the public-content constraints in `docs/UI-UX/20-PUBLIC-SITE-SPECIFICATIONS.md` and `docs/UI-UX/21-CONTENT-AND-COPY-STRATEGY.md`.

## How

The approved design uses Docusaurus i18n with English as default and Indonesian under `/id/`, translating site chrome and hand-written documentation. The generated API reference remains in English. Locale parity and claim checks support the content boundary; passing them does not establish rendered accessibility or visual acceptance.

## Files and Components Touched

| Path | Change |
|---|---|
| `public-site/` | Bilingual foundation, landing sections, translations, self-host guide and bilingual claim audit recorded in branch history |
| `LICENSE` | Repository license introduced with self-host guide work |
| `docs/superpowers/specs/2026-12-04-bilingual-public-site-design.md` | Approved design and acceptance requirements |
| `TASKS/`, `MEMORY/`, `scripts/hooks/commit-msg` | This records task: card, board, records/index/changelog, linked MFA decision and documented ID range only |

## Decisions Made

The design records the owner's Docusaurus i18n choice. This records task makes no new design or security decision. [ADR-036](../DECISIONS.md#adr-036--first-administrator-mfa-enrolment-timing) was accepted on 2026-12-04: the bootstrap owner enrols MFA at first sign-in, implemented by `3c9c8d9`.

## Deviations from the Plan

The design explicitly records its primary-action and bilingual amendments to the public-site specifications. The original MFA finding was that the first administrator could sign in during the organization mandate's 14-day grace period (`authn.MFAGracePeriod`); enrolment after the grace period was verified by backdating. With the default mandate, `3c9c8d9` enforces first-sign-in MFA enrolment for the bootstrap owner, without the organization grace period, and adds `TestBootstrapA12MFARequiredAtFirstSignIn`. Both self-host guides (`e7cb535`) and the code now agree; clean Compose acceptance remains outstanding.

## Tests Added

The branch includes locale parity and bilingual claim-check work. **Supplied verification, not rerun by this records task:** both locales build and the site checks passed before screenshots. No later screenshot or browser acceptance is inferred.

## Abuse Cases Covered

The design requires both locales to avoid unshipped capability claims and private deployment information, and to preserve commands and anchors. No new authentication endpoint is introduced by the site work; no new security-control verification is claimed. Applicable references remain `docs/SECURITY/02-ATTACK-SURFACE-AND-SCENARIOS.md` and `docs/PLAN/10-THREAT-MODEL.md`.

## Definition of Done Verification

- [x] Supplied both-locale build and site-check result recorded, explicitly before screenshots.
- [ ] Browser, breakpoint and keyboard review — not done.
- [ ] Design acceptance at 320, 375, 768 and 1280 px in both themes, keyboard only, with the design's screenshot requirement reviewed.
- [ ] Self-host guide commands verified from a clean checkout; `make` and a production profile are not covered.
- [x] MFA guide mismatch resolved with P5-17 through ADR-036, accepted on 2026-12-04; `3c9c8d9` and both self-host guides (`e7cb535`) agree.
- [ ] Remaining design and global DoD, including applicable CI checks and automated check-failure demonstrations, established with evidence.
- [ ] Merge to main and deployment — neither has happened.

No DoD item is waived. Earlier PF-44 verification is not reused as PF-54 browser acceptance.

## What Did Not Work

Before `3c9c8d9`, the self-host guide overstated first-sign-in MFA enforcement. The supplied site checks stop before screenshots and do not establish the outstanding browser, breakpoint or keyboard review.

## Follow-Ups and Open Questions

Finish PF-54's unchecked acceptance items and P5-17's clean Compose acceptance of first-sign-in MFA enrolment. Task cards and [PG-26](../../TASKS/BACKLOG.md) retain the follow-ups; nothing is merged to main or deployed.

## What to Watch

Locale builds can pass while navigation, focus or responsive layout fails in a browser. Keep both languages' claims tied to shipped capabilities and distinguish a tested local Compose flow from production-profile or deployment acceptance.

## Update 2026-12-04

ADR-036 is accepted (first-sign-in enrolment) and both self-host guides were updated to match. Outstanding: clean Compose acceptance, the API reference screenshot, the site check after the latest merges, and the browser, breakpoint and keyboard review. The task stays WIP.
