import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { gzipSync } from "node:zlib";

function fixture(t) {
  const root = mkdtempSync(join(import.meta.dirname, "page-budget-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  mkdirSync(join(root, "css"));
  const files = {
    "index.html": `<script src="/main.js"></script><link rel="stylesheet" href="css/main.css">
      <link rel="preload" as="font" href="/text.woff2?v=1"><img src="ignore.png">`,
    "main.js": "start()",
    "css/main.css": `@font-face{src:url(../text.woff2)} @import './more.css';`,
    "css/more.css": `@font-face{src:url('/bold.woff2')}`,
    "text.woff2": "text",
    "bold.woff2": "bold",
  };
  for (const [name, contents] of Object.entries(files)) writeFileSync(join(root, name), contents);
  const bytes = Object.values(files).reduce((total, contents) => total + gzipSync(contents).length, 0);
  const budgets = { "index.html": bytes };
  function run(status, pattern) {
    const file = join(root, "budgets.json");
    writeFileSync(file, JSON.stringify(budgets));
    const result = spawnSync(process.execPath, [join(import.meta.dirname, "check-page-budget.mjs"), root, file], {
      encoding: "utf8", env: { ...process.env, SITE_BASE_URL: "/" },
    });
    assert.equal(result.status, status, result.stdout + result.stderr);
    assert.match(result.stdout, pattern);
  }
  return { root, budgets, bytes, run };
}

test("sums HTML, script, stylesheets and distinct fonts at the exact limit", (t) => {
  const { run, bytes } = fixture(t);
  run(0, new RegExp(`^index\\.html \\| ${bytes} \\| ${bytes} \\| PASS$`, "m"));
});

test("rejects a single byte over budget", (t) => {
  const { budgets, run } = fixture(t);
  budgets["index.html"]--;
  run(1, /index\.html.*OVER/);
});

test("rejects a missing budgeted page", (t) => {
  const { budgets, run } = fixture(t);
  budgets["docs/index.html"] = 100;
  run(1, /docs\/index\.html.*MISSING/);
});

test("rejects a missing font in an imported stylesheet", (t) => {
  const { root, run } = fixture(t);
  rmSync(join(root, "bold.woff2"));
  run(1, /MISSING.*bold\.woff2/);
});

test("counts one format per face, and only faces that cover Latin text", (t) => {
  const { root, bytes, budgets, run } = fixture(t);
  writeFileSync(join(root, "extra.woff2"), "extra");
  const css = readFileSync(join(root, "css/main.css"), "utf8")
    + `@font-face{src:url(/absent.woff2);unicode-range:u+0400-045f}`
    + `@font-face{src:url(/extra.woff2) format("woff2"),url(/absent.woff);unicode-range:u+00??,u+0131}`;
  const before = gzipSync(readFileSync(join(root, "css/main.css"))).length;
  writeFileSync(join(root, "css/main.css"), css);
  budgets["index.html"] = bytes - before + gzipSync(css).length + gzipSync("extra").length;
  run(0, new RegExp(`^index\\.html \\| ${budgets["index.html"]} \\|.*PASS$`, "m"));
});

test("rejects a new locale without a landing budget", (t) => {
  const { root, run } = fixture(t);
  mkdirSync(join(root, "fr"));
  writeFileSync(join(root, "fr/index.html"), '<html lang="fr">');
  run(1, /fr\/index\.html.*no budget/);
});

test("says when a landing page is allowed more than the console", (t) => {
  const { budgets, run } = fixture(t);
  const file = join(import.meta.dirname, "../..", "console", "scripts/bundle-budgets.json");
  const { entry, routes } = JSON.parse(readFileSync(file, "utf8"));
  budgets["index.html"] = entry.gzipBytes + Math.max(...Object.values(routes));
  run(0, /index\.html.*PASS\n\s+target not met/);
});
