import { describe, expect, it } from "vitest";

import { MANAGER_ROLES, ROUTE_PERMISSIONS, routePermission } from "./permissions";

describe("route permission declarations", () => {
  it("uses the manager-role values in the API vocabulary", () => {
    expect(MANAGER_ROLES).toEqual([
      "INSTANCE_OWNER",
      "ORG_OWNER",
      "ORG_ADMIN",
      "PROJECT_OWNER",
      "PROJECT_GRANT_OWNER",
    ]);
  });

  it("declares each protected route exactly once", () => {
    const paths = ROUTE_PERMISSIONS.map(({ path }) => path);
    expect(new Set(paths).size).toBe(paths.length);
    expect(paths).toEqual([
      "/",
      "/projects",
      "/projects/:projectId",
      "/projects/:projectId/roles",
      "/projects/:projectId/authorizations",
      "/projects/:projectId/grants",
      "/users",
      "/users/:userId",
      "/granted-projects",
      "/policies",
      "/audit-log",
      "/settings",
      "/instance/organizations",
    ]);
  });

  it("requires organization-manager roles for audit and owner roles for policies", () => {
    expect(routePermission("/audit-log").requiredRoles).toEqual([
      "ORG_ADMIN",
      "ORG_OWNER",
      "INSTANCE_OWNER",
    ]);
    expect(routePermission("/policies").requiredRoles).toEqual(["ORG_OWNER", "INSTANCE_OWNER"]);
  });
});
