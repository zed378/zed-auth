import { useMemo } from "react";
import { useAdministeredOrganizations, useOrgId } from "../lib/api/queries";
import type { ManagerRole } from "./permissions";

/** Console visibility only. The API checks each request independently. */
export function useManagerRoles() {
  const orgId = useOrgId();
  const organizations = useAdministeredOrganizations();
  const roles = useMemo(() => {
    const effective = new Set<string>();
    for (const org of organizations.data?.items ?? []) {
      for (const role of org.roles) {
        if (org.id === orgId || role === "INSTANCE_OWNER") effective.add(role);
      }
    }
    return effective;
  }, [organizations.data, orgId]);

  return { organizations, roles, hasRole: (...required: ManagerRole[]) => required.some(role => roles.has(role)) };
}
