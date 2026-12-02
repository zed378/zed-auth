# P0-14 — Staging synced with `main`

Date: 2026-12-02. Result: staging runs `main` at `00075c1`.

## Before

`auth-state` intact, watchdog `healthy`, backups running nightly since 2026-11-26
and collected by the PC. Backend `zed-auth:main-8fbdb38`, schema 47.

## Done

1. Database and secrets backups run and verified (30 tables restored).
2. Checkout fast-forwarded; image `zed-auth:main-00075c1` built on the VM.
3. Migration run: none pending. Preflight container healthy, then rollout with
   `main-8fbdb38` as the rollback target. No restarts, no error lines.
4. `deploy/vm/watch/install.sh` re-run: installed scripts identical to the checkout.
5. Console and public site rebuilt locally and extracted over the existing
   directories (same inode), containers recreated.

## Verified

- Health, readiness, discovery, JWKS and SAML metadata answer 200; signing keys
  unchanged (one current OIDC, one current SAML).
- Console and public site answer 200, including the new guides; the landing page
  shows the delegation card as shipped.
- Phase 3 18, delegation 14 and SAML 39 acceptance checks passed; no fixtures left.
- Watchdog healthy; a new off-host archive was collected by the PC task.

## Notes

- The PC missed 2026-11-28 (switched off); the 7-day limit absorbs that.
- `~infra` holds four `tree-*.tgz` archives from earlier sessions; left alone.
- Telegram alerts are still not configured on the VM.
