---
id: setup-saml
title: Set up SAML for a legacy application — Phase 4
description: Register a SAML service provider, exchange metadata, and rotate certificates safely.
sidebar_position: 11
---

# Set up SAML for a legacy application — Phase 4

Use this guide when an application supports SAML 2.0 but cannot use OIDC. Zed Auth acts
as the identity provider (IdP); your application is the service provider (SP).

## Register the service provider in Phase 4

In the console, open the project's **Applications** tab and create a SAML application.
You can upload the SP's metadata document or enter its entity ID, Assertion Consumer
Service (ACS) URL, and signing certificate manually. The service validates uploaded XML
before storing the registration. Keep the SP's metadata and registration details
available to the administrator configuring the other side.

Do not guess an ACS URL from a login request. Zed Auth sends assertions only to the
registered ACS address and matches it exactly. The ACS must use HTTPS and the
HTTP-POST binding; support for HTTP-Redirect applies to incoming `AuthnRequest`
messages, not assertion delivery.

Release only the attributes the SP needs. The supported attribute names are `email`,
`username`, `display_name`, and `role_keys`; an arbitrary name copied from another
identity provider is rejected. If you require signed requests, register the SP's PEM
X.509 certificate too: enabling that requirement without a certificate is rejected.

## Configure the SP from Phase 4 IdP metadata

Give the SP administrator your instance's IdP metadata URL:

```text
https://auth.example.com/saml/metadata
```

The document provides the IdP entity ID, SSO endpoint, and signing certificate. The
certificate published there is the one used to sign assertions. Configure the SP to
trust that metadata and use its normal SP-initiated sign-in flow, which sends an
`AuthnRequest` to Zed Auth.

Identity-provider-initiated sign-in is disabled by default. Enable it only for this SP
if you have reviewed the trade-off: an unsolicited assertion has no request to correlate
against, so a service provider that accepts it may be more exposed to login CSRF.

## Test the Phase 4 integration before rollout

1. Start sign-in from the SP and confirm the browser returns to the registered ACS URL.
2. Confirm the SP validates the assertion signature, issuer, audience, recipient, and
   validity window.
3. Confirm the subject uses the persistent NameID rather than email. Email can change
   and can later be assigned to another person.
4. Test both HTTP-Redirect and HTTP-POST bindings if the SP supports both.
5. Confirm your logout design does not depend on SAML Single Logout. Zed Auth does not
   advertise or implement SAML SLO; end the Zed Auth browser session through its hosted
   logout flow.

## Rotate Phase 4 certificates

There are two different certificates to plan for:

- **The SP certificate** is part of the SP registration and may be used to verify signed
  requests. The console warns 30 days before its expiry. Ask the SP administrator for
  the replacement certificate before then, update the SAML application's registration,
  and run a sign-in test before removing the old certificate from the SP's side.
- **The IdP signing certificate** is published in `/saml/metadata`. During a signing-key
  rotation, metadata advertises the current and next signing keys. Refresh the metadata
  in the SP and verify that it trusts both certificates during the overlap before the
  new key signs assertions. Follow the operator's key-rotation runbook for the actual
  key-management procedure; do not replace a certificate by editing an application
  registration.

See the generated [SAML API reference](/docs/api-reference) for the protocol endpoints
and [delegation concepts](/docs/concepts/delegation) for the separate Project Grant model.
