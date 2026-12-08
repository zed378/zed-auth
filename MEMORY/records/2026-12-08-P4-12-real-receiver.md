# P4-12: real-receiver integration tests and staging acceptance script

Date: 2026-12-08. Result: tests and script committed in `dce1918`; P4-12 stays WIP. Staging acceptance with a real public receiver is still open.

## What is in the commit

`backend/internal/webhook/receiver_integration_test.go` adds two integration tests against real Postgres and a real HTTPS receiver (`httptest` TLS server). Only the dial is redirected: the pinned production transport refuses loopback, which `webhook_test.go` tests separately. The receiver's TLS certificate is verified.

| Test | What it checks |
|---|---|
| `TestRealReceiverGetsOneSignedRedactedEventPerAuditWrite` | The audit write only queues; the worker sends one request. The v1 HMAC signature over `timestamp.body` verifies with the secret returned at creation. Timestamp, event type, event ID and content type match. Password and token values are absent from the body. The delivery log records delivered, 1 attempt, HTTP 204. Later passes do not redeliver, and organization B's worker sends nothing. |
| `TestRealReceiverFailuresStopAtTheBoundAndDisableTheEndpointOnce` | A receiver answering HTTP 500 gets exactly `MaxAttempts` requests (set to 3 in this test). The delivery is failed, the response body is not stored, the endpoint is disabled and the disable notice is sent once. A disabled endpoint receives nothing new. |

`scripts/acceptance-webhooks.sh` and `scripts/acceptance/webhooks` (a standard-library Go program with its own `go.mod`) run on the staging VM. They seed two prefixed organizations by SQL, sign in through the hosted flow and check:

- Registration of the allow-listed receiver and a secret returned only at creation, absent on readback.
- Refusal of 8 unsafe destinations: an unlisted host, HTTP, another port, URL credentials, IPv4 and IPv6 loopback, a private address and the metadata address.
- HTTP 404 for a bystander administrator's read, delivery-log read, patch, delete and list requests; the endpoint remains unchanged and is absent from the bystander's own list.
- Delivery of an invitation's `user.created` event with a 2xx response.
- With optional `HOOK_FAILING_URL`, failure after 8 attempts and a disabled endpoint; the operator is asked to check the staging mailbox for the notice.
- Delete answering HTTP 204, readback answering 404, and cleanup on exit with remaining counts printed.

`HOOK_RECEIVER_URL` must point to a public HTTPS receiver on port 443 that answers 2xx, with its host in `AUTH_WEBHOOK_ALLOWED_HOSTS`. The script does not verify the signature at the receiver; it tells the operator to check it. The integration test covers signature verification.

## Verification (2026-12-08)

These are supplied results from the earlier work, checked against the commit and current files; they were not rerun for this records update.

- Backend: `go vet` clean; `go test -tags integration ./internal/webhook/...` passes against Docker.
- Mutation check: changing the signature separator in `delivery.go` makes the first test fail at the signature assertion. The change was reverted; the current separator is `.`.
- Acceptance script: `bash -n` and the Go program's `go vet` pass.
- An earlier session's local dry run against the Compose stack reported 21 passed, 1 failed. The failure was real delivery without a reachable receiver. This was not staging acceptance.

## Still open

The project owner needs to run the script on staging with a real receiver and check the receiver's signature. That evidence is needed before P4-12 can move toward DONE; status remains WIP.

Separately, `backend/go.mod` is not tidy on `main`: the supplied `go mod tidy` result adds `golang.org/x/net v0.60.0` as a direct requirement. It is currently marked indirect on `main`, while a backend test imports `golang.org/x/net/html`. This is pre-existing and was not changed here.
