---
id: guides-index
title: Guides
description: Task-based how-tos for Zed Auth.
sidebar_position: 1
---

# Guides

Task-based how-tos: "set up SSO for your app", "require a stronger sign-in for a
sensitive action", "require two-step verification for everyone".

:::note[Start with the quickstart]

Setting up SSO for an application — the first guide anyone wants — is the
[quickstart](/docs/quickstart), end to end, with the security-relevant parameters
explained where they appear.

A guide describes a sequence of real API calls. Work-in-progress capabilities are called
out on their pages so administrators do not mistake rollout planning for a supported
workflow.

:::

## Available — Phase 4 delegation and SAML guides included

Project Grant how-tos describe Phase 4 behavior and are labeled as such in their titles.

### Integrating an application

| Guide | Where |
|---|---|
| Set up SSO for your application | [Quickstart](/docs/quickstart) |
| Validate role claims in your service | [Validate role claims](/docs/guides/validate-role-claims) |
| Use `/v1/authz/check` for real-time decisions | [Authorization checks](/docs/guides/authorization-checks) |
| Require a stronger sign-in for sensitive actions | [Step-up with `amr`](/docs/guides/step-up-with-amr) |
| Handle refresh token rotation correctly | [Refresh token rotation](/docs/guides/refresh-token-rotation) |

### Administering an organization — Phase 4 delegation

| Guide | Where |
|---|---|
| Define roles and assign them | [Define roles](/docs/guides/define-roles) |
| Invite users, recover delivery, and deactivate or reactivate accounts | [Manage users](/docs/guides/manage-users) |
| Require two-step verification | [Require MFA](/docs/guides/require-mfa) |
| Create a Project Grant | [Create a Project Grant](/docs/guides/create-project-grant) |
| Assign delegated roles as a receiving organization | [Assign delegated roles](/docs/guides/assign-delegated-roles) |
| Set up SAML for a legacy application | [Set up SAML](/docs/guides/setup-saml) |

### For the people signing in

| Guide | Where |
|---|---|
| Set up two-step verification, and recover from a lost device | [Two-step verification](/docs/guides/two-step-verification) |

## In development — Phase 4 social sign-in and webhooks

| Guide | Status |
|---|---|
| Enable social login | [Enable social login](/docs/guides/enable-social-login) — provider sign-in exists, but authenticated account linking is still in development; do not enable it for users yet. |
| Consume webhooks | [Consume webhooks](/docs/guides/consume-webhooks) — delivery and its verification contract are not available yet. |

## Planned

| Guide | Arrives with |
|---|---|
| Provision an organization from CI | Needs the bootstrap path in `PG-26` |
| Rotate a signing key without downtime | Rotation works today through the operator tool; the procedure is in [`deploy/SECRETS.md`](https://github.com/zed378/zed-auth/blob/main/deploy/SECRETS.md#rotation-runbooks). A public guide is not written yet |
| Add an attribute-based policy | Phase 4b |
