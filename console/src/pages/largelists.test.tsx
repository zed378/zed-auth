import { fireEvent, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { AuditLogPage } from "./AuditLogPage";
import { GrantedProjectsPage } from "./GrantedProjectsPage";
import { ProjectGrantsPage } from "./ProjectGrantsPage";
import { ProjectsPage } from "./ProjectsPage";
import { RolesPage } from "./RolesPage";
import { UsersPage } from "./UsersPage";
import { RequireAuth } from "../app/RequireAuth";
import { clearToken } from "../lib/auth/tokens";
import { renderScreen, signIn, stubApi } from "../test/harness";

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
});

const maximum = 100;
const date = "2026-09-01T00:00:00Z";
const label = (i: number) => `record-${i}`;
const lists = [
  { resource: "users", page: <UsersPage />, row: (id: string) => ({
    id, display_name: id, email: `${id}@example.test`, email_verified: true, status: "active",
  }) },
  { resource: "projects", page: <ProjectsPage />, row: (id: string) => ({ id, name: id, created_at: date }) },
  { resource: "roles", page: <RolesPage />, row: (id: string) => ({
    id, key: `key-${id}`, display_name: id, project_id: "p1", permission_keys: [],
    is_builtin: false, grant_count: 0, created_at: date, updated_at: date,
  }) },
  { resource: "events", page: <AuditLogPage />, row: (id: string) => ({
    id, actor_user_id: id, event_type: "user.login.success", occurred_at: date,
  }) },
];

describe.each(lists)("$resource", ({ resource, page, row }) => {
  function mount(paginate = false) {
    const requests: URLSearchParams[] = [];
    stubApi((url) => {
      const { pathname, searchParams } = new URL(url);
      if (resource === "roles" && pathname.endsWith("/projects")) {
        return { status: 200, body: { projects: [{ id: "p1", name: "Till" }] } };
      }
      if (!pathname.endsWith(`/${resource}`)) throw new Error(pathname);
      requests.push(searchParams);
      const first = requests.length === 1;
      const count = paginate ? Math.min(maximum, Number(searchParams.get("page_size"))) : maximum;
      return { status: 200, body: {
        [resource]: first ? Array.from({ length: count }, (_, i) => row(label(i))) : [row("last")],
        page_info: first && paginate ? { next_page_token: "opaque+cursor" } : {},
      } };
    });
    renderScreen(<RequireAuth requiredRoles={["ORG_ADMIN"]}>{page}</RequireAuth>, "/projects/p1/roles", "/projects/:projectId/roles");
    return requests;
  }

  it("renders every row in a maximum-size response", async () => {
    mount();
    await screen.findByText(label(0));
    const rows = screen.getByRole("table").querySelectorAll("tbody tr");
    expect(rows).toHaveLength(maximum);
    expect(screen.getAllByText(/^record-\d+$/).map((cell) => cell.textContent).sort())
      .toEqual(Array.from({ length: maximum }, (_, i) => label(i)).sort());
  });

  it("requests bounded pages and follows the cursor once without replaying page one", async () => {
    const requests = mount(true);
    if (resource === "events") {
      await screen.findByText(label(0));
      fireEvent.click(screen.getByRole("button", { name: "Next" }));
    }
    await screen.findByText("last");
    expect(requests.map((params) => params.get("page_token"))).toEqual([null, "opaque+cursor"]);
    for (const params of requests) {
      const size = Number(params.get("page_size"));
      expect(Number.isInteger(size)).toBe(true);
      expect(size).toBeGreaterThan(0);
      expect(size).toBeLessThanOrEqual(maximum);
    }
  });

  it("reserves the loaded column count in every skeleton row", async () => {
    mount();
    await expectSkeletonToMatch(label(0));
  });
});

async function expectSkeletonToMatch(loaded: string) {
  // In the console, the guard resolves the actions column before the first table render.
  await screen.findByRole("table", { busy: true });
  const skeleton = document.querySelectorAll<HTMLTableRowElement>('table[aria-busy="true"] tbody tr');
  expect(skeleton.length).toBeGreaterThan(0);
  const widths = Array.from(skeleton, (tr) => tr.cells.length);
  await screen.findByText(loaded);
  const columns = screen.getByRole("table").querySelectorAll("thead th").length;
  expect(widths).toEqual(widths.map(() => columns));
}

it.each([
  ["Project Grants", <ProjectGrantsPage />, "/projects/p1/grants", "/projects/:projectId/grants"],
  ["Granted Projects", <GrantedProjectsPage />, "/granted-projects", "/granted-projects"],
])("%s: the skeleton reserves the loaded column count", async (_, page, path, route) => {
  const grant = {
    id: "g1", project_id: "p1", project_name: "Till", granting_org_id: "org-2", granting_org_name: "Partner",
    granted_org_id: "org-2", granted_org_name: "Partner", granted_role_keys: ["cashier"], holder_count: 0,
    status: "active", created_at: date, revoked_at: null,
  };
  stubApi((url) => {
    const { pathname } = new URL(url);
    if (pathname.endsWith("/projects")) return { status: 200, body: { projects: [{ id: "p1", name: "Till" }] } };
    if (pathname.endsWith("/roles")) return { status: 200, body: { roles: [] } };
    return { status: 200, body: { grants: [grant] } };
  });
  renderScreen(<RequireAuth requiredRoles={["ORG_ADMIN"]}>{page}</RequireAuth>, path, route);
  await expectSkeletonToMatch("Partner");
});
