---
id: delegation
title: Delegation between organizations — Phase 4
description: How cross-organization access lets a partner administer its own users within roles you choose.
sidebar_position: 3
---

# Delegation between organizations — Phase 4

A Project Grant lets one organization give another organization bounded access to a
project. It solves a common procurement problem: a buyer's Procurement Portal is used by
its own staff and by a supplier's staff, but the buyer should not have to administer the
supplier's people.

The buyer grants the supplier organization a project and an explicit subset of its roles.
The supplier's `ORG_ADMIN`, or a `PROJECT_GRANT_OWNER` for this active grant, can assign
those roles to people in the supplier's own organization. The buyer keeps control of
which roles are available; the supplier keeps
control of its membership and assignments.

## The Phase 4 boundary

The grant is deliberately narrow:

- It names one receiving organization and a fixed set of roles in one project.
- A receiving administrator can assign only those roles, and the service checks that
  subset on every assignment and update.
- A grant cannot be passed on to a third organization.
- A recipient cannot change the grant or administer the buyer's project, roles, or
  applications.
- Revoking the grant ends delegated access. The API invalidates affected authorization
  caches, so the next check normally reflects it. If the cache is unreachable during
  invalidation, a cached permission may remain usable for up to 30 seconds.

For example, the buyer might allow its supplier to assign `purchase-order-reader` and
`shipment-updater`, but keep `finance-approver` for its own employees. The supplier can
manage which of its staff receive the first two roles without gaining the ability to
approve invoices or broaden the grant.

## What users see in Phase 4

The receiving administrator sees the project, the granting organization, and only the
role set that was delegated. Assignment rows identify their source grant, so direct and
delegated access can be distinguished. Delegated roles do not transit to another partner.

The live authorization endpoint evaluates delegated roles today. Cross-organization
sign-in is not available yet, so issued access tokens do not carry delegated roles.
Creating a grant or assigning a role does not by itself enable a partner's user to sign
in to the granting organization's application.

If an application needs the freshest access decision for a sensitive action, use the
authorization endpoint rather than relying only on a token snapshot. See [authorization
checks](/docs/guides/authorization-checks) for the revocation behavior, the
[Project Grant creation guide](/docs/guides/create-project-grant) for the granting
administrator workflow, and [assign delegated roles](/docs/guides/assign-delegated-roles)
for the receiving organization's workflow.

Attribute-based policies are not part of this feature. They remain a separate, gated
Phase 4b capability.
