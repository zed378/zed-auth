import { useMemo } from "react";
import { useAdministeredOrganizations, useOrgId, useReceivedGrants } from "../../lib/api/queries";
import { ADVANCED_NAV_DISCLOSURE, type DisclosureContext } from "./navigationDisclosure";

/** Server-backed relevance inputs for the active organization's navigation. */
export function useNavigationDisclosure(): DisclosureContext {
  const orgId = useOrgId();
  const organizations = useAdministeredOrganizations(orgId !== null);
  const current = organizations.data?.find((organization) => organization.id === orgId);
  const grantRule = ADVANCED_NAV_DISCLOSURE.find((rule) => rule.feature === "project-grants");
  const canManageGrants = current?.roles.some((role) => grantRule?.managerRoles.includes(role)) ?? false;
  // listReceivedProjectGrants requires ORG_ADMIN or higher, just like /granted-projects.
  // Every permitted reader already qualifies by role. Probing other orgs would return 403.
  const grants = useReceivedGrants(canManageGrants ? orgId : null);

  return useMemo(() => ({
    // Keep cached active-org data through refetches. Token roles have no org scope.
    existingFeatures: new Set(grants.data && grants.data.length > 0 ? ["project-grants"] : []),
    managerRoles: new Set(current?.roles ?? []),
  }), [grants.data, current?.roles]);
}
