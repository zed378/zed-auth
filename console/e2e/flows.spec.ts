import { readFileSync } from "node:fs";
import type { Page } from "@playwright/test";
import { ROUTE_PERMISSIONS } from "../src/app/permissions";
import { expect as baseExpect, test, type SeededProject, type SeededUser } from "./fixtures";

test.describe.configure({ timeout: 120_000 });
const expect = baseExpect.configure({ timeout: 15_000 });

async function signIn(page: Page, user: SeededUser) {
  await page.goto("/");
  await page.getByRole("button", { name: /continue to sign in/i }).click();
  await page.getByLabel(/email/i).fill(user.email);
  await page.getByLabel(/password/i).fill(user.password);
  await page.getByRole("button", { name: /sign in/i }).click();
  await expect(page.getByRole("button", { name: /sign out/i })).toBeVisible();
}

test("invite a user and assign their first project role", async ({ page, admin, project, api }) => {
  const org = `/v1/organizations/${project.orgId}`;
  const email = `${project.name}@example.test`;
  const role = `viewer-${project.id}`;
  await api("POST", `${org}/projects/${project.id}/roles`, { key: role, display_name: "Viewer", permission_keys: [] });
  await signIn(page, admin);
  await page.goto("/users");
  await page.getByRole("button", { name: "Invite user" }).click();
  await page.getByRole("textbox", { name: /email address/i }).fill(email);
  await page.getByRole("textbox", { name: /display name/i }).fill(project.name);
  await page.getByRole("button", { name: "Next" }).click();
  await page.getByRole("checkbox", { name: /no access yet/i }).check();
  await page.getByRole("button", { name: "Send invitation" }).click();
  await page.getByRole("searchbox", { name: "Search users" }).fill(email);
  await expect(page.getByRole("row").filter({ hasText: email })).toContainText(/invited/i);
  const { users } = await api<{ users: { id: string; email: string; status: string }[] }>(
    "GET", `${org}/users?search=${encodeURIComponent(email)}`,
  );
  expect(users).toMatchObject([{ email, status: "invited" }]);
  const path = `${org}/users/${users[0].id}`;
  try {
    expect(await api("GET", `${path}/grants`)).toMatchObject({ grants: [] });
    await page.goto(`/projects/${project.id}/authorizations`);
    await page.getByRole("searchbox", { name: /find a user/i }).fill(email);
    await page.getByRole("button").filter({ hasText: email }).click();
    await expect(page.getByText(/No access\./i)).toBeVisible();
    await page.getByRole("button", { name: /grant access/i }).click();
    await page.getByRole("checkbox", { name: new RegExp(role) }).check();
    await page.getByRole("button", { name: /save roles/i }).click();
    await expect(page.getByRole("dialog")).toBeHidden();
    await expect(page.getByText(role, { exact: true })).toBeVisible();
    expect(await api("GET", `${path}/grants`)).toMatchObject({ grants: [{ project_id: project.id, role_keys: [role] }] });
  } finally {
    await api("POST", `${path}/deactivate`);
  }
});

function screens(projectId: string, userId: string, orgId: string) {
  const org = `/v1/organizations/${orgId}`;
  const project = `${org}/projects/${projectId}`;
  return {
    "/projects": ["Projects", `${org}/projects`],
    "/projects/:projectId": ["Applications", `${project}/applications`],
    "/projects/:projectId/roles": ["Roles", `${project}/roles`],
    "/projects/:projectId/authorizations": ["Authorizations", `${org}/users/${userId}/grants`],
    "/projects/:projectId/grants": ["Project Grants", `${project}/grants`],
    "/users": ["Users", `${org}/users`],
    "/users/:userId": ["E2E User", `${org}/users/${userId}`],
    "/granted-projects": ["Granted Projects", `${org}/project-grants`],
    "/policies": ["Access policies", org],
    "/audit-log": ["Audit log", `${org}/events`],
    "/settings": ["Organization settings", org],
    "/instance/organizations": ["Organizations", "/v1/organizations"],
  } as const;
}

test("direct URLs and API reads refuse an ordinary user", async ({ page, user, project }) => {
  await checkRoutes(page, user, project, "user");
});

test("direct URLs and API reads allow an instance owner", async ({ page, owner, project }) => {
  await checkRoutes(page, owner, project, "owner");
});

async function checkRoutes(page: Page, user: SeededUser, project: SeededProject, actor: "user" | "owner") {
    const cases = screens(project.id, user.id, project.orgId);
    const routes = readFileSync("src/app/routes.tsx", "utf8");
    const paths = Array.from(routes.matchAll(/<Route\b([^>]*)>/g), ([, props]) => props.match(/\bpath=["']([^"']+)["']/)?.[1]);
    expect(paths.sort()).toEqual(["*", "/auth/callback", "/auth/silent", ...ROUTE_PERMISSIONS.map(r => r.path)].sort());
    expect(Object.keys(cases).sort()).toEqual(ROUTE_PERMISSIONS.filter(r => r.requiredRoles.length).map(r => r.path).sort());
    const issuer = process.env.E2E_AUTH_ISSUER;
    const login = page.waitForResponse(r => r.url() === `${issuer}/oauth/token` && r.request().method() === "POST");
    await signIn(page, user);
    const { access_token } = await (await login).json();
    for (const [path, [heading, read]] of Object.entries(cases)) {
      await test.step(path, async () => {
        const url = path.replace(":projectId", project.id).replace(":userId", user.id);
        await page.goto(url);
        const title = page.getByRole("heading", { name: heading, exact: true, level: 1 });
        if (actor === "user") {
          await expect(page.getByRole("heading", { name: "You do not have access to this" })).toBeVisible();
          await expect(page.getByRole("table")).toHaveCount(0);
          await expect(page.getByRole("main")).not.toContainText(project.name);
          await expect(page.getByRole("main")).not.toContainText(user.email);
          // This heading comes from the API's refusal, not from RequireAuth:
          // the console does not read the role claim the service issues.
        } else {
          await expect(title).toBeVisible();
          await expect(page.getByRole("heading", { name: "You do not have access to this" })).toHaveCount(0);
          if (path === "/projects") await expect(page.getByRole("link", { name: project.name })).toBeVisible();
        }
        await expect(page).toHaveURL(url);
        const response = await page.request.get(`${issuer}${read}`, {
          headers: { Authorization: `Bearer ${access_token}` },
        });
        const concealed = path === "/projects/:projectId/roles" || path === "/projects/:projectId/grants";
        expect.soft(response.status(), read).toBe(actor === "owner" ? 200 : concealed ? 404 : 403);
      });
    }
}

test("switching organizations clears project data even after Back", async ({ page, owner, project }) => {
  await signIn(page, owner);
  await page.getByRole("navigation").getByRole("link", { name: "Projects", exact: true }).click();
  const previous = page.getByRole("link", { name: project.name });
  await expect(previous).toBeVisible();
  const banner = page.getByRole("banner");
  await banner.getByRole("button", { name: /organization e2e$/i }).click();
  await banner.getByRole("button", { name: /^e2e-partner/i }).click();
  await expect(banner.getByRole("button", { name: /organization e2e-partner/i })).toBeVisible();
  await expect(page.getByRole("link", { name: process.env.E2E_RECEIVED_PROJECT_NAME, exact: true })).toBeVisible();
  await expect(page.getByRole("main")).not.toContainText(project.name);
  await page.goBack();
  await expect(page.getByRole("heading", { level: 1, name: "e2e-partner" })).toBeVisible();
  await expect(page.getByRole("main")).not.toContainText(project.name);
});
