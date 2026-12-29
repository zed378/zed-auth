# P0-14 — Staging synced with `main` (`bfcb2b4`)

Date: 2026-12-29. Result: staging runs backend, console and public site from `main` at
`bfcb2b4`, after CI passed on that commit. This includes the SAML signing fix
([record](./2026-12-28-P4-15-coverage-gaps.md)).

## Before

Backend `zed-auth:main-4f47124`, `auth-state/.env` present, watchdog `healthy`.
No migration and no configuration change between the two commits.

## Done

1. Database backup run and verified (32 tables restored, row counts match); secrets backup
   verified (4 secret files).
2. Image `zed-auth:main-bfcb2b4` built on the VM and rolled out. The previous `.env` is in
   `auth-state/backups/env-before-bfcb2b4`.
3. Console and public site built locally and extracted over the mounted directories. The
   previous files are in `auth-state/backups/artifacts-{console,site}-before-bfcb2b4.tgz`.

## Verified

- Health, readiness, discovery, JWKS and SAML metadata answer 200; no restarts.
- Acceptance suites against the running service: phase 3 18/18, delegation 14/14, SAML 39/39,
  with their fixtures removed.
- One error line during the suites: a revoked refresh-token family after a replayed token.
- Console index and bundle answer 200; all 176 earlier public-site pages answer 200, and the
  Indonesian pages under `/id/` are served.
- Watchdog `healthy`.

## Not done

The SAML signature was not checked on staging with an independent service provider (CI does
that check). No screen was exercised signed in through a browser. The public site's canonical
URL is still the build default. Backups on the VM are still local only, apart from the secrets
copy collected by the PC.
