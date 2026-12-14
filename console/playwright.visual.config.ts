import { existsSync, readFileSync } from "node:fs";
import { defineConfig } from "@playwright/test";
import workbench from "./playwright.workbench.config";

const lock = JSON.parse(readFileSync(new URL("./package-lock.json", import.meta.url), "utf8"));
const version = lock.packages["node_modules/@playwright/test"].version;
const image = `mcr.microsoft.com/playwright:v${version}-noble`;
const info = "/ms-playwright/.docker-info";
if (!existsSync(info) || JSON.parse(readFileSync(info, "utf8")).dockerImageName !== image) {
  throw new Error(`Visual tests require ${image}. Run npm run visual:docker or npm run visual:update.`);
}

process.env.WORKBENCH_VISUAL = "1";

export default defineConfig({
  ...workbench,
  testMatch: "visual.spec.ts",
  fullyParallel: true,
  workers: 4,
  updateSnapshots: "none",
  snapshotPathTemplate: "{testDir}/__screenshots__/{arg}{ext}",
  expect: { toHaveScreenshot: { threshold: 0.05, animations: "allow" } },
  use: { ...workbench.use, contextOptions: { reducedMotion: "reduce" } },
});
