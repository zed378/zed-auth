import { spawnSync } from "node:child_process";
import { mkdtempSync, mkdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { gzipSync } from "node:zlib";
import { afterEach, expect, it } from "vitest";

const checker = join(dirname(fileURLToPath(import.meta.url)), "check-bundle-budget.mjs");
const directories = [];
afterEach(() => {
  for (const directory of directories.splice(0)) rmSync(directory, { recursive: true, force: true });
});

function fixture() {
  const root = mkdtempSync(join(tmpdir(), "bundle-budget-"));
  directories.push(root);
  mkdirSync(join(root, ".vite"));
  const files = { "entry.js": "entry();", "shared.js": "shared();", "nested.js": "nested();", "route.js": "route();", "route-shared.js": "routeShared();" };
  for (const [name, contents] of Object.entries(files)) writeFileSync(join(root, name), contents);
  const manifest = {
    "index.html": { file: "entry.js", isEntry: true, imports: ["shared", "nested"], dynamicImports: ["src/pages/TestPage.tsx"] },
    shared: { file: "shared.js", imports: ["nested"] },
    nested: { file: "nested.js" },
    "src/pages/TestPage.tsx": { file: "route.js", isDynamicEntry: true, imports: ["shared", "route-shared"] },
    "route-shared": { file: "route-shared.js" },
  };
  const size = (name) => gzipSync(files[name]).length;
  const budgets = { entry: { source: "index.html", gzipBytes: size("entry.js") + size("shared.js") + size("nested.js") }, routes: { "src/pages/TestPage.tsx": size("route.js") + size("route-shared.js") } };
  const run = () => {
    writeFileSync(join(root, ".vite/manifest.json"), JSON.stringify(manifest));
    writeFileSync(join(root, "budgets.json"), JSON.stringify(budgets));
    const result = spawnSync(process.execPath, [checker, root, join(root, "budgets.json")], { encoding: "utf8" });
    return { status: result.status, output: result.stdout + result.stderr };
  };
  return { root, manifest, budgets, run };
}

it("passes at exact limits, deduplicating transitive imports and excluding dynamic imports", () => {
  const { run } = fixture();
  const result = run();
  expect(result.output).toContain("PASS");
  expect(result.output).toContain("Gzip bytes");
  expect(result.status).toBe(0);
});

it("fails when the entry static graph is one byte over budget", () => {
  const { budgets, run } = fixture();
  budgets.entry.gzipBytes--;
  const result = run();
  expect(result.status).toBe(1);
  expect(result.output).toMatch(/index\.html.*OVER/);
});

it("fails when a route and its additional static imports exceed budget", () => {
  const { budgets, run } = fixture();
  budgets.routes["src/pages/TestPage.tsx"]--;
  const result = run();
  expect(result.status).toBe(1);
  expect(result.output).toMatch(/TestPage\.tsx.*OVER/);
});

it("fails when a budgeted route source was renamed", () => {
  const { manifest, run } = fixture();
  manifest["src/pages/RenamedPage.tsx"] = manifest["src/pages/TestPage.tsx"];
  delete manifest["src/pages/TestPage.tsx"];
  const result = run();
  expect(result.status).toBe(1);
  expect(result.output).toMatch(/TestPage\.tsx.*MISSING/);
});

it("fails when a lazy route has no budget", () => {
  const { manifest, run } = fixture();
  manifest["src/pages/NewPage.tsx"] = { file: "route.js", isDynamicEntry: true };
  const result = run();
  expect(result.status).toBe(1);
  expect(result.output).toMatch(/NewPage\.tsx.*no budget/);
});

it("fails when the build directory is absent", () => {
  const { root, run } = fixture();
  run();
  rmSync(root, { recursive: true });
  const result = spawnSync(process.execPath, [checker, root], { encoding: "utf8" });
  expect(result.status).toBe(1);
  expect(result.stdout + result.stderr).toContain("manifest");
});

it("fails when a manifested static import file is absent", () => {
  const { root, run } = fixture();
  rmSync(join(root, "nested.js"));
  const result = run();
  expect(result.status).toBe(1);
  expect(result.output).toContain("nested.js");
});
