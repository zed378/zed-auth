---
id: assign-delegated-roles
title: Assign delegated roles as a receiving organization — Phase 4
description: Assign a partner's approved roles to people in your organization.
sidebar_position: 10
---

# Assign delegated roles as a receiving organization — Phase 4

This guide is for an administrator in the organization receiving a Project Grant. You
can assign only the roles the project owner included in that grant, and only to users in
your organization.

Use an `ORG_ADMIN` token for the receiving organization. A `PROJECT_GRANT_OWNER` can
also manage assignments for the specific active grant they own. Set `API` to your issuer,
`ORG_ID` to the receiving organization's UUID, and `TOKEN` to that access token; use the
grant's UUID as `GRANT_ID` and the member's UUID as `USER_ID` below.

Organization-wide discovery requires an `ORG_ADMIN` token. If you act only as a
`PROJECT_GRANT_OWNER`, obtain the grant UUID from an organization administrator,
together with its allowed role keys and the intended member's UUID. Your role does not
grant access to the organization's user directory or received-grant list; use the
grant-specific assignment endpoints below.

## Find the Phase 4 project and grant

In the console, open **Granted Projects** and select the project shared with your
organization. Confirm the granting organization and the list of available roles before
assigning access.

With the Management API, list grants made to your organization:

```bash
curl --fail-with-body "$API/v1/organizations/$ORG_ID/project-grants" \
  --header "Authorization: Bearer $TOKEN"
```

The response includes each grant ID, project name, granting organization, and allowed
role keys. Keep the ID for the assignment request and check that its `status` is `active`:
revoked grants remain listed for history and cleanup. If `page_info.next_page_token` is
present, request the next page with `page_token` before concluding a grant is absent.

## Assign Phase 4 roles to one of your users

Choose an existing user in your organization and select only from the grant's allowed
role keys. For example:

```bash
curl --fail-with-body --request POST \
  "$API/v1/organizations/$ORG_ID/project-grants/$GRANT_ID/user-grants" \
  --header "Authorization: Bearer $TOKEN" \
  --header "Content-Type: application/json" \
  --header "Idempotency-Key: grant-user-2026-01" \
  --data '{
    "user_id": "<user-uuid-in-your-organization>",
    "role_keys": ["purchase-order-reader"]
  }'
```

The service verifies the user's organization and validates every role against the grant
as it exists at that moment. A role outside the allowed set is rejected even if you
change the request manually. You cannot assign delegated roles to yourself.

## Change an existing assignment

First read the assignments for this grant, using `GET` on the same `/user-grants` URL.
The response's `grants` array shows each user's current `role_keys`; follow
`page_info.next_page_token` when more pages exist.

Use `PATCH` when that user already has an assignment through this grant:

```bash
curl --fail-with-body --request PATCH \
  "$API/v1/organizations/$ORG_ID/project-grants/$GRANT_ID/user-grants/$USER_ID" \
  --header "Authorization: Bearer $TOKEN" \
  --header "Content-Type: application/json" \
  --data '{"role_keys": ["purchase-order-reader", "shipment-updater"]}'
```

This is a **complete replacement**, not an addition: include every delegated role the
user should keep. A key omitted from this request is removed. To remove all roles, use
`DELETE` below rather than sending an empty role list.

| Refusal | Recovery |
|---|---|
| `400` naming a role outside the grant | Re-read the allowed role set and submit only that subset; the request does not broaden the grant. |
| `409` saying the user already holds roles through this grant | Read the current assignment, then use `PATCH` with the complete intended set. |
| `409` saying the grant is revoked | Stop assigning or replacing roles. Ask the project owner about a replacement grant; use an organization administrator for historical cleanup. |

Repeating `POST` with more role keys does not merge them into an existing assignment.
If a replacement grant is created after revocation, a new assignment through that grant
can replace the user's stale assignment from the revoked grant.

## Remove a Phase 4 assignment

In the console, remove the user's delegated role from the grant's member panel. With the
API, delete the assignment using the user ID:

```bash
curl --fail-with-body --request DELETE \
  "$API/v1/organizations/$ORG_ID/project-grants/$GRANT_ID/user-grants/$USER_ID" \
  --header "Authorization: Bearer $TOKEN" \
  --header "Idempotency-Key: remove-user-2026-01"
```

If the project owner revokes the grant, the assignment remains visible as history but
no longer confers access. An organization administrator can remove the historical
assignment from the receiving side; a `PROJECT_GRANT_OWNER`'s authority ends when the
grant is revoked.

See [delegation between organizations](/docs/concepts/delegation) for the boundary,
[Create a Project Grant](/docs/guides/create-project-grant) for the granting-side setup,
[authorization checks](/docs/guides/authorization-checks) for how `/v1/authz/check`
evaluates delegated roles while cross-organization sign-in is not available yet,
[Using the console](/docs/console) for **Granted Projects**, and the
[Project Grants API reference](/docs/api-reference/assign-delegated-roles) for full
schemas.
