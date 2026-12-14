import { expect, test } from "@playwright/test";

// The service E2E config also discovers every *.spec.ts in this directory.
if (process.env.WORKBENCH_VISUAL === "1") {
  test.beforeEach(async ({ page }) => {
    // Keep the toast visible even when the preceding groups take over ten seconds.
    await page.clock.install({ time: new Date("2026-01-01T00:00:00Z") });
    await page.clock.pauseAt(new Date("2026-01-01T00:00:01Z"));
    await page.goto("/workbench.html");
    await page.getByLabel("Organization accent (hex)").fill("#005a9c");
    await expect(page.locator("main > div > div").last()).toHaveCSS("--color-accent", "#005a9c");
  });

  for (const width of [1440, 1200, 900, 599]) {
    test.describe(`${width}px`, () => {
      test.use({ viewport: { width, height: 900 } });
      for (const [index, theme] of ["default", "branded"].entries()) {
        test(theme, async ({ page }) => {
          const groups = page.locator("main > div > div").nth(index).locator(":scope > section");
          await expect(groups.first()).toBeVisible();
          for (const group of await groups.all()) {
            const name = (await group.locator(":scope > h3").innerText()).toLowerCase().replace(/[^a-z0-9]+/g, "-");
            await expect(group).toHaveScreenshot(`${name}-${width}-${theme}.png`);
          }
        });
      }
    });
  }

  test("reduced motion removes animations and transitions", async ({ page }) => {
    for (const opener of [null, "Open modal", "Open side panel"]) {
      if (opener) {
        await page.getByRole("button", { name: opener, exact: true }).first().click();
        await expect(page.getByRole("dialog")).toBeVisible();
      }
      const moving = await page.locator("body *").evaluateAll(elements => elements.flatMap(element => {
        const style = getComputedStyle(element);
        const durations = `${style.animationDuration},${style.transitionDuration}`;
        return durations.split(",").some(value => parseFloat(value) > 0) ? [element.outerHTML.slice(0, 140)] : [];
      }));
      expect(moving, opener ?? "inline examples").toEqual([]);
      if (opener) {
        await page.keyboard.press("Escape");
        await expect(page.getByRole("dialog")).toHaveCount(0);
      }
    }
  });
}
