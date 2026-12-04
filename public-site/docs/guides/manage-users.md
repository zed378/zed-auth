---
id: manage-users
title: Invite users and manage account access
description: Invite a member, check email delivery, update their profile, and deactivate or reactivate an account through the shipped Management API.
sidebar_position: 8
---

# Invite users and manage account access

This guide uses the existing organization-scoped user API. You need an access token
with `ORG_ADMIN` access to the organization. The
[quickstart](/docs/quickstart) explains how to obtain an administrator token.

```bash
API=https://auth.example.com
ORG=your-organization-id
TOKEN=your-administrator-access-token
```

Use your own issuer and organization ID. Keep the token out of source control and
shared terminal output. The [generated API reference](/docs/api-reference) defines
the full schemas and limits for these operations, and
[Using the console](/docs/console#invite-and-manage-a-user) covers the same actions in
the browser. For administrator-assisted second-factor resets, see
[Require two-step verification](/docs/guides/require-mfa).

## 1. Invite a person

The person's first password comes from them, through an emailed link. Send their
email address and optional profile fields:

```bash
curl -sS -i -X POST "$API/v1/organizations/$ORG/users" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
        "email": "alex@example.com",
        "display_name": "Alex",
        "send_invite_email": true
      }'
```

Expect `201 Created`. Save the response's `id` as `USER` for the commands below.
The new account has `status: "invited"` and no password. The invitation link is
single-use and expires after three days. After setting a password, the person must
sign in separately; accepting the link does not create a session.

Check **`invite_email_sent`**, even after a successful HTTP response:

| Response | What to do |
|---|---|
| `201` and `invite_email_sent: true` | Ask the person to check their inbox and spam folder. |
| `201` and `invite_email_sent: false` | The account exists, but no invitation was delivered. Resolve email delivery, then request a password-reset email as described below. |
| `409` | An account with that email already exists in this organization. Find it rather than creating another one. |

The response contains neither the invitation link nor its token. There is no
invitation-resend endpoint. Repeating account creation is not a resend operation.
For normal onboarding, keep `send_invite_email: true`; setting it to `false`
creates an invited account without sending its owner a link.

Creating a user does not assign project roles. Once you have the user ID, follow
[Define roles and assign them](/docs/guides/define-roles) to grant application access.

## 2. Find and update the account

Search matches part of an email, username, or display name:

```bash
curl -sS --get "$API/v1/organizations/$ORG/users" \
  -H "Authorization: Bearer $TOKEN" \
  --data-urlencode "search=alex@example.com" \
  --data-urlencode "page_size=100"
```

Read the `users` array. If `page_info.next_page_token` is present, request the next
page using `page_token` and the same search. A search is a substring match, so
compare the returned email and ID before selecting the account.

```bash
USER=the-id-returned-by-the-api

curl -sS "$API/v1/organizations/$ORG/users/$USER" \
  -H "Authorization: Bearer $TOKEN"

curl -sS -X PATCH "$API/v1/organizations/$ORG/users/$USER" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"display_name":"Alex Rivera"}'
```

The update returns `200` with the current profile. `email`, `username`, and
`display_name` are profile fields; `status`, `email_verified`, `id`, and `org_id`
cannot be changed through this operation. Changing an email address clears its
verified flag. An administrator cannot choose or read a user's password.

## 3. Send a password-reset email

Use this when a person cannot remember their password, or did not receive their
initial invitation and email delivery is now working:

```bash
curl -sS -i -X POST \
  "$API/v1/organizations/$ORG/users/$USER/password-reset" \
  -H "Authorization: Bearer $TOKEN"
```

Expect `202 Accepted` and an `email_sent` boolean. `true` means the service's mail
send succeeded; it does not prove the person read the message. `false` means
delivery failed. Resolve delivery before trying again. The single-use reset link
expires after one hour and is sent only to the account's address. It is never
returned to the administrator.

Requesting another reset invalidates the account's previous unused reset links,
even if the new email cannot be sent. Ask the person to use the newest reset
email after delivery succeeds; repeatedly requesting a reset can invalidate a
link they are about to open.

A reset can set an invited account's first password, but it does not mark its
email verified as accepting the original invitation does. Check the account's
actual `email_verified` value rather than assuming all password-setting links
have the same effect.

A deactivated account rejects this request with `409`; review whether it should
be reactivated before requesting a reset. For self-service recovery, direct the
person to the **Forgot password** option on the hosted sign-in page.

## 4. Deactivate an account

Confirm the organization and user ID before this action. Deactivation ends the
person's sessions and refresh tokens, and invalidates their outstanding invitation
and password-reset links. It keeps the account record and its audit history.

```bash
curl -sS -i -X POST \
  "$API/v1/organizations/$ORG/users/$USER/deactivate" \
  -H "Authorization: Bearer $TOKEN"
```

Expect `204 No Content`. Read the user again to confirm `status: "deactivated"`.
There is no user-deletion operation on this API.

Repeating deactivation is safe: the service repeats the revocation work and
returns `204` for an account that is already deactivated. If the response is
lost or reports a server error, read the account before deciding what happened.
A changed status alone does not establish that the entire request succeeded;
retry deactivation to complete its revocation work and escalate persistent errors.

## 5. Reactivate only after reviewing access

Review the person's project role assignments and the reason for deactivation before allowing
them to return. Deactivation does not remove their role assignments, and
reactivation does not replace that access review:

```bash
curl -sS -i -X POST \
  "$API/v1/organizations/$ORG/users/$USER/reactivate" \
  -H "Authorization: Bearer $TOKEN"
```

Expect `204 No Content`. A person who already set a password returns to `active`.
Someone who never set one returns to `invited`; request a password-reset email so
they can set it. Old sessions and expired or invalidated links are not restored.
The person must sign in again. Reactivating an account that is not deactivated
returns `409`.

## If a request fails

| Status | Recovery |
|---|---|
| `400` | Check the field details and the request schema. Use the dedicated status operations rather than including `status` in a profile update. |
| `401` | Obtain a current access token and retry. |
| `403` | Check that the caller has the required administrative access for this organization. |
| `404` | Check both IDs and the caller's scope; a user outside the visible organization is not exposed. |
| `409` | Re-read the account and resolve the conflict described above. |
| `429` | Respect the response's `Retry-After` header before retrying. |

For support, retain the response's `X-Request-Id` header. Do not include access
tokens, passwords, or emailed links in a support report.
