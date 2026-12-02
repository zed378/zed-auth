# PF-33: User detail Sessions tab

Comparison against the PF-33 card and the Sessions worked example in UI-UX/19. Initial status describes the existing screen; outcome records this change. Evidence is limited to the requested screen, component tests and generated sessions contract. No backend or API changes.

## PF-33 steps

| Item | Initial status | Evidence and outcome |
| --- | --- | --- |
| 1. Secondary per-row revoke, single click, optimistic removal, rollback, spinner at constant width, inline error | Missing: visible pending spinner | `SessionsTab.tsx` already removes query-cache rows in `onMutate`, restores them in `onError`, and renders the error beside the restored action. `sessions.test.tsx` exercises a deferred failed DELETE without a dialog. The loading button disappeared along with its row. Pending feedback now uses the same Button with its Revoke label outside the removed row. No new styles. |
| 2. Device-specific accessible name | Met | Row buttons use `Revoke session on ${deviceOf(row)}`. The names and absence of bare Revoke accessible names are asserted in `sessions.test.tsx`. |
| 3. Device, coarse location, created, relative last active | Missing: relative time | Existing columns use `device`, `location`, `created_at`, `last_active_at`; location falls back to Unknown. Last active previously used absolute `when()`. Added relative seconds/minutes/hours/days with component fixtures. Created remains absolute. |
| 4. This device marker and protection | Missing: specified marker | Existing current-session confirmation explains sign-out and Cancel sends no DELETE. Changed This session to This device; the component test asserts the marker. Protection is retained. |
| 5. Prominent revoke-all-others preserves current | Met | Separate primary Button calls POST `/v1/me/sessions/revoke-others`; generated contract explicitly preserves the caller's current session. Existing component test checks the returned count announcement; only-current test checks disabled state. |
| 6. No other sessions versus no sessions | Met for a normal self response | With the current session present and no others, the screen says No other active sessions. Member collections use the collection boundary's No active sessions yet. Existing sessions and usersecurity state tests cover both. A self response with zero sessions violates the card's current-session assumption; no current session is fabricated. |
| 7. Single mobile tap target | Met structurally; viewport verification missing | Each row has one native Button and no alternate mobile action. Existing Table and wrapping token classes are retained; shared Table visibility rules were not inspected outside the requested read scope. No mobile browser run in this task. |

## Worked example: all twelve rows

| Chain row | Initial status | Evidence and outcome |
| --- | --- | --- |
| Design | Met | Existing secondary Button inline with each row action. No visual redesign. |
| Component | Met | Existing Button, Table, Badge, ConfirmDialog and CollectionStateBoundary are reused. |
| State | Missing: observable pending action | Default, removed and inline-error states exist. Pending feedback now survives optimistic row removal. Deferred-response test checks disabled busy button and its removal after failure. |
| Interaction | Met | Non-current sessions revoke on one click without a modal. Existing optimistic rollback test checks before and after the deferred response. Current-session confirmation is the deliberate protection required by card step 4. |
| API dependency | Met | Member DELETE matches the worked example; self uses the generated `/v1/me/sessions/{session_id}` operation. Lists collect pages. No contract changes. |
| Loading | Missing: spinner removed with row | Existing `loading` prop was on a row no longer rendered. Pending action uses existing Button loading behavior with unchanged Revoke content to retain its intrinsic width. Actual pixel width needs browser verification; component tests do not claim geometry. |
| Error | Met | `onError` restores the row, renders role=alert beside its enabled retry button. Existing deferred error test checks both. List errors retain last-known data and offer Try again in `usersecurity.states.test.tsx`. |
| Empty | Met | Row action itself has no empty state. Tab-level cases are covered by PF-33 step 6 above. |
| Permission | Missing: full role visibility verification | Generated contract restricts member sessions to ORG_ADMIN and self sessions to their owner. The component waits for identity and suppresses data/actions after read HTTP 403; state tests cover denial. Parent routing and role hierarchy are outside the requested read scope, so ORG_OWNER inheritance and proactive hiding from all other roles are not certified here. |
| Responsive | Met structurally; viewport verification missing | Same native Button and callbacks at all widths; existing wrapping classes and Table used. No mobile viewport run. |
| Accessibility | Met | Device-specific names and real disabled Buttons; existing axe assertion covers the ready screen. This device text makes current status explicit. Busy pending action is device-specific. |
| Test | Met for component rollback; E2E verification missing | Existing deferred rollback test plus new time/marker/pending assertions. `console/e2e/sessions.spec.ts` is supplied as existing by the task; it is not read, changed or executed here. Flow 4 E2E remains for the integrator. |

## Definition of Done

| Item | Initial status | Outcome and evidence |
| --- | --- | --- |
| Matches all twelve worked-example rows | Missing | Visible gaps addressed as above. Full role visibility, browser geometry/mobile and E2E remain verification gaps. |
| Screen-reader label disambiguates sessions | Met | `sessions.test.tsx` checks distinct Chrome/Windows and Safari/iOS accessible names. |
| Optimistic rollback component test | Met | Deferred DELETE checks removal before response, restored row/error and enabled retry after failure. |
| Current session clearly marked and protected | Missing: specified copy | This device assertion added; existing confirmation/cancel test verifies accidental click sends no DELETE. |
| Flow 4 end-to-end | Missing: execution evidence | Existing E2E file reported by task. Not run here; integrator owns final verification. |

## Contract limitations

`Session.location` is nullable: the generated contract supplies a coarse city/country only when deployment geolocation exists. Unknown is retained for null; no location is invented. Device browser/OS may also be null, with existing Unknown device fallback. A deployment without location data cannot show a real coarse location without upstream support.

## Regression evidence

The marker assertion fails against the original This session badge. Each relative-time case supplies a known age and a literal expected phrase; the original absolute formatter fails all four cases. The deferred revoke test now requires a visible disabled busy action after row removal, which the original component lacks. It runs for both self and member scopes; the member fixture has a single row, so reverting the boundary's pending count hides progress and fails that case. Removing rollback or its inline alert fails the original assertions in that same test. Tests use the real screen and components with only HTTP/auth boundary stubs. Spinner rendering and width are delegated to the existing Button; no pixel geometry is asserted in jsdom.

## Verification results

Commands ran from `console/` with the required `rtk` prefix. No install, commit, push, branch or git configuration changes.

| Command | Result |
| --- | --- |
| `rtk npm run test -- src/pages/sessions.test.tsx src/pages/usersecurity.states.test.tsx` before implementation | Exit 1: 6 expected failures (marker, pending action, four relative-time cases); 16 passed. |
| Same command, first implementation run | Exit 1: 21 passed, one failure from an incorrect test assumption that the shared Button spinner is an SVG. Removed that representation-specific assertion; retained disabled, aria-busy and label checks. |
| Same command, final run | Exit 0: 2 files passed, 23 tests passed. Non-fatal jsdom warning from axe: HTMLCanvasElement getContext is not implemented without the optional canvas package. No dependency added. |
| `rtk npm run lint` | Exit 0. |
| `rtk npm run typecheck` | Exit 0. |

Open for the integrator: Flow 4 E2E execution, mobile/constant-width visual verification, full role-visibility verification and final acceptance checks. Live location remains deployment-dependent as specified by the existing API.
