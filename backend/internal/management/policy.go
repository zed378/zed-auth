package management

import (
	"net/http"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"
)

// The permission every /v1 route demands, in one table (P1-16).
//
// Chain.Handle takes a Requirement per route, which works for a route
// registered by hand. These are registered by the GENERATED router, and
// oapi-codegen's chi server applies its middlewares to every operation
// uniformly — there is nowhere to hang a per-route argument. So the
// requirement is looked up at request time instead, keyed by method and chi
// route pattern.
//
// A table has one advantage over an argument that is worth having anyway:
// **the whole permission surface of the API is readable in one screen.** With
// thirty endpoints, "which of these can an ORG_ADMIN reach" is a question
// somebody will ask during a review, and the answer should not require reading
// thirty registrations.

// Policy maps "METHOD /route/{pattern}" to what a caller must hold.
//
// A route ABSENT from this table gets the zero Requirement, which no caller can
// satisfy. That is deliberate and is the same default-refuse property
// Chain.Handle has: forgetting to annotate an endpoint makes it unreachable
// rather than open.
//
// Unreachable is safe but still broken, so TestEveryV1RouteHasADeclaredPermission walks the
// routes the router actually registers and fails on any that is missing. The
// failure lands on the first test run rather than as a 403 in production.
var Policy = map[string]Requirement{
	"GET /v1/organizations/{org_id}/webhooks":                          {Role: OrgAdmin, Scope: ScopeOrganization},
	"POST /v1/organizations/{org_id}/webhooks":                         {Role: OrgAdmin, Scope: ScopeOrganization},
	"GET /v1/organizations/{org_id}/webhooks/{endpoint_id}":            {Role: OrgAdmin, Scope: ScopeOrganization},
	"PATCH /v1/organizations/{org_id}/webhooks/{endpoint_id}":          {Role: OrgAdmin, Scope: ScopeOrganization},
	"DELETE /v1/organizations/{org_id}/webhooks/{endpoint_id}":         {Role: OrgAdmin, Scope: ScopeOrganization},
	"GET /v1/organizations/{org_id}/webhooks/{endpoint_id}/deliveries": {Role: OrgAdmin, Scope: ScopeOrganization},

	// --- The caller themselves (P2-13) ---
	//
	// The one route in the table that demands no role. It reports which
	// organizations the caller administers, derived from their own grants, so
	// it can only describe access they already have. `Member` and `ScopeSelf`
	// rather than absence from the table: an unlisted route is refused, and
	// "this needs no permission" should be a sentence somebody wrote, not a
	// gap somebody left.
	"GET /v1/me/organizations": {Role: Member, Scope: ScopeSelf},

	// The caller's own sessions (P3-09, FR-5). Self-scoped for the same reason:
	// the handler takes the user from the token, so these routes can only ever
	// act on the caller's sessions.
	"GET /v1/me/sessions":                 {Role: Member, Scope: ScopeSelf},
	"DELETE /v1/me/sessions/{session_id}": {Role: Member, Scope: ScopeSelf},
	"POST /v1/me/sessions/revoke-others":  {Role: Member, Scope: ScopeSelf},

	// The caller's own account (P3-12, P4-11). Self-scoped; the password change
	// also demands the current password, and identity mutations validate a live session.
	"GET /v1/me":                             {Role: Member, Scope: ScopeSelf},
	"POST /v1/me/password":                   {Role: Member, Scope: ScopeSelf},
	"GET /v1/me/identities":                  {Role: Member, Scope: ScopeSelf},
	"POST /v1/me/identities/{provider}/link": {Role: Member, Scope: ScopeSelf},
	"DELETE /v1/me/identities/{provider}":    {Role: Member, Scope: ScopeSelf},

	// The caller's own second factors (P3-10). Self-scoped: the user comes
	// from the token. The writes additionally demand RECENT authentication,
	// which is the handler's check rather than a role — see mfaapi.
	"GET /v1/me/mfa":                                     {Role: Member, Scope: ScopeSelf},
	"POST /v1/me/mfa/totp":                               {Role: Member, Scope: ScopeSelf},
	"POST /v1/me/mfa/totp/{factor_id}/confirm":           {Role: Member, Scope: ScopeSelf},
	"DELETE /v1/me/mfa/factors/{factor_id}":              {Role: Member, Scope: ScopeSelf},
	"POST /v1/me/mfa/recovery-codes":                     {Role: Member, Scope: ScopeSelf},
	"GET /v1/organizations/{org_id}/users/{user_id}/mfa": {Role: OrgAdmin, Scope: ScopeOrganization},

	// A member's sessions (P3-09). ORG_ADMIN, the same as deactivating the
	// member: ending one session is strictly less than ending all of them.
	"GET /v1/organizations/{org_id}/users/{user_id}/sessions":                 {Role: OrgAdmin, Scope: ScopeOrganization},
	"DELETE /v1/organizations/{org_id}/users/{user_id}/sessions/{session_id}": {Role: OrgAdmin, Scope: ScopeOrganization},

	// --- Organizations (P1-16) ---
	//
	// Listing and creating are instance-scoped because they are genuinely
	// cross-tenant: a list spans organizations, and a create happens before the
	// organization it makes exists.
	"GET /v1/organizations":            {Role: InstanceOwner, Scope: ScopeInstance},
	"POST /v1/organizations":           {Role: InstanceOwner, Scope: ScopeInstance},
	"GET /v1/organizations/{org_id}":   {Role: OrgAdmin, Scope: ScopeOrganization},
	"PATCH /v1/organizations/{org_id}": {Role: OrgOwner, Scope: ScopeOrganization},

	// How many members a mandate would affect (P3-07).
	//
	// ORG_ADMIN rather than ORG_OWNER, unlike the PATCH beside it: reading the
	// impact changes nothing, and an administrator deciding whether to ASK for
	// the policy should not need the authority to impose it.
	"GET /v1/organizations/{org_id}/mfa-impact": {Role: OrgAdmin, Scope: ScopeOrganization},
	"DELETE /v1/organizations/{org_id}":         {Role: InstanceOwner, Scope: ScopeInstance},

	// --- Projects (P1-17) ---
	//
	// All organization-scoped: a project belongs to exactly one tenant, and the
	// organization is in the path. DELETE needs ORG_OWNER because it is the
	// only destructive one — and it still refuses while anything is attached.
	"GET /v1/organizations/{org_id}/projects":                 {Role: OrgAdmin, Scope: ScopeOrganization},
	"POST /v1/organizations/{org_id}/projects":                {Role: OrgAdmin, Scope: ScopeOrganization},
	"GET /v1/organizations/{org_id}/projects/{project_id}":    {Role: OrgAdmin, Scope: ScopeOrganization},
	"PATCH /v1/organizations/{org_id}/projects/{project_id}":  {Role: OrgAdmin, Scope: ScopeOrganization},
	"DELETE /v1/organizations/{org_id}/projects/{project_id}": {Role: OrgOwner, Scope: ScopeOrganization},

	// --- Applications (P1-18) ---
	//
	// Organization-scoped like everything nested under one. DELETE is the only
	// one raised: deleting a registration stops every login through that client
	// at once, without warning to the consumer application.
	//
	// Rotation deliberately stays at ORG_ADMIN. It is the response to a
	// suspected leak, and a control that needs the organization owner woken up
	// is a control that gets skipped at 3am. It is loud in the audit log instead.
	"GET /v1/organizations/{org_id}/projects/{project_id}/applications":                                 {Role: OrgAdmin, Scope: ScopeOrganization},
	"POST /v1/organizations/{org_id}/projects/{project_id}/applications":                                {Role: OrgAdmin, Scope: ScopeOrganization},
	"GET /v1/organizations/{org_id}/projects/{project_id}/applications/{application_id}":                {Role: OrgAdmin, Scope: ScopeOrganization},
	"PATCH /v1/organizations/{org_id}/projects/{project_id}/applications/{application_id}":              {Role: OrgAdmin, Scope: ScopeOrganization},
	"POST /v1/organizations/{org_id}/projects/{project_id}/applications/{application_id}/rotate-secret": {Role: OrgAdmin, Scope: ScopeOrganization},
	"DELETE /v1/organizations/{org_id}/projects/{project_id}/applications/{application_id}":             {Role: OrgOwner, Scope: ScopeOrganization},

	// --- Roles (P2-02) ---
	//
	// The first project-scoped routes in the API. `PROJECT_OWNER` over the
	// project in the path — which an ORG_ADMIN or ORG_OWNER of the containing
	// organization also satisfies (`P2-05`, `PG-32`), so this does not take
	// anything away from an administrator who has it today.
	//
	// DELETE is NOT raised to ORG_OWNER, unlike projects and applications.
	// Those raised it because deleting one is irreversible and silently breaks
	// consumers; a role delete is already refused while any grant references
	// it, so the destructive case cannot be reached by surprise — and an
	// operator who cannot tidy up an unused role will leave it there instead.
	"GET /v1/organizations/{org_id}/projects/{project_id}/roles":              {Role: ProjectOwner, Scope: ScopeProject},
	"POST /v1/organizations/{org_id}/projects/{project_id}/roles":             {Role: ProjectOwner, Scope: ScopeProject},
	"GET /v1/organizations/{org_id}/projects/{project_id}/roles/{role_id}":    {Role: ProjectOwner, Scope: ScopeProject},
	"PATCH /v1/organizations/{org_id}/projects/{project_id}/roles/{role_id}":  {Role: ProjectOwner, Scope: ScopeProject},
	"DELETE /v1/organizations/{org_id}/projects/{project_id}/roles/{role_id}": {Role: ProjectOwner, Scope: ScopeProject},

	// Project Grants (P4-01): the GRANTING side's routes. PROJECT_OWNER over the
	// project, as for roles — delegating a project is its owner's decision. A
	// receiving organization's PROJECT_GRANT_OWNER holds nothing here; its view
	// of a grant is its own organization's routes (P4-06).
	"GET /v1/organizations/{org_id}/projects/{project_id}/grants":               {Role: ProjectOwner, Scope: ScopeProject},
	"POST /v1/organizations/{org_id}/projects/{project_id}/grants":              {Role: ProjectOwner, Scope: ScopeProject},
	"GET /v1/organizations/{org_id}/projects/{project_id}/grants/{grant_id}":    {Role: ProjectOwner, Scope: ScopeProject},
	"DELETE /v1/organizations/{org_id}/projects/{project_id}/grants/{grant_id}": {Role: ProjectOwner, Scope: ScopeProject},

	// Delegated roles (P4-02, P4-03): the RECEIVING organization's routes.
	// PROJECT_GRANT_OWNER of the grant in the path, or an organization role
	// over the path organization, which satisfies it. The handler finds the
	// grant only by granted_org_id, so the granting organization's
	// administrators could not act here even through their own path (T4-4),
	// and it refuses a grant owner whose grant is revoked.
	// The receiving side's own list of what was delegated to it (P4-06).
	// ORG_ADMIN over the organization in the path: this is a view of the
	// organization's own affairs, not of one grant, so it is not
	// grant-scoped.
	"GET /v1/organizations/{org_id}/project-grants": {Role: OrgAdmin, Scope: ScopeOrganization},

	"GET /v1/organizations/{org_id}/project-grants/{grant_id}/user-grants":              {Role: ProjectGrantOwner, Scope: ScopeProjectGrant},
	"POST /v1/organizations/{org_id}/project-grants/{grant_id}/user-grants":             {Role: ProjectGrantOwner, Scope: ScopeProjectGrant},
	"PATCH /v1/organizations/{org_id}/project-grants/{grant_id}/user-grants/{user_id}":  {Role: ProjectGrantOwner, Scope: ScopeProjectGrant},
	"DELETE /v1/organizations/{org_id}/project-grants/{grant_id}/user-grants/{user_id}": {Role: ProjectGrantOwner, Scope: ScopeProjectGrant},

	// Who owns a received grant (P4-03). ORG_ADMIN of the receiving
	// organization: a grant owner cannot appoint another, and the granting
	// organization cannot appoint anyone.
	"GET /v1/organizations/{org_id}/project-grants/{grant_id}/owners":              {Role: OrgAdmin, Scope: ScopeOrganization},
	"POST /v1/organizations/{org_id}/project-grants/{grant_id}/owners":             {Role: OrgAdmin, Scope: ScopeOrganization},
	"DELETE /v1/organizations/{org_id}/project-grants/{grant_id}/owners/{user_id}": {Role: OrgAdmin, Scope: ScopeOrganization},

	// --- Users (P1-19) ---
	//
	// Every one is ORG_ADMIN, and nothing is raised to ORG_OWNER. That is a
	// deliberate departure from projects and applications: those raised DELETE
	// because it is irreversible, and there is no irreversible operation here.
	// Deactivation is the REVERSIBLE thing the card asks for instead of
	// deletion, so raising it would make the safe action harder than the unsafe
	// one it replaced — and administrators route around that.
	"GET /v1/organizations/{org_id}/users":                           {Role: OrgAdmin, Scope: ScopeOrganization},
	"POST /v1/organizations/{org_id}/users":                          {Role: OrgAdmin, Scope: ScopeOrganization},
	"GET /v1/organizations/{org_id}/users/{user_id}":                 {Role: OrgAdmin, Scope: ScopeOrganization},
	"PATCH /v1/organizations/{org_id}/users/{user_id}":               {Role: OrgAdmin, Scope: ScopeOrganization},
	"POST /v1/organizations/{org_id}/users/{user_id}/deactivate":     {Role: OrgAdmin, Scope: ScopeOrganization},
	"POST /v1/organizations/{org_id}/users/{user_id}/reactivate":     {Role: OrgAdmin, Scope: ScopeOrganization},
	"POST /v1/organizations/{org_id}/users/{user_id}/password-reset": {Role: OrgAdmin, Scope: ScopeOrganization},

	// Clearing somebody else's second factor (P3-04).
	//
	// ORG_ADMIN, the same level as the password reset beside it, and for the
	// same reason: both hand an account back to somebody who cannot currently
	// reach it, and neither gives the administrator a credential of their own.
	// A lower bar would make the recovery path the cheapest way into any
	// account in the organization.
	"POST /v1/organizations/{org_id}/users/{user_id}/mfa-reset": {Role: OrgAdmin, Scope: ScopeOrganization},

	// --- User grants (P2-03) ---
	//
	// ORG_ADMIN over the organization, NOT the project scope `P2-02` uses.
	// The path is about a user, so a project-scoped caller who could reach it
	// would be able to enumerate the organization's users one grant request at
	// a time — a narrower role buying a wider read.
	//
	// Nothing is raised to ORG_OWNER. Granting roles is the routine work of
	// administering an organization, and the escalation these routes actually
	// have to prevent — an administrator granting to THEMSELVES — is refused
	// in the handler, because no role requirement can express it.
	"GET /v1/organizations/{org_id}/users/{user_id}/grants":                 {Role: OrgAdmin, Scope: ScopeOrganization},
	"POST /v1/organizations/{org_id}/users/{user_id}/grants":                {Role: OrgAdmin, Scope: ScopeOrganization},
	"PATCH /v1/organizations/{org_id}/users/{user_id}/grants/{project_id}":  {Role: OrgAdmin, Scope: ScopeOrganization},
	"DELETE /v1/organizations/{org_id}/users/{user_id}/grants/{project_id}": {Role: OrgAdmin, Scope: ScopeOrganization},

	// --- Authorization checks (P2-06) ---
	//
	// ORG_ADMIN is deliberately NOT required. The caller is a consumer
	// application asking about its own users in its own project — requiring an
	// administrative role would mean every service that checks a permission
	// holds an administrative one, which is the opposite of least privilege.
	//
	// `Member` is the requirement: a valid token for this organization, and
	// nothing more. What bounds the endpoint is that the organization AND the
	// project both come from the token, so a caller can only ask about its own
	// project's grants — see the handler.
	"POST /v1/authz/check": {Role: Member, Scope: ScopeOrganization},

	// --- Audit log (P1-20) ---
	//
	// One entry, and there will never be more. The table is append-only at the
	// database level, so a write route here would be an API offering a way
	// around a privilege guarantee. ORG_ADMIN because the log records who did
	// what, which is not general-readable.
	"GET /v1/organizations/{org_id}/events": {Role: OrgAdmin, Scope: ScopeOrganization},
}

// PolicyKey names a route the way Policy does.
func PolicyKey(method, pattern string) string {
	return method + " " + strings.TrimSuffix(pattern, "/")
}

// RequirementFor returns what a request must satisfy, and whether the route was
// annotated at all.
//
// The bool is not decoration. A caller that ignores it and uses the zero value
// gets default-refuse, which is correct; a caller that checks it can say WHY,
// which is the difference between an operator seeing "no grant of
// INSTANCE_OWNER over " and seeing "this route has no declared permission".
func RequirementFor(r *http.Request) (Requirement, bool) {
	rc := chi.RouteContext(r.Context())
	if rc == nil {
		return Requirement{}, false
	}
	req, ok := Policy[PolicyKey(r.Method, rc.RoutePattern())]
	return req, ok
}

// Guard is Require with the requirement looked up rather than passed.
//
// Registered as a middleware on the generated router, where every operation
// gets the same chain and the route pattern is the only thing distinguishing
// them.
func (m *Middleware) Guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, annotated := RequirementFor(r)
		if !annotated && m.Log != nil {
			// Loud, because the request is about to be refused for a reason
			// that looks like a permission problem and is actually a missing
			// registration. Without this line an operator would go looking at
			// the caller's roles.
			m.Log.Error("a /v1 route has no declared permission and is therefore unreachable",
				"method", r.Method, "pattern", routePattern(r))
		}
		m.Require(req, next).ServeHTTP(w, r)
	})
}

// PolicyRoutes lists the annotated routes, sorted. For tests and for a
// reviewer who wants the permission surface as a list.
func PolicyRoutes() []string {
	routes := make([]string, 0, len(Policy))
	for route := range Policy {
		routes = append(routes, route)
	}
	sort.Strings(routes)
	return routes
}
