---
slug: phase-4-delegation-and-saml
title: Phase 4 so far — delegation and SAML interoperability
authors: [zed]
tags: [release]
date: 2026-11-27
---

Organizations can now delegate a project to a partner without handing over the
organization or its people. A Project Grant names the receiving organization and an
immutable subset of project roles; the partner manages assignments for its own members,
and the service checks that subset on each request. The granting organization can revoke
the grant, with the change recorded in the audit history.

The receiving side can find grants made to its organization, assign only the allowed
roles to its own users, and see when a grant has ended. Sensitive operations can use the
authorization endpoint, which reflects revocation immediately; cached role reads have a
30-second upper bound.

<!-- truncate -->

### Added

- Project Grant management in the console and API, with separate granting- and
  receiving-organization workflows.
- Delegated role assignment, scoped grant owners, and role-source indicators in the
  console.
- A SAML 2.0 identity-provider flow for legacy applications, including SP-initiated
  sign-in on HTTP-Redirect and HTTP-POST bindings.
- SAML application registration by uploaded metadata or manual configuration, plus
  published IdP metadata and warnings before an SP certificate expires.
- Overlapping SAML signing certificates in metadata during key rotation, so service
  providers can trust both keys during the change.

These capabilities passed their respective staging acceptance runs. Review the [Project
Grant guide](/docs/guides/create-project-grant), [receiving-side guide](/docs/guides/assign-delegated-roles),
and [SAML setup guide](/docs/guides/setup-saml) before configuring a production
integration.

### Not in this release

Social login is still in development. Provider callbacks accept only identities already
linked to a local user, and the authenticated account-linking workflow is not available
yet. Webhook delivery is also not available. Attribute-based policies remain conditional
Phase 4b work.
