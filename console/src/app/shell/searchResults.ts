import type { components } from "../../lib/api/schema.gen";
import type { Collected } from "../../lib/api/queries";

type AdministeredOrganization = components["schemas"]["AdministeredOrganization"];
type Project = components["schemas"]["Project"];
type User = components["schemas"]["User"];

/**
 * Cap directory walks inside quick lookup so endpoints without server-side
 * search never walk an entire large tenant on every modal open.
 */
export const SEARCH_MAX_PAGES = 2;

const ORG_ADMIN_ROLES = new Set(["ORG_ADMIN", "ORG_OWNER", "INSTANCE_OWNER"]);

export function hasOrgAdminRole(roles: readonly string[]): boolean {
  return roles.some((role) => ORG_ADMIN_ROLES.has(role));
}

export async function fetchBoundedPages<T>(
  fetchPage: (pageToken: string | undefined) => Promise<{
    items: T[];
    next: string | null | undefined;
  }>,
  signal: AbortSignal | undefined,
  isCurrent: () => boolean,
  maxPages = SEARCH_MAX_PAGES,
): Promise<Collected<T>> {
  const items: T[] = [];
  let token: string | undefined;
  for (let page = 0; page < maxPages; page++) {
    if (signal?.aborted || !isCurrent()) {
      throw new DOMException("Aborted", "AbortError");
    }
    const { items: batch, next } = await fetchPage(token);
    if (signal?.aborted || !isCurrent()) {
      throw new DOMException("Aborted", "AbortError");
    }
    items.push(...batch);
    if (next === undefined || next === null || next === "") {
      return { items, complete: true };
    }
    token = next;
  }
  return { items, complete: false };
}

export type GlobalSearchResult = {
  id: string;
  kind: "Organization" | "Project" | "User";
  title: string;
  detail: string;
  to: string;
};

const matches = (query: string, ...values: Array<string | null | undefined>) => {
  const needle = query.trim().toLocaleLowerCase();
  return needle.length > 0 && values.some((value) => value?.toLocaleLowerCase().includes(needle));
};

/** Build result groups from data the server already scoped to the caller. */
export function buildSearchResults({
  query,
  activeOrgId,
  organizations,
  organizationsComplete = true,
  projects,
  users,
}: {
  query: string;
  activeOrgId: string;
  organizations: readonly AdministeredOrganization[];
  organizationsComplete?: boolean;
  projects: readonly Project[];
  users: readonly User[];
}): GlobalSearchResult[] {
  const orgs = organizations.length > 1 || !organizationsComplete
    ? organizations.filter((organization) => matches(query, organization.name, organization.id)).map((organization) => ({
      id: organization.id,
      kind: "Organization" as const,
      title: organization.name,
      detail: organization.id,
      to: `/?org=${encodeURIComponent(organization.id)}`,
    }))
    : [];
  const projectResults = activeOrgId === ""
    ? []
    : projects.filter((project) => matches(query, project.name, project.id)).map((project) => ({
      id: project.id,
      kind: "Project" as const,
      title: project.name,
      detail: project.id,
      to: `/projects/${encodeURIComponent(project.id)}?org=${encodeURIComponent(activeOrgId)}`,
    }));
  const userResults = activeOrgId === ""
    ? []
    : users.filter((user) => matches(query, user.display_name, user.username, user.email, user.id)).map((user) => ({
      id: user.id,
      kind: "User" as const,
      title: user.display_name || user.username || user.email,
      detail: user.email,
      to: `/users/${encodeURIComponent(user.id)}?org=${encodeURIComponent(activeOrgId)}`,
    }));
  return [...orgs, ...projectResults, ...userResults];
}

export function isResourceIdQuery(query: string): boolean {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(query.trim());
}
