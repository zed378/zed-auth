# PF-49 / BL-15 — The console reads manager roles from the API

Date: 2026-12-29. Result: the console's role gate works again. Not deployed.

## Decisions (project owner, 2026-12-29)

1. Roles come from `GET /v1/me/organizations`, not from the access token. The token claim
   carries no organization, so it cannot say where a role applies.
2. `PROJECT_OWNER` and `PROJECT_GRANT_OWNER` screens are deferred (`BL-16`).

## Changed

Effective roles are those listed for the active organization, plus `INSTANCE_OWNER` from any
entry. A gated route shows a loading state until they arrive, an error with retry if the first
lookup fails, and a refusal without mounting the page. Token role parsing is removed.

The API remains the control; this changes what the console shows.

## Verified

Typecheck, lint and build pass. 975 unit tests pass: 970 in one full run, and 5 that hit a
worker start failure or a 5 s timeout on this machine passed when their files ran alone.
The implementing agent reported that bypassing the gate makes the refusal test fail.

## Not done

Playwright was not run locally; CI on the pull request runs it.
