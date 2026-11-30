# PF-16 — Personal account profile states

References: `docs/UI-UX/14-EMPTY-LOADING-ERROR-STATES.md`, `09-INTERACTION-DESIGN.md`, `13-ACCESSIBILITY.md`, `16-MOBILE-UX.md`; task PF-16. Existing `/v1/me` capability only.

| Step | Implementation |
|---|---|
| Design | Existing Profile, Password, MFA and Sessions sections retain their order and single-column layout. |
| Component | `AccountPage.tsx` uses shared `LoadingRegion`, `Skeleton`, and `ErrorState` for the singleton profile read. |
| State | Profile loading, transient failure, permission denial and ready data are explicit; failure with cached data keeps last-known profile details. |
| Interaction | Profile retry invokes only `me.refetch()`; refreshing does not unmount an existing password form or discard its mounted draft. |
| API Dependency | Existing generated-client `GET /v1/me`; HTTP 403 maps through shared `asFailure`, including unknown gateway error codes. No backend or contract change. |
| Loading | Announced busy region contains three skeleton label/value rows matching the profile structure. No profile values or password-policy defaults appear before a successful read. |
| Error | Network and service failures have distinct shared recovery copy. Cached profile details stay visible with an explicit last-known notice; an initial failure shows no invented profile. |
| Empty | Not applicable: the singleton account response is not a collection. Nullable display name retains the existing dash; it does not trigger a collection empty state. |
| Permission | Denial hides cached email, name, organization and policy/password controls, omits server detail and offers administrator recovery without retry. The password form unmounts, discarding its memory-only draft. Independent MFA and Sessions sections keep their own reads and states. |
| Responsive | Existing fluid, single-column mobile layout retained; long profile values continue to wrap. No additional breakpoint or width restriction. |
| Accessibility | Busy state is announced; failure and permission messages use shared alerts; retry is a native shared button. Existing profile heading and description-list semantics are preserved. |
| Test | `account.states.test.tsx` exercises pending/no-empty flash, server and network retry, stale details and password-draft retention, uncached/cached HTTP 403 with unknown error code, local retry isolation, and draft removal on denied refresh. Existing `account.test.tsx` covers password behavior and axe. |

PF-16 remains WIP. Fetch-backed component tests do not establish live API, device layout, or manual assistive-technology acceptance.
