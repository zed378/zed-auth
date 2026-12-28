import type { Locator, Page } from "@playwright/test";
import axe from "axe-core";
import { ROUTE_PERMISSIONS } from "../src/app/permissions";
import { expect as baseExpect, test, type SeededUser } from "./fixtures";

test.describe.configure({ timeout: 240_000 });
const expect = baseExpect.configure({ timeout: 15_000 });

async function scan(page: Page, route: string) {
  await expect(page.locator('[aria-busy="true"]')).toHaveCount(0);
  await page.evaluate(axe.source);
  const failures = await page.evaluate(async () => {
    await document.fonts.ready;
    const result = await (window as typeof window & { axe: typeof axe }).axe.run(document, {
      runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"] },
    });
    return result.violations.flatMap(({ id, nodes }) => nodes.map(node => `${id} ${node.target.join(" ")}`));
  });
  expect.soft(failures.map(failure => `${route} at ${page.viewportSize()?.width}px ${failure}`)).toEqual([]);
}

async function loginPage(page: Page) {
  await page.goto("/");
  await page.getByRole("button", { name: /continue to sign in/i }).click();
  await expect(page.getByLabel(/password/i)).toBeVisible();
}

async function signIn(page: Page, user: SeededUser) {
  await loginPage(page);
  await page.getByLabel(/email/i).fill(user.email);
  await page.getByLabel(/password/i).fill(user.password);
  await page.getByRole("button", { name: /sign in/i }).click();
  await expect(page.getByRole("button", { name: /sign out/i })).toBeVisible();
}

async function checkFocus(page: Page, opener: Locator, typed = false) {
  await expect(opener).toBeVisible();
  for (let i = 0; i < 60 && !await opener.evaluate(el => el.matches(":focus")); i++) {
    await page.keyboard.press("Tab");
  }
  await expect(opener).toBeFocused();
  await page.keyboard.press("Enter");
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  expect(await dialog.evaluate(el => el.contains(document.activeElement))).toBe(true);
  if (typed) await expect(dialog.getByRole("textbox")).toBeFocused();
  await page.keyboard.press("Tab");
  const focused = dialog.locator(":focus");
  await expect(focused).toHaveCount(1);
  const first = await focused.elementHandle();
  if (!first) throw new Error("No focused control after Tab");
  for (let i = 0; i < 30; i++) {
    await page.keyboard.press("Tab");
    expect(await dialog.evaluate(el => el.contains(document.activeElement))).toBe(true);
    if (await first.evaluate(el => el.matches(":focus"))) {
      expect(i).toBeGreaterThan(0);
      break;
    }
  }
  expect(await first.evaluate(el => el.matches(":focus"))).toBe(true);
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  await expect(opener).toBeFocused();
}

for (const width of [1440, 768]) {
  test.describe(`${width}px`, () => {
    test.use({ viewport: { width, height: 900 } });

    test("hosted pages meet WCAG 2.1 AA", async ({ page }) => {
      await loginPage(page);
      await scan(page, "/login");
      await page.getByLabel(/email/i).fill("accessibility@example.invalid");
      await page.getByLabel(/password/i).fill("incorrect");
      await page.getByRole("button", { name: "Sign in" }).click();
      await expect(page.getByRole("alert")).toBeVisible();
      await scan(page, "/login (failed)");
      await page.getByRole("link", { name: /forgot your password/i }).click();
      await expect(page.getByRole("button", { name: "Send the link" })).toBeVisible();
      await scan(page, "/login/forgot");
      await page.goto(`${process.env.E2E_AUTH_ISSUER}/oidc/logout`);
      await expect(page.getByRole("button", { name: "Sign out" })).toBeVisible();
      await scan(page, "/oidc/logout");
    });

    test("keyboard focus in modal, panel and typed confirmation", async ({ page, owner }) => {
      await signIn(page, owner);
      await page.goto("/projects");
      await checkFocus(page, page.getByRole("button", { name: "New project" }));
      await page.goto("/users");
      await checkFocus(page, page.getByRole("button", { name: "Invite user" }));
      await page.goto("/instance/organizations");
      await checkFocus(page, page.getByRole("button", { name: "Suspend", exact: true }).first(), true);
    });

    test("owner screens meet WCAG 2.1 AA", async ({ page, owner, project, application, organization, api }) => {
      const org = `/v1/organizations/${organization.id}`;
      const base = `${org}/projects/${project.id}`;
      const users = `${org}/users/${owner.id}/grants`;
      const key = `viewer-${project.id}`;
      const role = await api<{ id: string }>("POST", `${base}/roles`, { key, display_name: "Viewer", permission_keys: [] });
      const cleanup = [`${base}/roles/${role.id}`];
      try {
        await api("POST", users, { project_id: project.id, role_keys: [key] });
        cleanup.unshift(`${users}/${project.id}`);
        const grant = await api<{ id: string }>("POST", `${base}/grants`, {
          granted_org_id: process.env.E2E_PARTNER_ORG_ID, role_keys: [key],
        });
        cleanup.unshift(`${base}/grants/${grant.id}`);
        await signIn(page, owner);
        const main = page.getByRole("main");
        const row = main.locator("tbody tr").first();
        const screens = {
          "/": main.getByRole("table", { name: /audit events per day/i }),
          "/projects": main.getByRole("link", { name: project.name }),
          "/projects/:projectId": main.locator("tbody tr").filter({ hasText: application.id }),
          "/projects/:projectId/roles": main.getByText(key, { exact: true }),
          "/projects/:projectId/authorizations": main.getByText(key, { exact: true }),
          "/projects/:projectId/grants": row,
          "/users": main.locator(`a[href="/users/${owner.id}"]`),
          "/users/:userId": main.getByRole("heading", { name: "E2E User" }),
          "/granted-projects": row,
          "/policies": main.locator("fieldset").first(),
          "/audit-log": row,
          "/settings": main.locator("fieldset").first(),
          "/instance/organizations": row,
          "/account": main.getByText(owner.email, { exact: true }),
          "/missing-page": page.getByRole("heading", { name: "Page not found" }),
        };
        expect(Object.keys(screens).sort()).toEqual([...ROUTE_PERMISSIONS.map(r => r.path), "/account", "/missing-page"].sort());
        for (const [path, ready] of Object.entries(screens)) {
          await test.step(path, async () => {
            const url = path.replace(":projectId", project.id).replace(":userId", owner.id);
            await page.goto(url);
            if (path === "/users" || path.endsWith("/authorizations")) {
              await main.getByRole("searchbox").fill(owner.email);
              if (path !== "/users") await main.getByRole("button").filter({ hasText: owner.email }).click();
            }
            await expect(ready).toBeVisible();
            await expect(page).toHaveURL(url);
            await scan(page, path);
            if (path === "/account" && width === 768) {
              await page.setViewportSize({ width: 375, height: 812 });
              await expect(ready).toBeVisible();
              await scan(page, path);
              await page.setViewportSize({ width, height: 900 });
            }
          });
        }
      } finally {
        for (const path of cleanup) await api("DELETE", path);
      }
    });
  });
}
