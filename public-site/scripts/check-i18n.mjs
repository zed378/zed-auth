#!/usr/bin/env node
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { dirname, join, relative, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");

function files(directory) {
  if (!existsSync(directory)) return [];
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const path = join(directory, entry.name);
    return entry.isDirectory() ? files(path) : [path];
  });
}

// Keep raw fences, including info strings and whitespace, for exact comparison.
export function markdownParts(source) {
  const headings = [];
  const blocks = [];
  const lines = source.match(/[^\n]*\n|[^\n]+$/g) ?? [];
  let fence;
  let block = "";
  let frontmatter = false;
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i].replace(/\r?\n$/, "");
    if (i === 0 && line === "---") { frontmatter = true; continue; }
    if (frontmatter) { if (line === "---") frontmatter = false; continue; }
    if (fence) {
      block += lines[i];
      const closing = line.match(/^ {0,3}(`+|~+)\s*$/);
      if (closing && closing[1][0] === fence[0] && closing[1].length >= fence.length) {
        blocks.push(block);
        fence = undefined;
        block = "";
      }
      continue;
    }
    const opening = line.match(/^ {0,3}(`{3,}|~{3,})(.*)$/);
    if (opening) { fence = opening[1]; block = lines[i]; continue; }
    const atx = line.match(/^ {0,3}#{1,6}\s+(.+?)\s*#*\s*$/);
    const setext = i + 1 < lines.length && /^ {0,3}(?:=+|-+)\s*$/.test(lines[i + 1]);
    if (atx) headings.push(atx[1]);
    else if (line.trim() && setext) { headings.push(line.trim()); i++; }
  }
  if (fence) throw new Error("Unclosed fenced code block");
  return { headings, blocks };
}

function anchors(headings, requireExplicit) {
  const used = new Set();
  return headings.map((heading) => {
    const explicit = heading.match(/\s*\{#([^}]+)\}\s*$/)?.[1];
    if (explicit) {
      if (used.has(explicit)) throw new Error(`Duplicate heading anchor: ${explicit}`);
      used.add(explicit);
      return explicit;
    }
    if (requireExplicit) throw new Error(`Missing explicit English anchor: ${heading}`);
    // English fallback matches ordinary GitHub-style heading slugs. Authored
    // translations must keep explicit IDs, so translated prose never sets URLs.
    const slug = heading.toLowerCase().replace(/<[^>]*>/g, "")
      .replace(/[^\p{L}\p{M}\p{N}\s_-]/gu, "").replace(/ /g, "-");
    let unique = slug;
    for (let suffix = 1; used.has(unique); suffix++) unique = `${slug}-${suffix}`;
    used.add(unique);
    return unique;
  });
}

export function compareMarkdown(english, indonesian) {
  const source = markdownParts(english);
  const translated = markdownParts(indonesian);
  const expected = anchors(source.headings, false);
  const actual = anchors(translated.headings, true);
  const first = Array.from({ length: Math.max(expected.length, actual.length) }, (_, i) => i)
    .find((i) => expected[i] !== actual[i]);
  if (first !== undefined) {
    throw new Error(`Heading ${first + 1} "${source.headings[first] ?? "<missing>"}" differs: expected #${expected[first] ?? "<missing>"}, got #${actual[first] ?? "<missing>"} ("${translated.headings[first] ?? "<missing>"}")`);
  }
  if (JSON.stringify(source.blocks) !== JSON.stringify(translated.blocks)) {
    throw new Error("Fenced code blocks differ");
  }
}

export function checkSite(siteRoot = root) {
  const problems = [];
  let checked = 0;
  const mappings = [
    ["docs", "i18n/id/docusaurus-plugin-content-docs/current"],
    ["src/pages", "i18n/id/docusaurus-plugin-content-pages"],
    ["changelog", "i18n/id/docusaurus-plugin-content-blog"],
  ];
  for (const [sourceDir, targetDir] of mappings) {
    for (const file of files(join(siteRoot, sourceDir))) {
      const name = relative(join(siteRoot, sourceDir), file);
      if (sourceDir === "docs" && name.split(/[\\/]/)[0] === "api-reference") continue;
      if (!/\.(md|mdx|jsx?|tsx?)$/.test(name) || /(?:\.module\.|\.d\.ts$)/.test(name)) continue;
      // The landing TSX composes locale-aware components through useCopy.
      if (sourceDir === "src/pages" && name === "index.tsx") continue;
      const counterpart = join(siteRoot, targetDir, name);
      if (!existsSync(counterpart)) { problems.push(`${sourceDir}/${name}: missing Indonesian counterpart`); continue; }
      try {
        if (/\.mdx?$/.test(name)) compareMarkdown(readFileSync(file, "utf8"), readFileSync(counterpart, "utf8"));
        checked++;
      } catch (error) { problems.push(`${sourceDir}/${name}: ${error.message}`); }
    }
  }
  return { checked, problems };
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const { checked, problems } = checkSite();
  if (problems.length) {
    console.error(problems.join("\n"));
    process.exitCode = 1;
  } else console.log(`${checked} Indonesian counterparts match English anchors and code blocks.`);
}
