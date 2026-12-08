# Bilingual public site and self-hoster landing page (PF-54)

## Intent

The landing page is redesigned so that a DevOps engineer or self-hoster finds the
project credible. The current page reads as plain and uniform, shows no product,
and is dense with text. The whole public site becomes bilingual: English and
Indonesian.

## Goals

- English (default) and Indonesian (`/id/`) for the landing page, navbar, footer,
  every site component, all hand-written documentation, about, contact and
  changelog.
- A landing page in an editorial-technical style for self-hosters.
- A self-host guide, which becomes the primary call to action.
- An Apache-2.0 `LICENSE` at the repository root.

## Non-goals

- The console and the hosted login pages stay as they are.
- The generated API reference stays in English: it comes from
  `openapi/openapi.yaml` and is never hand-written. Only the surrounding site
  chrome is translated.
- The archived `1.0` placeholder docs snapshot is not translated.
- No product comparison section and no endpoint table on the landing page.

## Constraints

- Only shipped capabilities are described as available, in both languages.
- No invented testimonials, logos, numbers or people. "About" describes the
  project and names no person.
- Brand colour tokens stay shared with the console; `--color-danger` stays
  reserved for destructive actions. WCAG 2.1 AA in light and dark.
- Diagrams, requirements and commands use only what the public repository
  contains (`deploy/docker-compose.yml`, `deploy/README.md`,
  `deploy/SECRETS.md`). No staging or production topology, addresses or paths
  (`docs/PLAN/20` § What Never Gets Published).
- No third-party requests from the site; fonts are served by the site.

## Approaches

| | Docusaurus i18n (picked) | Separate `/id` page |
|---|---|---|
| Scope | Whole site, docs included | Landing only |
| Cost | Longer builds; search and checks must cover both locales | Manual language links and SEO tags |

The owner picked Docusaurus i18n because components and documentation must both
be bilingual.

## Landing page

Dials: ENERGY 2, RHYTHM 3, MOTION 1. Sections alternate light and dark.

1. Light. Headline "One login. Every app. Full control over who can do what.",
   a subheadline that says the service runs on your own servers, primary button
   "Self-host guide", secondary "Quickstart", the honest status line, and an
   interactive deployment diagram. Selecting a component shows what it does, its
   port and what it stores. No automatic animation. Below the tablet breakpoint
   the diagram is laid out vertically.
2. Dark. Capability tabs: single sign-on, REST API, delegation, SAML, with real
   screenshots of the hosted login page and the console. Panel text is present
   in the server-rendered HTML.
3. Light. Requirements and copyable install commands taken from the repository.
4. Dark. Backup, restore and upgrade.
5. Light. Security model, at the summary level `docs/UI-UX/21` allows.
6. Dark. Status and roadmap, including what is not available.
7. Light. Self-host FAQ, then a short project note.
8. Dark. Closing call to action.

Typography: headings in Source Serif 4, body in the system sans stack. The theme
follows the visitor's system setting and keeps the switch. Blue is the accent
only.

## Documents this amends

`docs/UI-UX/20` and `docs/UI-UX/21` name "Get Started" to the quickstart as the
primary action and describe an English-only page. They are amended to match the
owner's decisions above.

## Translation rules

- One Indonesian file per English file, same relative path, under
  `public-site/i18n/id/`.
- Every heading keeps an explicit `{#english-anchor}` so links resolve in both
  locales.
- Code blocks, commands, endpoint paths, identifiers, scope and role keys are
  copied byte for byte.
- Product and protocol terms stay in English where Indonesian developers use
  them (token, client, redirect URI, grant, tenant).
- A translation never claims more than its source.
- A check fails the build when a file, anchor or code block differs between
  locales.

## Done when

`npm run check` passes for both locales, the checks can be shown to fail, the
self-host guide's commands have been run from a clean checkout, and the landing
page has been looked at in a browser at 320, 375, 768 and 1280 px, both themes,
keyboard only.
