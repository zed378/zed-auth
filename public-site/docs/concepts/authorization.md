---
id: authorization
title: Authorization
description: How Zed Auth decides whether an action is allowed — roles, delegation, and policies.
sidebar_position: 2
---

# Authorization

Zed Auth answers one question on every request: **is this subject allowed to perform
this action on this resource?**

There are three layers to the answer. They stack rather than compete — each handles a
case the previous one cannot, and most systems never need the third.

This describes the design. See the [roadmap](https://github.com/zed378/zed-auth/blob/main/docs/PLAN/16-IMPLEMENTATION-ROADMAP.md)
for which phase delivers each layer.

## Layer 1 — Roles

A user is granted a role in a project. The role carries permissions. The check is a
lookup: does this user hold a role in this project that includes this permission?

This covers the overwhelming majority of real cases, and it is fast — a property that
matters because every protected request in every consumer application pays for it.

### What the token tells you, and when it stops being true

An access token carries the roles the user holds **in the project the token was issued
for**, under a claim named for that project:

```json
"urn:authservice:iam:org:project:PROJECT_ID:roles": {
  "cashier": { "org_id": "ORG_ID" }
}
```

Only that project. A token issued to one application does not carry the roles its holder
has in a different one, so the token stays the same size as an organization adds
projects.

The `org_id` inside each value looks redundant, and is deliberate: once a project is
delegated to another organization, the same role name becomes reachable from two
contexts, and the value is what tells them apart. It is emitted from the start so that
adding it later is not a change every consumer has to absorb.

Administrative roles — the ones that govern who administers Zed Auth itself — are
separate and not project-scoped:

```json
"urn:authservice:manager_roles": ["ORG_ADMIN"]
```

The claim is **absent** rather than empty for users who hold none, which is most of them.

**These claims are a snapshot taken when the token was issued.** If a role is revoked a
minute later, a token minted before that keeps asserting it until it expires. Nothing can
reach back into a token already in somebody's hands.

That is the trade a self-contained token makes, and it is why revocation is not the same
as expiry. For most decisions the snapshot is right: it costs no round trip, and being a
few minutes stale is not a risk. For the ones where it is not — anything destructive,
anything involving money, anything an auditor will ask about — ask at the time of the
action instead of trusting the token, and keep access-token lifetimes short so the window
stays small.

### How quickly a revocation takes effect

Asking at the time of the action gets a live answer, and "live" here has a
specific meaning worth stating rather than implying.

Grants and role definitions are cached for **30 seconds**, and the cache is
cleared the moment either changes. So in the normal case a revocation is
honoured by the **very next check** — there is no delay to wait out.

The 30 seconds is a backstop for the two cases clearing cannot cover: the cache
was unreachable at the moment of the change, or somebody changed a grant
outside the API. **If one of those happens, a revoked permission may still be
honoured for up to 30 seconds.**

That is the real bound. It is short enough to state plainly and long enough to
matter for something irreversible, so if you are building a step that cannot be
undone, treat 30 seconds as the window you are accepting.

A very heavily-granted user reaches a bound: the claim carries at most 64 roles for one
project. Past that it is truncated rather than dropped, so what remains is always a true
subset of what the user holds — a consumer may deny something it should have allowed, and
will never allow something it should have denied. A role model that needs more than 64
distinct roles in a single project is usually saying it wants fewer, broader ones.

### The three things you define

**A permission key** is `resource:action` — `sale:create`, `billing.invoice:write`. The
thing and the verb. Lower-case, and the resource may be dotted to group a family. The
character set is narrow on purpose: a permission key ends up inside a JWT claim, so it
must not be able to change the shape of one.

**A role** is a named set of permission keys, belonging to exactly one project. `admin`
in one project is unrelated to `admin` in another — the alternative is a role name that
means one thing in the billing system and something else in the warehouse, and nobody
notices until it matters. A role may carry no permissions at all; a label is useful
before the permissions behind it exist.

**A grant** is one user's roles in one project — the row that actually gives access. One
per user per project, holding the whole set. A user with no grant has no access: there is
no implicit or default role, so there is nothing to reason about that a role does *not*
carry.

Two rules follow from a grant naming a role by key:

- A role's key cannot be changed, by anyone. Renaming would silently remove access from
  everyone holding it.
- A role that any grant still references cannot be deleted. The deletion is refused, with
  the count, rather than cascaded — a cascade removes access from every holder in
  response to a request that looks like tidying up, and nothing afterwards explains why
  those people lost it.

See [define roles and assign them](/docs/guides/define-roles) for the calls.

### Who administers what

Separately from application roles, five administrative roles govern Zed Auth itself,
alongside `MEMBER` for ordinary organization membership:

| Role | Administers |
|---|---|
| `INSTANCE_OWNER` | The whole deployment, across every organization |
| `ORG_OWNER` | One organization, including its policies and its own deletion |
| `ORG_ADMIN` | One organization's projects, users and grants |
| `PROJECT_OWNER` | One project's role definitions and Project Grants (Phase 4) |
| `PROJECT_GRANT_OWNER` | Delegated role assignments for one active Project Grant received by their organization |
| `MEMBER` | Nothing administrative — belonging to the organization |

`INSTANCE_OWNER`, `ORG_OWNER`, `ORG_ADMIN`, `PROJECT_OWNER`, and `MEMBER` nest: each
satisfies every requirement below it in that chain. An `ORG_ADMIN` therefore satisfies a
requirement for `PROJECT_OWNER` over any project in their organization, without needing
a row per project. `PROJECT_GRANT_OWNER` is scoped strictly to one received grant in Phase 4
(and is also satisfied by `ORG_ADMIN` or above in the receiving organization). An
`INSTANCE_OWNER` is the only role whose scope is not an organization, which is why it can
administer one it is not a member of.

Direct user-role assignments and application registration require `ORG_ADMIN` or above;
deleting an application requires `ORG_OWNER` or above.

These arrive in a separate token claim and are described in
[validate role claims](/docs/guides/validate-role-claims). Your application almost
certainly should not read them: they say somebody administers the identity provider, not
that they should be able to approve a purchase order in your software.

## Layer 2 — Project grants (delegation)

The case roles alone cannot express: **letting another organization manage access to
your project, without letting them manage all of it.**

A supplier needs their staff to use your procurement system. You do not want to
administer their people — they join, leave and change roles without telling you. But you
also cannot give them free rein to grant any role they like.

A project grant delegates the project to their organization along with an explicit list
of roles they may assign. Their administrator then manages their own team, and can only
ever assign roles from that list.

Two properties make this trustworthy rather than merely convenient:

**The allowed set is checked on every request, not only when a grant is created.** If
you narrow what a partner may delegate, grants that already exist are constrained
immediately. Checking only at creation time would make revocation advisory — the
existing grants would keep working and nobody would notice until an audit.

**Delegation does not transit.** An organization that receives a delegated project
cannot delegate it onward. Otherwise the set of people who can reach your project would
grow without any action by you, which is the opposite of what delegation is for.

Built in Phase 4. For the trust boundary, workflows, and live checks, see
[delegation between organizations](/docs/concepts/delegation),
[Create a Project Grant](/docs/guides/create-project-grant),
[Assign delegated roles](/docs/guides/assign-delegated-roles), and
[authorization checks](/docs/guides/authorization-checks).

## Layer 3 — Attribute-based policies

For rules that depend on context rather than identity: an approval limit that varies by
amount, access restricted to a department, an action allowed only during business hours.

These are expressed as policies evaluated against attributes of the subject, the
resource and the request. They layer *over* roles rather than replacing them — the role
says you are an approver, the policy says whether you may approve this particular
request.

This layer is deliberately optional and deliberately last. Attribute-based access
control is more expressive than roles and considerably harder to reason about; a system
that starts there ends up with rules nobody can predict the behaviour of. Zed Auth only
adds it when there is a concrete requirement roles genuinely cannot express.

*Arrives in Phase 4b, and only if a real requirement justifies it.*

## What is always true

**The server decides.** The console hides controls a user cannot use, because showing
them is bad design. It is never the control. The API performs its own check on every
request regardless of what the interface displayed, because the interface is not in the
trust boundary — anyone can call the API directly.

**Every decision that changes access is recorded.** Granting a role, revoking one,
creating or narrowing a delegation: each writes an audit event in the same transaction
as the change itself. If the audit write fails, the change fails with it. That is the
intended trade — refusing to act is better than acting unrecorded, because an audit log
with silent gaps cannot be known to have them.

**Denial is the default.** A permission that has not been granted is not held. There is
no implicit inheritance that would make it necessary to reason about what a role does
*not* carry.
