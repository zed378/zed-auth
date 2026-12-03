/**
 * Manager-role vocabulary shared by route guards and navigation.
 * These strings intentionally match the API's manager_roles claim values.
 */
export const MANAGER_ROLES = [
  "INSTANCE_OWNER",
  "ORG_OWNER",
  "ORG_ADMIN",
  "PROJECT_OWNER",
  "PROJECT_GRANT_OWNER",
] as const;

export type ManagerRole = (typeof MANAGER_ROLES)[number];

export type ProtectedRoute =
  | "/"
  | "/projects"
  | "/projects/:projectId"
  | "/projects/:projectId/roles"
  | "/projects/:projectId/authorizations"
  | "/projects/:projectId/grants"
  | "/users"
  | "/users/:userId"
  | "/granted-projects"
  | "/policies"
  | "/audit-log"
  | "/settings"
  | "/instance/organizations";

export interface RoutePermission {
  path: ProtectedRoute;
  requiredRoles: readonly ManagerRole[];
}

const MANAGER_ORG_ROLES = ["ORG_ADMIN", "ORG_OWNER", "INSTANCE_OWNER"] as const satisfies readonly ManagerRole[];
const ORG_OWNER_ROLES = ["ORG_OWNER", "INSTANCE_OWNER"] as const satisfies readonly ManagerRole[];

export const ROUTE_PERMISSIONS: readonly RoutePermission[] = [
  { path: "/", requiredRoles: [] },
  { path: "/projects", requiredRoles: MANAGER_ORG_ROLES },
  { path: "/projects/:projectId", requiredRoles: MANAGER_ORG_ROLES },
  { path: "/projects/:projectId/roles", requiredRoles: MANAGER_ORG_ROLES },
  { path: "/projects/:projectId/authorizations", requiredRoles: MANAGER_ORG_ROLES },
  { path: "/projects/:projectId/grants", requiredRoles: MANAGER_ORG_ROLES },
  { path: "/users", requiredRoles: MANAGER_ORG_ROLES },
  { path: "/users/:userId", requiredRoles: MANAGER_ORG_ROLES },
  { path: "/granted-projects", requiredRoles: MANAGER_ORG_ROLES },
  { path: "/policies", requiredRoles: ORG_OWNER_ROLES },
  { path: "/audit-log", requiredRoles: MANAGER_ORG_ROLES },
  { path: "/settings", requiredRoles: ORG_OWNER_ROLES },
  { path: "/instance/organizations", requiredRoles: ["INSTANCE_OWNER"] },
];

export function routePermission(path: ProtectedRoute): RoutePermission {
  const permission = ROUTE_PERMISSIONS.find((entry) => entry.path === path);
  if (permission === undefined) throw new Error(`No permission declaration for route ${path}`);
  return permission;
}
