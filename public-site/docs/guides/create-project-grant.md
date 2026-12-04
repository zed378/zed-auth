---
id: create-project-grant
title: Create a Project Grant — Phase 4
description: Delegate a project to a partner organization with a fixed set of assignable roles.
sidebar_position: 9
---

# Create a Project Grant — Phase 4

Use a Project Grant when a partner needs to administer its own users in one of your
projects. You choose the receiving organization and the roles it may assign. The grant
does not transfer ownership of the project.

## Before you begin (Phase 4)

You need a token authorized to create grants for the organization that owns the project
(a `PROJECT_OWNER` over the project or an organization-scoped role), its organization
ID, the project ID, and the receiving organization's ID. Choose the role keys carefully:
the grant is immutable after creation, and changing the set requires
revoking it and creating a replacement.

Set the values for your environment:

```bash
export API="https://auth.example.com"
export TOKEN="<administrator-access-token>"
export ORG_ID="<granting-organization-uuid>"
export PROJECT_ID="<project-uuid>"
export PARTNER_ORG_ID="<receiving-organization-uuid>"
```

## Create the Phase 4 grant

Send only the roles the partner needs. Every key must already exist in this project.

```bash
curl --fail-with-body --request POST \
  "$API/v1/organizations/$ORG_ID/projects/$PROJECT_ID/grants" \
  --header "Authorization: Bearer $TOKEN" \
  --header "Content-Type: application/json" \
  --header "Idempotency-Key: procurement-partner-2026-01" \
  --data '{
    "granted_org_id": "'"$PARTNER_ORG_ID"'",
    "role_keys": ["purchase-order-reader", "shipment-updater"]
  }'
```

The response contains the new grant ID. Store it with the project and partner details so
you can review or revoke the same grant later. Repeating a request with the same
idempotency key is safe after a timeout; use a new key for a new grant operation.

The receiving organization can now find the grant in its own **Granted Projects** list.
Its administrator can assign only the role keys in `granted_role_keys`, and the server
re-checks that subset on every request.

## Review and revoke a Phase 4 grant

List grants for the project to review their status:

```bash
curl --fail-with-body \
  "$API/v1/organizations/$ORG_ID/projects/$PROJECT_ID/grants" \
  --header "Authorization: Bearer $TOKEN"
```

The response is paginated and includes active and revoked grants. Follow
`page_info.next_page_token` with `page_token` when it is present. In the console,
revoking a grant that people hold roles through asks you to type the receiving
organization's name first.
Revoking is a status change, so the audit history remains available:

```bash
curl --fail-with-body --request DELETE \
  "$API/v1/organizations/$ORG_ID/projects/$PROJECT_ID/grants/$GRANT_ID" \
  --header "Authorization: Bearer $TOKEN" \
  --header "Idempotency-Key: revoke-partner-2026-01"
```

Revocation removes delegated access. The API invalidates affected authorization caches,
so the next authorization check normally sees the revocation. If the cache is
unreachable during invalidation, a cached permission may remain usable for up to 30 seconds.
For high-risk operations, use the authorization endpoint and account for its
documented fallback window, as described in [authorization checks](/docs/guides/authorization-checks).

Delegated roles are evaluated by that endpoint today. Cross-organization sign-in is not
available yet, so creating the grant does not enable partner sign-in or add delegated
roles to issued access tokens.

If the partner needs a different role set, revoke this grant and create a new one with
the replacement set. A grant cannot be edited or reactivated after revocation.

See [delegation between organizations](/docs/concepts/delegation) for the trust boundary,
[assign delegated roles](/docs/guides/assign-delegated-roles) for the receiving-side
workflow, [Using the console](/docs/console) for the **Project Grants** and
**Granted Projects** screens, and the
[Project Grants API reference](/docs/api-reference/create-project-grant) for the full
schemas.
