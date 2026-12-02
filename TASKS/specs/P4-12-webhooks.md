# P4-12 — Webhooks for Important Events

**Status:** implementation in progress · **Owner:** Phase 4
**References:** `TASKS/PHASE-4-ENTERPRISE-INTEROP.md` P4-12; `docs/PLAN/04-DATA-MODEL.md`; `docs/PLAN/05-API-CONTRACT.md`; `docs/SECURITY/02-ATTACK-SURFACE-AND-SCENARIOS.md` §7; `docs/PLAN/13-OBSERVABILITY.md`

## Objective and actors

Organization administrators register HTTPS endpoints for the six P4-12 event
types. The service queues tenant-scoped, redacted audit events transactionally,
then a background worker delivers signed, timestamped JSON without doing
network I/O on the originating request. An organization administrator can
inspect delivery status, but cannot inspect another tenant's endpoints or
delivery records.

## Security and data-model decisions

The task card's initial `secret_hash` cannot produce an outgoing HMAC. This
feature therefore stores the endpoint signing secret as AEAD ciphertext in
`secret_encrypted`, using a 32-byte deployment key resolved through the
existing secret resolver. The key is never stored in PostgreSQL; endpoint
secrets are generated server-side, shown once at creation, and never returned
from list or detail operations. If the deployment key is absent or invalid,
creation and delivery fail closed. Existing ciphertext is bound to its
endpoint id as AEAD associated data.

The `events` parent table is partitioned and keyed by `(id, created_at)`, so a
single-column foreign key from deliveries to `events.id` is invalid. Delivery
rows hold `(event_id, event_created_at)` and use that composite reference where
partition retention allows. If retention requires dropping event partitions
first, the migration must explicitly detach/expire dependent delivery rows
before dropping a partition; it must not silently weaken tenant constraints.

The outbound policy uses exact-host allow-list entries, HTTPS/443 only,
rejects credentials/fragments/redirects, rejects any private, loopback,
link-local, multicast, reserved or unspecified DNS answer, and re-resolves and
pins the destination address at connection time with proxy environment
variables disabled. Allow-list configuration must be explicit and must not
accept wildcard hosts.

## Required behavior

- Registration validates URL policy and event subscriptions; secrets have at
  least 256 bits of entropy.
- Event fan-out is committed with the audit row. Delivery work is asynchronous
  and is safe to retry after process restarts.
- Each attempt signs `timestamp + "." + exact request body` with HMAC-SHA256;
  the receiver gets event id/type, timestamp and versioned signature headers.
- Delivery attempts are bounded, exponentially delayed, rate-limited per
  endpoint and visible in a tenant-scoped delivery log. Repeated failures
  disable the endpoint and create an organization notification/audit event.
- Payloads include only the redacted event envelope and never tokens,
  passwords, or raw authorization attributes. No response body, signing key,
  or full destination URL is written to logs.

## Abuse cases and verification

Test public-to-private DNS rebinding between registration and connection,
mixed public/private DNS answers, loopback/private/link-local IPv4 and IPv6,
cross-tenant endpoint/delivery reads, sensitive nested payload redaction,
bounded retries, duplicate event fan-out, and a receiver response containing a
secret. The worker must demonstrate that failed or slow destinations cannot
block the source request and cannot create unbounded work.

## Decisions since

ADR-031: the deactivation event is published as `user.deactivated`; a disabled
endpoint is announced by audit event and by mail to the organization's active
owners and administrators; deleting an endpoint removes its delivery log. The
allow-list is configured with `AUTH_WEBHOOK_ALLOWED_HOSTS`; empty means no endpoint
can be registered.

Owner decision, 2026-12-02: an organization holds at most 20 endpoints, configurable
with `AUTH_WEBHOOK_MAX_ENDPOINTS` (1 to 100). The endpoint list is cursor-paginated.
