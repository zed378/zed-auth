# PF-16 — Global Search failure recovery

Status: focused implementation complete; Phase F acceptance remains open. This continues the existing PF-14 search without adding endpoints or changing authorization behavior.

References: `docs/UI-UX/08-PAGE-SPECIFICATIONS.md` cross-screen requirements, `09-INTERACTION-DESIGN.md` Error Recovery, `14-EMPTY-LOADING-ERROR-STATES.md` error treatments and state priority, and `12-RESPONSIVE-BEHAVIOR.md`.

| Chain step | Implementation |
|---|---|
| Design | Existing search modal and shared neutral error treatment; error copy gives recovery guidance. |
| Component | `GlobalSearch`, `Modal`, shared `ErrorState`. |
| State | A definitive directory failure wins over another directory still fetching. Search results remain unavailable until the current query succeeds. |
| Interaction | Try again refetches only failed, idle directory requests; it does not reopen the dialog, replace the text, reload the page, or repeat successful requests. |
| API Dependency | Existing generated reads of administered organizations, org-scoped projects and users, and existing exact-ID detail lookups. |
| Loading | Existing delayed search announcement remains for genuine pending work; no simultaneous searching announcement once a request has definitively failed. |
| Error | Shared network/server/permission guidance is outside the result listbox. Server internals are not rendered. |
| Empty | Existing no-matching-resources state only appears after all current search requests succeed. It never replaces a failed or pending search. |
| Permission | Existing role gates and ID lookup 403/404 indistinguishability remain. Directory permission errors use shared access guidance with no retry, and stale matches stay hidden. |
| Responsive | Existing centered, scrollable `max-w-lg` modal; input, banner and results stack across its full content width. No page-grid region is added: the overlay sits above all 12 desktop or 8 tablet columns; underlying mobile scope and unsupported-width boundary are unchanged. |
| Accessibility | Error uses an alert and a labelled native retry button. Search combobox/listbox semantics and existing focus/keyboard behavior are preserved. |
| Test | `src/app/shell/GlobalSearch.states.test.tsx` covers failure-over-loading, failed-request-only retry/input preservation, permission denial after cached matches, and network guidance; existing GlobalSearch/searchResults regressions cover keyboard behavior and ID lookup privacy. |

All four new regressions failed against the previous implementation. They specifically exposed the absent alert during a sibling request, absent retry action, generic permission handling and generic network handling.

Browser layout, live API and assistive-technology acceptance remain pending. No claim of full Phase F completion.
