# P0-14 — Staging synced with `main` (`bb9a21b`)

Date: 2026-12-03. Result: staging runs `main` at `bb9a21b`, after CI passed on that commit.

## Before

Backend `zed-auth:main-c28fe74`, schema 49, `auth-state` intact, watchdog `healthy`.

## Done

1. Database and secrets backups run and verified (32 tables restored, row counts match).
2. Checkout fast-forwarded; image `zed-auth:main-bb9a21b` built on the VM. No migration, no
   environment change, console and public site unchanged.
3. Preflight healthy with its known cleartext-SMTP warning, then rollout; watchdog scripts
   reinstalled, identical to the checkout.

## Verified

- Container healthy, no restarts, no error line or client-address warning at startup.
- Health, readiness, discovery, JWKS and SAML metadata answer 200; signing keys unchanged.
- Three failed logins sent from the VM host with IPv6 `CF-Connecting-IP` values, two in one
  /64 (one written expanded and upper case) and one in the next: counters
  `2001:db8:1:2::/64` with two failures and `2001:db8:1:3::/64` with one.
- The three audit events carry the full addresses in canonical form.

## Left behind

Three failed-login audit events from documentation-prefix addresses (`2001:db8::/32`) for
nonexistent `clientip-check-*@example.test` accounts; their counters expire on their own.

## Not done

No IPv6 request was sent from outside through Cloudflare; the social login quota was not
exercised (no provider is configured). Telegram alerts are still not configured on the VM.
