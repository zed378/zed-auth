---
id: console-index
title: Using the console
description: How to work with the Zed Auth management console.
sidebar_position: 1
---

# Using the console

The management console administers projects, applications, users, roles, grants and
organization access policies through the public Management API.

:::note[What exists today]

The console includes the core authentication and administration screens, plus
**Phase 4** features: **Project Grants**, **Granted Projects**, and SAML application
registration and settings.
**Your account** is available to every signed-in user.

Social sign-in and webhooks remain in development. Attribute-based policies are not
available. Organization branding, domain ownership verification, instance-wide policies,
and the instance audit log do not have working console screens.

:::

## What the console is

An ordinary OIDC client. It logs in through the same Authorization Code + PKCE flow any
other application uses, and it calls the same public REST API. There is no private
interface behind it.

That is a deliberate constraint rather than an implementation detail. It means:

- **Anything you can do in the console, you can automate.** There is no capability
  reachable only by clicking.
- **Controls follow your administrative role.** The API checks authorization on every
  request, including requests made outside the console. A hidden button is a navigation
  aid, not the access control.
- **The team uses the login flow it ships.** If the OIDC flow breaks, the people who
  can fix it find out first.

## Choose the organization first

The organization shown in the header is the context for the current screen. If you
administer more than one organization, use the switcher before opening or changing a
resource. The console reloads organization-scoped data when that context changes.

Most administration screens require an organization administrator, owner or instance
owner. **Policies** and **Delete project** require an organization owner or instance
owner. Ordinary members can use **Your account** without administrative access.

Administration screens require a tablet-sized or larger display. **Your account** is
also available on a phone.

## Screens

| Screen | What it is for |
|---|---|
| Sign in | The same Authorization Code + PKCE flow every other application uses. The token is held in memory for the tab and never in `localStorage`. |
| Organization overview | Whether anything needs attention, in five seconds: active users, projects, pending invitations, and recent activity. |
| Projects | Create and search projects, open their applications, and delete an empty project with owner access. |
| Applications | Register an OIDC application or a Phase 4 SAML application, read its client ID, edit OIDC redirect URIs, rotate a confidential client's secret, and edit SAML settings. |
| Roles and Authorizations | Inside a project: the roles it defines and the permission keys each carries, and which users hold which roles. |
| Users | The list, the detail, and the two-step invitation. A user's detail has a **Sessions** tab, where an administrator can see and revoke where that member is signed in, and a **Multi-factor** tab, read-only except for the reset used when somebody has lost their device and their recovery codes. |
| Policies | Password rules, session lifetime, permitted sign-in methods, and whether a second factor is required — with how many members have none before you switch it on. A change that takes access away asks for confirmation and says who it affects. |
| Organization settings | For organization owners: edit the organization's display name and tenant-resolution domain. Custom branding and domain verification are not available yet. |
| Project Grants (Phase 4) | Inside a project: share selected roles with another organization and revoke that delegation. |
| Granted Projects (Phase 4) | The receiving organization's view of projects shared with it; assign the delegated roles to its own members and clear ended assignments. |
| Audit log | Newest first, filterable by event type, actor and time range, with each event's payload as it was stored. |
| Instance organizations | For `INSTANCE_OWNER` only: list, create, suspend, and reactivate organizations across the instance. Instance-wide policies and instance audit log are not available yet. |
| Your account | For every signed-in user, not only administrators, and the one screen built for a phone: profile, password change, second factors and recovery codes, and every place you are signed in. |

## Register an application and rotate its secret

1. Open **Projects**, choose the project, and open **Applications**.
2. Choose **Register application** and complete the form for the application type.
   A public client does not receive a client secret. For a confidential client, save
   the secret shown after registration in your deployment's secret store.
3. When rotating a confidential client's credential, choose **Rotate secret** and
   read the confirmation before continuing. The previous secret remains valid for
   **24 hours**. Update every deployment using it before the overlap ends.
4. Copy the new secret and acknowledge that you have saved it before closing the
   reveal dialog. It is shown once and cannot be retrieved later.

For the complete sign-in integration, follow the [quickstart](/docs/quickstart).
Phase 4 SAML registration and certificate handling are covered in
[Set up SAML](/docs/guides/setup-saml).

To change an existing OIDC client's registration, choose **Edit redirect URIs**.
Enter one exact URI per line in **Redirect URIs** and **Post-logout redirect URIs**,
then choose **Save redirect URIs**. Changes apply only when saved; removing an address
can stop sign-in or sign-out for deployments using it. **Undo changes** restores both
lists to their values when the editor opened. Leaving the post-logout list empty
removes every registered post-logout redirect. Validation errors keep your draft so
you can correct it and save again.

The same update operation is available in the
[Management API reference](/docs/api-reference). **SAML settings** is a separate editor
for an application's SAML registration.

## Delete an empty project

An organization owner or instance owner can open a project's row actions and choose
**Delete project**. Read the permanent-deletion warning, then confirm.

The service refuses deletion while applications and roles remain. The dialog shows
the blocking resource counts returned by the service and links to their lists.
Resolve those resources first; deleting a project is not a shortcut for deleting all
of its applications and roles.

## Invite and manage a user

Use **Users** to search for a person or start the two-step invitation. Check the final
result for whether the invitation email was sent: creating the account and delivering
the email are separate outcomes. The email-availability check in the form is advisory;
the service makes the final uniqueness decision when you submit.

Open the user's **Profile** tab, choose **Edit profile**, and use **Save profile** to
submit changes. Cancelling leaves the stored profile unchanged. Deactivation asks for
confirmation and ends the user's sessions, refresh tokens and outstanding invitation
or reset links. Reactivation through the API restores the account, not its old sessions.
See [Invite users and manage account access](/docs/guides/manage-users) for delivery
recovery, reset and reactivation procedures.

An administrator can inspect and revoke a member's sessions on **Sessions**. The
**Multi-factor** tab shows the member's enrolled factors and provides the administrative
reset for a lost-device recovery. Use your own **Your account** screen to enroll or
remove your factors, replace recovery codes, change your password and manage sessions.
See [Two-step verification](/docs/guides/two-step-verification) for the enrollment and
recovery workflow and [Sessions and tokens](/docs/concepts/sessions) for how session
revocation behaves.

## Assign direct roles and Phase 4 delegated roles

For a project your organization owns, use **Roles** to define its roles and permission
keys. In **Authorizations**, search for a person and select them to inspect or change
their direct role assignments (see [Define roles and assign them](/docs/guides/define-roles)).
This is a per-person workflow, not a complete roster of everybody with access to the project.

Use the project's **Project Grants** tab to share selected roles with a partner. The
partner uses **Granted Projects** to assign only those delegated roles to its own
members. Source badges distinguish delegated access and name the granting organization.
An ended delegation removes assignment controls while leaving cleanup available.

Follow [delegation concepts](/docs/concepts/delegation),
[Create a Project Grant](/docs/guides/create-project-grant), and
[Assign delegated roles](/docs/guides/assign-delegated-roles) for the boundary, console
steps, permissions and equivalent API calls.

:::caution[Delegation does not enable cross-organization sign-in]

Cross-organization sign-in is not available yet. Delegated roles are evaluated by
[`/v1/authz/check`](/docs/guides/authorization-checks), but do not appear in issued access tokens.
Creating a delegation or assigning its roles does not enable a partner's
users to sign in to your application.

:::

## Review access-policy changes

An owner can edit password requirements, session lifetime, allowed sign-in methods
and the MFA requirement in **Policies**. Changes are saved explicitly. Reductions in
access show a consequence summary before the final action; inspect it before saving.
When enabling required MFA, load the impact count first so the confirmation can say
how many members have no factor enrolled. A failed impact read can be retried while
keeping the draft.

There is no attribute-based policy editor. The available policy screen manages the
organization's access settings; it does not create Rego policies or evaluate resource
attributes. See [Require MFA](/docs/guides/require-mfa) for the current mandate behavior.
