import { readFileSync, readdirSync, existsSync } from "node:fs";
import { resolve } from "node:path";
import { gzipSync } from "node:zlib";
import { load } from "cheerio";

const build = resolve(process.argv[2] ?? resolve(import.meta.dirname, "../build"));
const budgetFile = process.argv[3] ?? resolve(import.meta.dirname, "page-budgets.json");
const root = new URL(process.env.SITE_BASE_URL ?? "/", process.env.SITE_URL ?? "https://zedth.my.id");
const font = /\.(woff2?|ttf|otf|eot)$/i;

function measure(page) {
  const files = new Set();
  let bytes = 0;
  function add(url, type) {
    if (url.protocol === "data:") return;
    if (url.origin !== root.origin || !url.pathname.startsWith(root.pathname)) {
      throw new Error(`Cannot measure ${url.href}`);
    }
    const file = decodeURIComponent(url.pathname.slice(root.pathname.length));
    if (files.has(file)) return;
    files.add(file);
    const contents = readFileSync(resolve(build, file));
    bytes += gzipSync(contents).length;
    if (type === "style") styles(contents.toString(), url);
    if (type !== "html") return;
    const $ = load(contents.toString());
    $("script[src]").each((_, el) => add(new URL(el.attribs.src, url), "script"));
    $("link[href]").each((_, { attribs: { rel, href, as } }) => {
      const asset = new URL(href, url);
      if (rel === "stylesheet" || as === "style") add(asset, "style");
      else if (rel === "modulepreload" || as === "script" || as === "font" || font.test(asset.pathname)) add(asset, as);
    });
    $("style").each((_, el) => styles($(el).text(), url));
  }
  function styles(css, base) {
    // A browser takes one format per face, and only for text in its range.
    css = css.replace(/@font-face\s*{[^}]*}/gi, (face) => {
      const range = face.match(/unicode-range:([^;}]+)/i)?.[1];
      if (range !== undefined && !/u\+(0*\?\?|0+-|00[2-7])/i.test(range)) return "";
      const woff2 = face.match(/url\([^)]+\.woff2[^)]*\)/i)?.[0];
      return woff2 ?? face;
    });
    for (const [, path] of css.matchAll(/(?:url\(\s*|@import\s+)["']?([^"')\s]+)/gi)) {
      const url = new URL(path, base);
      if (font.test(url.pathname)) add(url, "font");
      if (/\.css$/i.test(url.pathname)) add(url, "style");
    }
  }
  add(new URL(page, root), "html");
  return bytes;
}

function report(page, bytes, limit, result) {
  console.log([page, bytes, limit, result].join(" | "));
  if (result !== "PASS") process.exitCode = 1;
}

console.log("Page | Gzip bytes | Budget bytes | Result");
try {
  const budgets = JSON.parse(readFileSync(budgetFile, "utf8"));
  const consoleBudget = resolve(import.meta.dirname, "../..", "console", "scripts/bundle-budgets.json");
  const { entry, routes } = JSON.parse(readFileSync(consoleBudget, "utf8"));
  const ceiling = entry.gzipBytes + Math.max(...Object.values(routes));
  const landings = new Set(["index.html"]);
  for (const dir of readdirSync(build, { withFileTypes: true })) {
    if (!dir.isDirectory()) continue;
    const file = `${dir.name}/index.html`;
    if (!existsSync(resolve(build, file))) continue;
    const $ = load(readFileSync(resolve(build, file), "utf8"));
    if ($("html").attr("lang") === dir.name || /^[a-z]{2}(-[\w-]+)?$/i.test(dir.name)) landings.add(file);
  }
  for (const page of landings) {
    if (!Object.hasOwn(budgets, page)) report(page, "-", "-", "MISSING: no budget");
  }
  for (const [page, limit] of Object.entries(budgets)) {
    try {
      const bytes = measure(page);
      if (!Number.isSafeInteger(limit) || limit <= 0) throw new Error("Invalid budget");
      report(page, bytes, limit, bytes > limit ? "OVER" : "PASS");
      // docs/PLAN/20 wants the landing page below the console. It is not yet,
      // so this says so on every run while the budget stops it growing.
      if (landings.has(page) && limit >= ceiling) console.log(`  target not met: console entry plus largest route is ${ceiling}`);
    } catch (error) {
      report(page, "-", limit, `MISSING / INVALID: ${error.message}`);
    }
  }
} catch (error) {
  report("Build / budgets", "-", "-", `MISSING / INVALID: ${error.message}`);
}
