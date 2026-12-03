# P1-13 — Trusted client address behind the proxy (`BL-05`)

Date: 2026-12-03. Result: code and deploy files ready; **staging not yet configured**, so
`BL-05` stays open.

## Found

`BL-05` called the fix configuration only. It was not: neither VM Compose file passed
`AUTH_CLIENT_IP_HEADER` or `AUTH_TRUSTED_PROXY_CIDRS` to the service, so setting them in
the environment file changed nothing. The CIDR it suggested, `172.16.0.0/12`, would also
trust every container on the host.

## Changed

- Both VM Compose files pass the two settings through, empty by default.
- Startup logs a distinct error for a header without CIDRs, CIDRs without a header, and
  CIDRs none of which parse.
- The login handler has no second reading of `RemoteAddr`; a test refuses any new one
  outside the resolver.
- Router-level tests drive the per-IP bound through trusted and untrusted peers and
  malformed headers.
- The watchdog alerts when the header is set without CIDRs, or, for `CF-Connecting-IP`,
  when no trusted range contains the service network's gateway.
- The Compose render check covers both settings; README and `env.example` explain them.

## Verified

- Backend integration suite (38 packages) and `gosec` at gate settings.
- Mutations: dropping the peer-trust check, ignoring the header, taking the first item of
  a list and adding a stray `RemoteAddr` read each fail a test.
- Watchdog suite 60/60 in a Linux container; disabling the gateway check fails one.
  `shellcheck -S warning` clean.
- Removing one variable from a Compose file fails the render check.

## Open

Staging: set `AUTH_CLIENT_IP_HEADER=CF-Connecting-IP` and the gateway `/32`, recreate the
service, re-run the watchdog installer, and confirm from outside that two addresses get
separate counters. The gateway is not pinned. Related gaps: `BL-10`, `BL-11`, `BL-12`.

Backend written by an `agy` agent, deploy files by a Codex session; verification and fixes
by the orchestrator.
