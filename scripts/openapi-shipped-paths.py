#!/usr/bin/env python3
"""Fail if the API contract documents an endpoint that has not shipped.

`/docs/api-reference` on the public site renders directly from
`openapi/openapi.yaml`, so an endpoint documented there is a public claim that
it exists. `docs/UI-UX/21-CONTENT-AND-COPY-STRATEGY.md`'s governance rule and
`CLAUDE.md` both forbid that: marketing and documentation never describe a
capability beyond the current roadmap phase.

`docs/PLAN/05-API-CONTRACT.md` Part B lists the whole v1 surface, and writing it all
out now as a design exercise is tempting and would put that claim on the public
site for every unbuilt endpoint at once.

When an endpoint ships, add it to SHIPPED in the same commit that adds it to
the spec. The duplication is the point: it makes publishing an endpoint a
deliberate two-line act rather than a side effect of editing YAML.

Hand-registered operations are also compared by method against server.go in
both directions; generated operations already have a compiler-enforced contract.
"""

import re
import sys
from pathlib import Path

# Endpoints that exist in the running service today.
#
# Phase 0 ships the operational probes. The identity and authorization
# endpoints arrive in Phase 1 (P1-05 onward).
SHIPPED = {
    # P4-12: six operations across three resource paths.
    "/v1/organizations/{org_id}/webhooks",
    "/v1/organizations/{org_id}/webhooks/{endpoint_id}",
    "/v1/organizations/{org_id}/webhooks/{endpoint_id}/deliveries",

    "/login/social/{provider}",
    "/login/social/{provider}/callback",
    "/login/social/{provider}/link",
    # P1-06. The authorization endpoint is served and real; discovery
    # advertises it from the same commit, which is the only way the document
    # stays true.
    "/oauth/authorize",
    # P1-07. With this the flow closes: a consumer can complete a login.
    "/oauth/token",
    # P1-08. Served and real; discovery advertises it from the same commit.
    "/oauth/userinfo",
    # P1-09. Both advertised by discovery in the same commit that serves them.
    "/oauth/introspect",
    "/oauth/revoke",
    # P1-10. RP-initiated logout; discovery advertises it as
    # end_session_endpoint in the same commit.
    "/oidc/logout",
    "/healthz",
    "/readyz",
    # P1-04. Both are served and both are real; the discovery document itself
    # lists only the endpoints that exist, so publishing it does not claim the
    # OIDC endpoints that arrive in P1-06 and P1-07.
    # P4-08. The SAML identity provider: metadata, both SSO bindings, and the
    # logout endpoint that exists to refuse in the protocol's own vocabulary.
    "/saml/init",
    "/saml/metadata",
    "/saml/sso",
    "/saml/slo",
    "/.well-known/openid-configuration",
    "/.well-known/jwks.json",
    # P1-16. The first Management API endpoints. Served by the generated
    # router, guarded by the /v1 chain, and reachable — which is what makes
    # documenting them a true claim rather than a promise.
    # P2-13. The caller's own view of what they administer, for the console's
    # organization switcher. The one /v1 route that requires no role: it is
    # derived from the caller's own manager_roles rows, so it can only describe
    # access they already hold.
    "/v1/me/organizations",
    # P3-09. The caller's own sessions (FR-5), on the same no-role footing as
    # the route above: the user comes from the token, so it can describe
    # nobody else.
    "/v1/me/sessions",
    "/v1/me/sessions/{session_id}",
    "/v1/me/sessions/revoke-others",
    # P3-10. The caller's own second factors, and a member's for an
    # administrator, read-only.
    # P3-12. The caller's own account, and a password change that needs the
    # current password and shares sign-in's bound.
    "/v1/me",
    "/v1/me/password",
    "/v1/me/identities",
    "/v1/me/identities/{provider}",
    "/v1/me/identities/{provider}/link",
    "/v1/me/mfa",
    "/v1/me/mfa/totp",
    "/v1/me/mfa/totp/{factor_id}/confirm",
    "/v1/me/mfa/factors/{factor_id}",
    "/v1/me/mfa/recovery-codes",
    "/v1/organizations/{org_id}/users/{user_id}/mfa",
    # P3-09. A member's sessions, for an administrator.
    "/v1/organizations/{org_id}/users/{user_id}/sessions",
    "/v1/organizations/{org_id}/users/{user_id}/sessions/{session_id}",
    "/v1/organizations",
    "/v1/organizations/{org_id}",
    # P1-17. Projects, under the organization that owns them.
    "/v1/organizations/{org_id}/projects",
    "/v1/organizations/{org_id}/projects/{project_id}",
    # P1-18. Applications, under the project that owns them.
    "/v1/organizations/{org_id}/projects/{project_id}/applications",
    "/v1/organizations/{org_id}/projects/{project_id}/applications/{application_id}",
    "/v1/organizations/{org_id}/projects/{project_id}/applications/{application_id}/rotate-secret",
    # P2-02. The first project-scoped routes: PROJECT_OWNER over the project in
    # the path, which an organization-scoped role also satisfies (P2-05).
    "/v1/organizations/{org_id}/projects/{project_id}/roles",
    "/v1/organizations/{org_id}/projects/{project_id}/roles/{role_id}",
    # P4-01. The delegation contract only: a grant confers no access until
    # P4-02 and P4-04, and the operation descriptions say so.
    "/v1/organizations/{org_id}/projects/{project_id}/grants",
    "/v1/organizations/{org_id}/projects/{project_id}/grants/{grant_id}",
    # P4-02. The receiving organization assigns the roles a grant delegates,
    # a subset checked against the grant on every request.
    # P4-06. The receiving side's own list of what it was given.
    "/v1/organizations/{org_id}/project-grants",
    "/v1/organizations/{org_id}/project-grants/{grant_id}/user-grants",
    "/v1/organizations/{org_id}/project-grants/{grant_id}/user-grants/{user_id}",
    # P4-03. PROJECT_GRANT_OWNER: the one role scoped to a single grant.
    "/v1/organizations/{org_id}/project-grants/{grant_id}/owners",
    "/v1/organizations/{org_id}/project-grants/{grant_id}/owners/{user_id}",
    # P2-03. The row that actually grants access. ORG_ADMIN over the
    # organization, because the path is about a user.
    "/v1/organizations/{org_id}/users/{user_id}/grants",
    "/v1/organizations/{org_id}/users/{user_id}/grants/{project_id}",
    # P2-06. Not nested under an organization: the tenant comes from the
    # caller's token, because a path that names one is a path somebody will
    # eventually call with a different one.
    "/v1/authz/check",
    # P1-19. Users, and the two verb sub-resources the card asks for instead
    # of a delete.
    "/v1/organizations/{org_id}/users",
    "/v1/organizations/{org_id}/users/{user_id}",
    "/v1/organizations/{org_id}/users/{user_id}/deactivate",
    "/v1/organizations/{org_id}/users/{user_id}/reactivate",
    "/v1/organizations/{org_id}/users/{user_id}/password-reset",
    # P3-04. The administrator-assisted MFA reset: clears a user's factors and
    # recovery codes, returns no credential. The runbook it points at
    # (deploy/RUNBOOK-mfa-recovery.md) is part of what makes it shipped —
    # the endpoint without the documented verification step would be the
    # undocumented reset path the task exists to replace.
    "/v1/organizations/{org_id}/users/{user_id}/mfa-reset",
    # P3-07. The impact count an administrator sees before enabling the MFA
    # mandate — counts only, never the list of who.
    "/v1/organizations/{org_id}/mfa-impact",
    # P1-20. The audit log, read-only and deliberately so.
    "/v1/organizations/{org_id}/events",
}

SPEC = Path(__file__).resolve().parent.parent / "openapi" / "openapi.yaml"


SERVER = SPEC.parent.parent / "backend" / "internal" / "httpserver" / "server.go"
# Includes hosted HTML routes: parser drift must not silently shrink coverage.
MIN_HAND_REGISTERED_ROUTES = 32


def hand_registered_operations(text: str) -> set[tuple[str, str]]:
    text = re.sub(r"//[^\n]*", "", text)
    routes = re.findall(
        r'^\s*mux\.Method\(\s*http\.Method([A-Za-z]+)\s*,\s*"([^"]+)"\s*,',
        text, re.M,
    )
    if len(routes) < MIN_HAND_REGISTERED_ROUTES:
        raise SystemExit(
            f"{SERVER}: parsed {len(routes)} hand-registered routes; "
            f"expected at least {MIN_HAND_REGISTERED_ROUTES}; the parser or router changed"
        )
    # Hosted HTML forms are intentionally outside the public API contract.
    return {(path, method.upper()) for method, path in routes if path in SHIPPED}


def documented_operations(text: str) -> set[tuple[str, str]]:
    body = text.partition("\npaths:")[2].partition("\ncomponents:")[0]
    operations = set()
    path = None
    for line in body.splitlines():
        match = re.match(r"^  (/[^\s:]*):", line)
        if match:
            path = match[1]
        method = re.match(r"^    (get|post|put|patch|delete|head|options|trace):", line)
        if path and method:
            operations.add((path, method[1].upper()))
    return operations


def documented_paths(text: str) -> list[str]:
    """Path keys under the top-level `paths:` mapping.

    Parsed with a regex rather than a YAML library so this runs on any machine
    with a bare Python, which is what CI and the pre-commit hook can assume.
    The anchoring is deliberately strict — exactly two spaces of indentation
    inside the `paths:` block — so a `/...` string appearing in a description
    is not mistaken for an endpoint.
    """
    head, _, rest = text.partition("\npaths:")
    if not rest:
        raise SystemExit(f"{SPEC}: no top-level `paths:` block found")

    body, _, _ = rest.partition("\ncomponents:")
    return re.findall(r"^  (/[^\s:]*):", body, re.M)



def description_paths(text: str) -> list[tuple[int, str]]:
    """Return line numbers of internal docs paths inside YAML description values."""
    lines = text.splitlines()
    found = []
    i = 0
    while i < len(lines):
        match = re.match(r"^(\s*)description\s*:\s*(.*)$", lines[i])
        if not match:
            i += 1
            continue

        indent = len(match.group(1))
        end = i + 1
        while end < len(lines):
            line = lines[end]
            if line.strip() and len(line) - len(line.lstrip()) <= indent:
                break
            end += 1
        for offset in range(i, end):
            if re.search(r"\bdocs/", lines[offset]):
                found.append((offset + 1, lines[offset].strip()))
        i = end
    return found


def self_test() -> int:
    bad = "description: |\n  See docs/PLAN/example.md for details.\n"
    if not description_paths(bad):
        raise AssertionError("description_paths missed an internal docs path")
    comment_only = "# docs/PLAN/example.md\nsummary: Example\n"
    if description_paths(comment_only):
        raise AssertionError("description_paths flagged a YAML comment outside a description")
    print("self-test passed: description citations are detected and YAML comments are ignored")
    return 0


def main() -> int:
    text = SPEC.read_text(encoding="utf-8")
    violations = description_paths(text)
    if violations:
        print("Internal docs paths found in API descriptions:", file=sys.stderr)
        for line, excerpt in violations:
            print(f"  {SPEC}:{line}: {excerpt}", file=sys.stderr)
        return 1

    paths = documented_paths(text)

    if not paths:
        print(f"{SPEC}: no endpoints found — the regex or the file shape changed", file=sys.stderr)
        return 1

    unshipped = sorted(p for p in paths if p not in SHIPPED)
    if unshipped:
        print("The API contract documents endpoints that have not shipped:", file=sys.stderr)
        for p in unshipped:
            print(f"  {p}", file=sys.stderr)
        print(
            "\nThe public API reference renders from this file, so documenting an\n"
            "endpoint publishes a claim that it exists. Add it to SHIPPED in\n"
            f"{Path(__file__).name} in the same commit that ships it.",
            file=sys.stderr,
        )
        return 1

    # Also flag the reverse: something in SHIPPED that the spec no longer
    # documents. That means an endpoint was removed from the contract without
    # this list being updated, and the next addition would then slip through.
    missing = sorted(SHIPPED - set(paths))
    if missing:
        print("SHIPPED lists endpoints the spec no longer documents:", file=sys.stderr)
        for p in missing:
            print(f"  {p}", file=sys.stderr)
        print(
            "\nRemove them from SHIPPED. A stale allowlist quietly widens over time.",
            file=sys.stderr,
        )
        return 1

    served = hand_registered_operations(SERVER.read_text(encoding="utf-8"))
    hand_paths = {path for path, _ in served}
    documented = {
        operation for operation in documented_operations(text) if operation[0] in hand_paths
    }
    drift = False
    for heading, operations in (
        ("Hand-registered operations served but undocumented:", served - documented),
        ("Hand-registered operations documented but not served:", documented - served),
    ):
        if operations:
            drift = True
            print(heading, file=sys.stderr)
            for path, method in sorted(operations):
                print(f"  {method} {path}", file=sys.stderr)
    if drift:
        return 1

    print(f"{len(paths)} documented endpoint(s), all shipped; {len(served)} hand-registered operations match.")
    return 0


if __name__ == "__main__":
    sys.exit(self_test() if sys.argv[1:] == ["--self-test"] else main())
