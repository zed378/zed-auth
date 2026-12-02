---
id: enable-social-login
title: Enable social login — Phase 4 (in development)
description: Prepare Google, Microsoft, or GitHub sign-in while preserving existing account identity.
sidebar_position: 12
---

# Enable social login — Phase 4 (in development)

Provider integrations for Google (OIDC), Microsoft (OIDC), and GitHub (OAuth) are
implemented but have not completed acceptance. Provider configuration is server-side;
each organization separately controls which configured providers its members may use.

:::caution[Account linking is not available yet]

Social sign-in resolves a provider identity that is already linked to a local user.
Provider acceptance and the authenticated link/unlink workflow are still in development.
Do not enable provider sign-in for users or create identity links manually in the
database. This page records rollout checks for when both gates have passed.

:::

## Prepare Phase 4 provider credentials

Register the service with each provider and allowlist the exact callback URL shown by
your deployment. Configure client IDs and secret references using the deployment
runbook. Provider secrets belong in the secret manager, not source control, environment
logs, or a browser bundle.

Configure only the providers you intend to offer. Google and Microsoft ID tokens are
verified against the provider's signing keys, issuer, audience, expiry, and nonce.
GitHub's stable account subject is used for identity lookup; its email address is not.

## Require a verified email in Phase 4

The provider must assert that an email address it returns is verified before that
address is treated as verified in the sign-in flow. An unverified address can be
claimed by somebody else at the provider. Accepting it as proof of identity could let
that person impersonate a local user.

Verified email is not an account-linking key. Linking requires the user to authenticate
to their existing Zed Auth account and explicitly connect the provider. Sign-in then
matches the provider's stable subject identifier, even if the provider later changes
the email address.

## Restrict Phase 4 providers by organization

An administrator should enable only the methods the organization has reviewed in its
login-method policy. The hosted login page shows allowed, configured provider buttons.
The callback checks the policy again, so a direct callback URL cannot bypass a disabled
provider.

## Verify the Phase 4 rollout

After the link workflow is available, test with a non-production organization and
existing test account:

1. Link a provider while signed in to the existing account.
2. Sign out, then start sign-in from the hosted login page.
3. Confirm the session belongs to the linked local user and records the provider as an
   authentication method.
4. Disable that provider in organization policy and verify sign-in is refused, including
   when the callback is opened directly.
5. Test an unverified email, a changed provider email, a reused callback, and a provider
   outage. Failures must not create or link a local account.

An unlinked provider identity is refused with a generic retryable error. Zed Auth does
not create users automatically or link accounts because their email addresses match.
See the generated [hosted login API reference](/docs/api-reference) for the start and
callback routes.
