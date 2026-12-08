# Auth Service — Full Plan

Three planning folders, kept deliberately separate since they answer different questions:

- **`docs/PLAN/`** (21 docs, `00`–`20`) — **how the system is built**: product scope, architecture, data model, API contract, backend/frontend architecture, public site architecture (`20-PUBLIC-SITE-ARCHITECTURE.md`), authorization (RBAC + multi-tenant delegation + ABAC), security baseline, threat model summary, testing, performance, observability, deployment, disaster recovery, roadmap, acceptance criteria, risk register, and a reusable feature-specification template (`19-FEATURE-SPECIFICATION-TEMPLATE.md`).
- **`docs/UI-UX/`** (22 docs, `00`–`21`) — **how the system is used and felt**: design direction, personas, journeys, information architecture, user flows, design system, visual language, component specs, page specifications (summary inventory in `08`, concrete deep-dive specs in `18`), interaction/motion/micro-interaction design, responsive behavior (concrete 12/8/4-column grid), accessibility, empty/loading/error states, form UX, mobile UX, UX acceptance criteria, a frontend implementation chain (`19`), and — new — the **public-facing site** (`20-PUBLIC-SITE-SPECIFICATIONS.md`: landing page, docs, about, changelog, security/trust page) plus its **content & copy strategy** (`21-CONTENT-AND-COPY-STRATEGY.md`: voice, messaging framework, and page-by-page copy blueprints with real example copy for the landing page, about page, docs, changelog, security page, and contact page).
- **`docs/SECURITY/`** (6 docs, `00`–`05`) — **how the system is attacked, protected, and verified**: asset & trust-boundary inventory, threat-actor profiles, a full attack-surface catalog (19 categories) each run through Asset → Trust Boundary → Threat Actor → Attack Surface → Attack Scenario → Impact → Likelihood → Mitigation → Detection → Response, detection/monitoring, incident response playbooks, and a verification/red-team plan scoped exclusively to this system's own authorized environments.

Plus two execution folders, which track how the plan becomes a system:

- **`TASKS/`** — **what to do next, in what order, and how to know it's finished**: task conventions and a global definition of done (`00-TASK-CONVENTIONS.md`), 177 individually-specified tasks across seven phase files following `docs/PLAN/16-IMPLEMENTATION-ROADMAP.md`'s phasing, plus `PHASE-F-FRONTEND-IMPLEMENTATION.md` — a parallel **track**, not a sequence position, covering every component and page of the console, hosted auth screens, and public site, with each page gated on the backend task that unblocks it. A progress board (`PROGRESS.md`) and a backlog of open questions and deferrals (`BACKLOG.md`) complete it. No task invents design — every one cites the plan document that already decided it.
- **`MEMORY/`** — **what was actually built, and why it ended up that way**: a change record per completed task (`records/`), an architecture decision log (`DECISIONS.md`), an internal changelog, and templates. A task is not done until its record exists.

Start with `docs/PLAN/00-PROJECT-CONTEXT.md`, then `docs/PLAN/01-PRODUCT-SCOPE.md`. To start building rather than reading, go to `TASKS/README.md` and `TASKS/PROGRESS.md`. For anything console-UI-related, start with `docs/UI-UX/00-DESIGN-DIRECTION.md`. For the public website (landing/docs/about), start with `docs/PLAN/20-PUBLIC-SITE-ARCHITECTURE.md` and `docs/UI-UX/20-PUBLIC-SITE-SPECIFICATIONS.md`. For security, start with `docs/SECURITY/00-ASSET-AND-TRUST-BOUNDARY-INVENTORY.md`. Every document cross-references the others it depends on inline.

**Note on the public site vs. the console**: these are two deliberately separate frontend surfaces (different audience, tech stack, and deploy cadence) — see `docs/PLAN/20-PUBLIC-SITE-ARCHITECTURE.md`'s comparison table. They share only the visual/brand language (`docs/UI-UX/06-VISUAL-LANGUAGE.md`), never a codebase.

## License

This project is licensed under the Apache License, Version 2.0. See [LICENSE](./LICENSE).

## For AI Coding Agents

**`CLAUDE.md`** and **`AGENTS.md`** at this repo's root give any coding agent (Claude Code, or any `agents.md`-compatible tool) a map of which document to read for a given task, the mandatory feature-specification workflow (`docs/PLAN/19-FEATURE-SPECIFICATION-TEMPLATE.md`), and a set of non-negotiable constraints (server-side authorization enforcement, no console-only shortcuts, no hand-written API reference docs, no marketing copy ahead of what's shipped, etc.) pulled directly from the plan. Keep both files in sync if either is updated.
