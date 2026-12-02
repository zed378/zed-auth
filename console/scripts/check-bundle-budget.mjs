import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { gzipSync } from "node:zlib";

const consoleRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const dist = resolve(process.argv[2] ?? resolve(consoleRoot, "dist"));
const budgetFile = resolve(process.argv[3] ?? resolve(consoleRoot, "scripts/bundle-budgets.json"));
const rows = [];

try {
  const budgets = JSON.parse(readFileSync(budgetFile, "utf8"));
  const manifest = JSON.parse(readFileSync(resolve(dist, ".vite/manifest.json"), "utf8"));
  const sizes = new Map();

  function staticFiles(source, files = new Set(), visited = new Set()) {
    if (visited.has(source)) return files;
    visited.add(source);
    const chunk = manifest[source];
    if (!chunk?.file) throw new Error(`Missing manifest chunk: ${source}`);
    files.add(chunk.file);
    for (const dependency of chunk.imports ?? []) staticFiles(dependency, files, visited);
    return files;
  }

  function measure(source, limit, exclude = new Set()) {
    try {
      if (!Number.isSafeInteger(limit) || limit <= 0) throw new Error(`Invalid budget: ${source}`);
      let bytes = 0;
      for (const file of staticFiles(source)) {
        if (exclude.has(file)) continue;
        if (!sizes.has(file)) sizes.set(file, gzipSync(readFileSync(resolve(dist, file))).length);
        bytes += sizes.get(file);
      }
      rows.push([source, bytes, limit, bytes > limit ? "OVER" : "PASS"]);
    } catch (error) {
      rows.push([source, "-", limit, `MISSING / INVALID: ${error.message}`]);
    }
  }

  measure(budgets.entry.source, budgets.entry.gzipBytes);
  // A route visit reuses the entry graph already downloaded by the browser.
  const initial = staticFiles(budgets.entry.source);
  if (Object.keys(budgets.routes).length === 0) throw new Error("No route budgets configured");
  for (const [source, limit] of Object.entries(budgets.routes)) measure(source, limit, initial);
  // A lazy route added without a budget would otherwise never be measured.
  for (const [source, chunk] of Object.entries(manifest)) {
    if (chunk.isDynamicEntry && source.startsWith("src/pages/") && !(source in budgets.routes)) {
      rows.push([source, "-", "-", "MISSING / INVALID: lazy route has no budget"]);
    }
  }
} catch (error) {
  rows.push(["Build / manifest / budgets", "-", "-", `MISSING / INVALID: ${error.message}`]);
}

const table = [["Source (static JS graph)", "Gzip bytes", "Budget bytes", "Result"], ...rows].map((row) => row.map(String));
const widths = table[0].map((_, column) => Math.max(...table.map((row) => row[column].length)));
for (const row of table) console.log(row.map((value, column) => value.padEnd(widths[column])).join(" | "));
if (rows.some((row) => row[3] !== "PASS")) process.exitCode = 1;
