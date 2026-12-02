#!/usr/bin/env node

import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const site = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const source = readFileSync(resolve(site, "docs/console/index.md"), "utf8");
const problems = [];

for (const [pattern, message] of [
  [/Not there yet:\s*Granted Projects/i, "Granted Projects must not be listed as unavailable"],
  [/console does not yet provide[\s\S]{0,40}OIDC redirect-URI editor/i, "do not mark the available OIDC redirect editor as unavailable"],
]) {
  if (pattern.test(source)) problems.push(message);
}

for (const [pattern, message] of [
  [/\/docs\/guides\/assign-delegated-roles/, "link the available delegated-assignment workflow"],
  [/Rotate secret[\s\S]*24 hours/, "explain secret rotation's overlap window"],
  [/Delete project[\s\S]*applications and roles/i, "explain project deletion's resource blockers"],
  [/Edit redirect URIs[\s\S]*Post-logout redirect URIs[\s\S]*Save redirect URIs/, "explain how to edit both registered OIDC redirect lists"],
  [/Undo changes[\s\S]*restores both[\s\S]*lists/, "explain redirect draft recovery before saving"],
  [/cross-organization\s+sign-in is not\s+available yet/i, "retain the cross-organization sign-in limit"],
  [/delegated roles[\s\S]*issued access tokens/i, "retain the delegated-token limitation"],
  [/\/docs\/guides\/manage-users/, "link the available user-management workflow"],
]) {
  if (!pattern.test(source)) problems.push(message);
}

if (problems.length) {
  console.error("Console documentation audit failed:\n");
  for (const problem of problems) console.error(`  ${problem}`);
  process.exit(1);
}

console.log("Console documentation matches the available workflows and known limits.");
