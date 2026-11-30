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
role keys. Keep the ID for the assignment request.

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
no longer confers access. You can remove the historical assignment from your side.

See [delegation between organizations](/docs/concepts/delegation) for the boundary and
[Create a Project Grant](/docs/guides/create-project-grant) for the granting-side setup.
