---
title: About
description: Why Zed Auth exists, and the principles it is built on.
---

# About Zed Auth

Zed Auth exists because identity infrastructure should not be the hardest part of
building a new service. It is built API-first and standards-based, designed to grow
from a single internal tool into a multi-tenant platform without a rewrite.

## Why this exists

Teams building more than one service end up with the same problem three times: a login
form per application, a user table per application, and permission logic that drifts
apart until nobody can answer "who can do what" without reading code.

The usual answers are to buy a product that assumes a shape your organization does not
have, or to build one and discover that the hard parts, such as token rotation, session
revocation, and delegating access to a partner organization without handing over
control, are the parts you deferred.

## Design principles

These are the principles the implementation is actually held to, not aspirations.

**Standards over invention.** OIDC and OAuth 2.1, not a proprietary protocol. A
consumer application should be able to integrate using any conformant library rather
than one we publish.

**API-first, with no exceptions.** Every capability in the management console is
available through the same public REST API. If the console can do something the API
cannot, that is a defect rather than a feature of the console.

**Authorization is enforced by the server, every time.** The API checks every request.
Hiding a control in the console is not an authorization check. The database enforces
cross-tenant isolation as well.

**Decisions are written down, including the wrong ones.** The engineering plan, the
threat model, and an architecture decision record for every significant choice live in
the repository. Several records document something that was built, found to be wrong,
and changed.

## Status

Zed Auth is in active development. Shipped capabilities include single sign-on with
OIDC and OAuth 2.1, the management API, roles and multiple organizations, two-step
verification, passkeys, session management, refresh token rotation, project delegation,
and SAML identity-provider sign-in. Users from a partner organization cannot yet sign
in to your applications, so delegated roles do not appear in tokens. The [changelog](/changelog) records releases, and
the [concepts documentation](/docs/concepts/model) explains which parts of the model
are built.

Source, plan and decision records: [github.com/zed378/zed-auth](https://github.com/zed378/zed-auth).

## Get in touch

For questions or integration plans, see [contact](/contact). Report security issues
through the responsible disclosure channel listed there.
