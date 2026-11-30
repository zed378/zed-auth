# P4-12 partial implementation — webhook security primitives

Implemented the reusable outbound-delivery security core in
`backend/internal/webhook`: exact-host allow-list policy, HTTPS/443-only
validation, private/reserved address rejection, DNS re-resolution and pinned
dials, proxy bypass, disabled keep-alives and redirect refusal. Delivery
requests use a timestamped HMAC-SHA256 signature, recursively redact sensitive
payload fields, avoid retaining response bodies, and define a bounded retry
schedule. `SecretBox` encrypts endpoint signing keys with AES-256-GCM and binds
ciphertext to the endpoint id.

P4-12 is not complete. This change does not yet add endpoint/delivery
migrations, transactional outbox fan-out, queue worker, management API, delivery
log, rate limiting, or sustained-failure notification. The schema/crypto
deviations and deployment allow-list requirement are recorded in
`TASKS/specs/P4-12-webhooks.md`. No API contract or deployment setting was
invented in this partial change.

Validation: `cd backend && go test ./internal/webhook` passed, including
DNS-rebinding, internal-address, payload-redaction, HMAC, encryption, and retry
checks.
