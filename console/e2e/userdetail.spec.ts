import { expect, test } from "./fixtures";
import type { Page } from "@playwright/test";

async function signIn(page: Page, user: { email: string; password: string }): Promise<void> {
  await page.goto("/");
  await page.getByRole("button", { name: /continue to sign in/i }).click();
  await page.getByLabel(/email/i).fill(user.email);
  await page.getByLabel(/password/i).fill(user.password);
  await page.getByRole("button", { name: /sign in/i }).click();
  await expect(page.getByRole("button", { name: /sign out/i })).toBeVisible();
}

test.describe("user detail profile", () => {
  test("saves profile edits through the console and reflects them through the API", async ({
    page,
    admin,
    organization,
    user,
    api,
  }) => {
    await signIn(page, admin);
    await page.goto(`/users/${user.id}?tab=profile`);
    await expect(page.getByRole("heading", { name: "E2E User" })).toBeVisible();

    const updatedName = `Console profile ${Date.now()}`;
    await page.getByRole("button", { name: "Edit profile" }).click();
    await page.getByRole("textbox", { name: "Display name" }).fill(`  ${updatedName}  `);
    await page.getByRole("button", { name: "Save profile" }).click();

    await expect(page.getByRole("status")).toHaveText("Profile saved.");
    await expect(page.getByRole("heading", { name: updatedName })).toBeVisible();
    const saved = await api<{ display_name: string }>(
      "GET",
      `/v1/organizations/${organization.id}/users/${user.id}`,
    );
    expect(saved.display_name).toBe(updatedName);

    await page.getByRole("tab", { name: "Grants" }).click();
    await expect(page).toHaveURL(/tab=grants/);
    await page.goBack();
    await expect(page).toHaveURL(/tab=profile/);
    await expect(page.getByRole("tab", { name: "Profile" })).toHaveAttribute("aria-selected", "true");
  });
});
