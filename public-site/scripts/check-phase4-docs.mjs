#!/usr/bin/env node
/**
 * Keeps the Phase 4 documentation surface aligned with the P4-14 checklist.
 * Docusaurus catches broken links, but it does not catch a required guide
 * being removed from the sidebar or a planned feature losing its status label.
 */

import { readFileSync, existsSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const SITE = resolve(here, "..");
const sidebar = readFileSync(resolve(SITE, "sidebars.ts"), "utf8");

const required = [
  ["docs/concepts/delegation.md", "delegation"],
  ["docs/guides/create-project-grant.md", "create-project-grant"],
  ["docs/guides/assign-delegated-roles.md", "assign-delegated-roles"],
  ["docs/guides/setup-saml.md", "setup-saml"],
  ["docs/guides/enable-social-login.md", "enable-social-login"],
  ["docs/guides/consume-webhooks.md", "consume-webhooks"],
];

const problems = [];
const pages = new Map();

for (const [relative, id] of required) {
  const path = resolve(SITE, relative);
  if (!existsSync(path)) {
    problems.push(`${relative} is required by P4-14 but does not exist`);
    continue;
  }

  const source = readFileSync(path, "utf8");
  pages.set(id, source);
  if (!new RegExp(`^id:\\s*${id}\\s*$`, "m").test(source)) {
    problems.push(`${relative} is missing frontmatter id: ${id}`);
  }
  if (!/^title:\s*\S/m.test(source)) {
    problems.push(`${relative} is missing a frontmatter title`);
  }
  if (!new RegExp(`(?:concepts|guides)/${id}`).test(sidebar)) {
    problems.push(`${id} is not linked from public-site/sidebars.ts`);
  }
}

// These features are not accepted yet; keep their pages visibly gated.
if (pages.has("enable-social-login") && !/in development|not available/i.test(pages.get("enable-social-login"))) {
  problems.push("enable-social-login must remain marked as in development");
}
if (pages.has("consume-webhooks") && !/not available|planned/i.test(pages.get("consume-webhooks"))) {
  problems.push("consume-webhooks must remain marked as unavailable or planned");
}

// A live decision still has the documented cache-invalidation failure bound.
// Removing that qualification would promise stronger revocation than the service provides.
for (const id of ["delegation", "create-project-grant"]) {
  const source = pages.get(id) ?? "";
  if (!/cache[^.]*unreachable|invalidation[^.]*fail/i.test(source)
      || !/up to 30 seconds/i.test(source)) {
    problems.push(`${id} must explain the 30-second cache-invalidation failure bound`);
  }
  if (!/cross-organization\s+sign-in is not\s+available yet/i.test(source)) {
    problems.push(`${id} must retain the cross-organization sign-in availability limit`);
  }
}

const grantGuide = pages.get("create-project-grant") ?? "";
const samlGuide = pages.get("setup-saml") ?? "";
const delegation = pages.get("delegation") ?? "";
if (!/PROJECT_OWNER/.test(grantGuide) || !/role_keys/.test(grantGuide)
    || !/DELETE/.test(grantGuide) || !/type the receiving\s+organization's name/i.test(grantGuide)) {
  problems.push("create-project-grant must document grant authorization, role keys, revocation, and console confirmation");
}
if (!/ORG_ADMIN/.test(delegation) || !/PROJECT_GRANT_OWNER/.test(delegation)
    || !/cannot be passed on/i.test(delegation)) {
  problems.push("delegation must document both receiving-side roles and no onward delegation");
}
if (!/email.*username.*display_name.*role_keys/s.test(samlGuide)
    || !/saml\/init\?entity_id/i.test(samlGuide)
    || !/HTTP-Redirect are refused/i.test(samlGuide)
    || !/current and next signing certificates/i.test(samlGuide)
    || !/previous certificate is not published/i.test(samlGuide)) {
  problems.push("setup-saml must match supported attributes, IdP-initiation, signed-request binding, and key rotation behavior");
}

const assignments = pages.get("assign-delegated-roles") ?? "";
if (!/organization-wide discovery requires an `ORG_ADMIN`/i.test(assignments)
    || !/grant UUID from an organization administrator/i.test(assignments)) {
  problems.push("assign-delegated-roles must distinguish grant-owner assignment authority from administrator-only discovery");
}
if (!/--request PATCH/.test(assignments) || !/complete replacement/i.test(assignments)) {
  problems.push("assign-delegated-roles must document replacing the complete role set");
}
if (!/revoked[\s\S]*organization administrator/i.test(assignments)) {
  problems.push("assign-delegated-roles must identify who can clean up a revoked grant");
}

if (problems.length) {
  console.error("Phase 4 documentation audit failed:\n");
  for (const problem of problems) console.error(`  ${problem}`);
  process.exit(1);
}

console.log(`${required.length} Phase 4 documentation pages present, front-mattered, and linked.`);
