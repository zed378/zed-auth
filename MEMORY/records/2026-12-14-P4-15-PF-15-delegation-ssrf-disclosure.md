# P4-15 (parts 1 and 2) and PF-15: delegation races, webhook SSRF, progressive disclosure

Date: 2026-12-14. Commits: `39ba629`, `9c8744b` (P4-15), `23eb72d` (PF-15). P4-15 stays WIP; PF-15 moves to REVIEW. Not deployed.

P4-15 was started before its dependencies are DONE: P4-10, P4-11 and P4-12 wait on staging acceptance, and these tests do not depend on it.

## P4-15: delegation (`backend/internal/projectgrant`)

- All 225 combinations of granted and requested roles over four roles, through the assignment API. The expectation is plain set arithmetic in the test.
- Assigning and replacing a delegated role against a revocation, in both orders. The test holds one transaction open and confirms the wait in `pg_locks` before it continues.
- Two concurrent grants to one organization: one wins, the other gets the conflict error.
- No production defect found. Removing `FOR SHARE` from the grant read turns both write-first races red.

## P4-15: webhook SSRF (`backend/internal/webhook`)

**Defect found and fixed.** The address policy accepted IPv6 ranges that are not public: NAT64, 6to4, Teredo, IPv4-compatible and IPv4-translated addresses, which can carry an internal IPv4 address, and site-local, discard-only, benchmarking, `3fff::/20` and `5f00::/16`. It also accepted a 6to4 literal with a zone, because `netip.Prefix.Contains` is false for zoned addresses. Exploiting it needed an allow-listed host to resolve to such an address. IPv6 destinations must now be inside `2000::/3` and outside the special-purpose ranges.

Consequence: on an IPv6-only network that reaches IPv4 receivers through NAT64, webhook delivery to them is refused.

The suite covers registration and delivery, alternative spellings of loopback, deceptive URLs, and a receiver that redirects. Public addresses are tested as accepted. Eleven mutations turn it red. A separate zone check survived its mutation, was redundant, and was removed.

## P4-15: SAML fuzzing

CI now fuzzes `FuzzReadDocument` and `FuzzVerify` for 30 seconds each and fails if fuzzing did not start: a misspelled target exits 0 on its own. The commands ran locally for 10 seconds each. The workflow step has not run on GitHub yet.

## PF-15: progressive disclosure (`console/src/app/shell`)

The rules already met the card. Added tests for refetch, a failed request, organization switch, the path to the first grant for an `ORG_ADMIN`, and the separation from `permissions.ts`.

Reported, not changed and not confirmed separately: the API lets a `PROJECT_OWNER` manage grants of their own project, while the console's project routes and list need organization-level access.

## Verification

- Backend, combined branch: `go vet` with and without the integration tag, and the whole suite with `-tags=integration -p 1`.
- Console: full Vitest suite, TypeScript and lint.
- Not run: `scripts/check.sh`, gosec, govulncheck, the Playwright suite, staging.

## Still open in P4-15

Social login callback and SAML SP-initiated coverage against the card, the E2E flows, an abuse-case inventory for every Phase 4 task, and a CI run.
