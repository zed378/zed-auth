#!/usr/bin/env node
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { parse, serialize } from "parse5";

const read = (path) => readFileSync(new URL(path, import.meta.url), "utf8");
const capabilities = [
  { names: ["OIDC single sign-on", "Single sign-on OIDC"], tasks: ["P1-06", "P1-07", "P1-12", "P1-18", "P1-19", "P1-26"], alias: /single sign-on|\bOIDC\b|\bSSO\b/i },
  { names: ["REST management API and RBAC", "REST management API dan RBAC"], tasks: ["P1-15", "P1-16", "P1-17", "P1-18", "P1-19", "P1-20"], alias: /REST|management API/i },
  { names: ["Project Grants", "Project Grants"], tasks: ["P4-01", "P4-02", "P4-03", "P4-04", "P4-05", "P4-06"], alias: /delegation|delegasi|Project Grants?/i },
  { names: ["SAML 2.0", "SAML 2.0"], tasks: ["P4-07", "P4-08", "P4-09"], alias: /SAML/i },
  { names: ["Social login", "Login sosial"], tasks: ["P4-10", "P4-11"], alias: /social (?:login|sign.in)|login sosial|sign.in sosial/i },
  { names: ["Account linking", "Penautan akun"], tasks: ["P4-11"], alias: /account linking|penautan akun/i },
  { names: ["Webhooks", "Webhook"], tasks: ["P4-12"], alias: /webhooks?/i },
  { names: ["Attribute-based policies", "Kebijakan berbasis atribut"], tasks: ["P4B-00", "P4B-01", "P4B-02", "P4B-03", "P4B-04", "P4B-05", "P4B-06", "P4B-07"], alias: /polic(?:y|ies)|ABAC|attribute.based|kebijakan|berbasis atribut/i, conditional: true },
];
const copy = {
  en: {
    labels: ["Shipped", "Not available yet", "Conditional"],
    status: "Status: Phases 1 to 3 are built and running.",
    hosting: "There is no hosted signup: run it yourself, from source.",
    limit: "Delegated partner users cannot sign in to your applications yet. Delegated roles are available through authorization checks, but do not appear in issued access tokens.",
    unavailable: "Social login, account linking and webhooks are not available yet.",
    pending: "In development; acceptance is pending.",
    projectLimit: "Social sign-in and webhooks remain in development; attribute-based policies are planned and conditional.",
    conditional: "Phase 4b is conditional on a concrete requirement that RBAC cannot express. Not available today.",
  },
  id: {
    labels: ["Sudah tersedia", "Belum tersedia", "Bersyarat"],
    status: "Status: Fase 1 hingga 3 sudah dibuat dan berjalan.",
    hosting: "Belum tersedia pendaftaran hosted. Anda dapat menjalankannya sendiri dari kode sumber.",
    limit: "Pengguna mitra dengan peran delegasi belum dapat login ke aplikasi Anda. Peran delegasi tersedia melalui pemeriksaan otorisasi, tetapi tidak tercantum dalam access token yang diterbitkan.",
    unavailable: "Login sosial, penautan akun, dan webhook belum tersedia.",
    pending: "Masih dikembangkan; belum lulus penerimaan.",
    projectLimit: "Social sign-in dan webhook masih dikembangkan; kebijakan berbasis atribut masih berupa rencana bersyarat.",
    conditional: "Fase 4b bergantung pada kebutuhan nyata yang tidak dapat dinyatakan dengan RBAC. Belum tersedia saat ini.",
  },
};
const children = (node) => node.childNodes ?? [];
function all(node) { return [node, ...children(node).flatMap(all)]; }
const attr = (node, name) => node.attrs?.find((a) => a.name === name)?.value;
const normalize = (value) => value.replace(/\s+/g, " ").trim();
function text(node) {
  if (["script", "style"].includes(node.tagName)) return "";
  return node.nodeName === "#text" ? node.value : children(node).map(text).join(" ");
}
const content = (node) => normalize(text(node));

function taskStatus(progress, task) {
  const rows = progress.split(/\r?\n/).filter((line) => line.startsWith(`| ${task} |`));
  if (rows.length !== 1) throw new Error(`${task}: expected exactly one PROGRESS row, found ${rows.length}`);
  const status = rows[0].split("|")[4]?.trim().replace(/\*\*/g, "");
  if (!/^(DONE|WIP|TODO|BLOCKED|DROPPED)\b/.test(status ?? "")) throw new Error(`${task}: unrecognized status ${status}`);
  return /^DONE\b/.test(status);
}

export function audit(html, locale, progress) {
  const c = copy[locale];
  const nodes = all(parse(html));
  const problems = [];
  const check = (ok, message) => { if (!ok) problems.push(message); };
  const pageText = content(nodes[0]);
  const sections = nodes.filter((n) => n.tagName === "section" && attr(n, "id") === "status-roadmap");
  check(sections.length === 1, "status: expected exactly one #status-roadmap section");
  const tables = sections.flatMap(all).filter((n) => n.tagName === "table");
  check(tables.length === 1, "status: expected exactly one capability table");
  const rows = tables.flatMap(all).filter((n) => n.tagName === "tr" && children(n).some((n) => n.tagName === "td"));
  check(rows.length === capabilities.length, `status: expected eight capability rows, found ${rows.length}`);
  const ignored = new Set();
  capabilities.forEach((cap, i) => {
    const matches = rows.filter((row) => all(row).some((n) => n.tagName === "span" && content(n) === cap.names[locale === "id" ? 1 : 0]));
    check(matches.length === 1, `status: ${cap.names[0]} must have exactly one row`);
    let shipped;
    try { shipped = cap.tasks.map((task) => taskStatus(progress, task)).every(Boolean); }
    catch (error) { problems.push(`board: ${error.message}`); return; }
    const expected = c.labels[shipped ? 0 : cap.conditional ? 2 : 1];
    for (const row of matches) {
      const cells = children(row).filter((n) => n.tagName === "td");
      check(cells.length === 1 && content(cells[0]) === expected, `status: ${cap.names[0]} must be "${expected}" (${cap.tasks.join(", ")})`);
      if (!shipped) {
        const detail = all(row).filter((n) => n.tagName === "p");
        check(detail.length === 1 && content(detail[0]) === (cap.conditional ? c.conditional : c.pending), `prose: ${cap.names[0]} must retain its reviewed unavailability detail`);
        // Remove only the exact reviewed row; extra text must still be audited.
        const expectedText = `${cap.names[locale === "id" ? 1 : 0]} ${cap.conditional ? c.conditional : c.pending} ${expected}`;
        if (content(row) === expectedText) ignored.add(row);
      }
    }
    if (!shipped) {
      // A closed vocabulary of reviewed limitations is safer than trying to
      // infer whether arbitrary English/Indonesian prose promises availability.
      let remaining = pageText;
      for (const row of ignored) remaining = remaining.replace(content(row), "");
      remaining = remaining.replace(c.unavailable, "");
      remaining = remaining.replace(c.projectLimit, "");
      const mention = remaining.match(cap.alias);
      check(!mention, `prose: unreviewed mention of unfinished ${cap.names[0]}: ${mention ? remaining.slice(Math.max(0, mention.index - 50), mention.index + 160) : ""}`);
      const attributes = nodes.flatMap((n) => n.attrs ?? []).map((a) => a.value).join(" ");
      check(!cap.alias.test(attributes), `prose: unfinished ${cap.names[0]} in an attribute or URL`);
    }
  });
  check(pageText.includes(c.status), "honesty: missing honest phase status line");
  check(pageText.includes(c.hosting), "hosting: missing no-hosted-signup limitation");
  check(pageText.includes(c.limit), "delegation: missing delegated-sign-in and token limitation");
  check(pageText.includes(c.unavailable), "prose: missing explicit unfinished-feature limitation");
  const proof = /trusted by|dipercaya oleh|testimonials?|testimoni|pelanggan kami|our customers|customer logos?|logo pelanggan|\b\d[\d,.]*[kKmM+]*\s*(?:customers?|users?|teams?|companies|pengguna|pelanggan|perusahaan|tim)\b|\b(?:thousands|millions|ribuan|jutaan)\b|\b(?:rated|rating|stars|bintang)\b/i;
  check(!proof.test(pageText), `social-proof: unsupported endorsement or metric: ${pageText.match(proof)?.[0] ?? ""}`);
  check(!nodes.some((n) => n.tagName === "blockquote" || n.attrs?.some((a) => proof.test(a.value))), "social-proof: unsupported quote, logo, or testimonial markup");
  return problems;
}

function selfTest(pages, progress) {
  let rejected = 0;
  for (const [locale, html] of pages) {
    const c = copy[locale];
    assert.deepEqual(audit(html, locale, progress), [], `${locale}: baseline must pass before mutation`);
    const reject = (name, changed, prefix, board = progress) => {
      assert.notEqual(changed, html, `${locale}/${name}: mutation did not land`);
      const errors = audit(changed, locale, board);
      assert(errors.some((e) => e.startsWith(prefix)), `${locale}/${name}: expected ${prefix}, got ${errors.join("; ")}`);
      console.log(`  ${locale}: rejected ${name}`);
      rejected++;
    };
    const append = (value) => html.replace("</main>", `<p>${value}</p></main>`);
    reject("missing table", html.replace(/<table\b[\s\S]*?<\/table>/, ""), "status:");
    reject("missing section", html.replace('id="status-roadmap"', 'id="removed"'), "status:");
    for (const cap of capabilities) {
      const name = cap.names[locale === "id" ? 1 : 0];
      const tree = parse(html);
      const row = all(tree).find((n) => n.tagName === "tr" && all(n).some((n) => n.tagName === "span" && content(n) === name));
      const td = children(row).find((n) => n.tagName === "td");
      td.childNodes = [{nodeName: "#text", value: content(td) === c.labels[0] ? c.labels[1] : c.labels[0]}];
      reject(`false status: ${name}`, serialize(tree), "status:");
      row.parentNode.childNodes = children(row.parentNode).filter((n) => n !== row);
      reject(`missing row: ${name}`, serialize(tree), "status:");
      if (!cap.tasks.every((task) => taskStatus(progress, task))) {
        reject(`available prose: ${name}`, append(`${name} ${locale === "en" ? "is available now." : "sudah tersedia sekarang."}`), "prose:");
        reject(`available attribute: ${name}`, append(`<img alt="${name} available">`), "prose:");
      }
    }
    for (const [name, phrase, prefix] of [["honest status", c.status, "honesty:"], ["hosted signup limit", c.hosting, "hosting:"], ["delegated sign-in limit", c.limit, "delegation:"], ["unfinished feature limit", c.unavailable, "prose:"]]) {
      reject(`missing ${name}`, html.replace(phrase, "Removed."), prefix);
    }
    for (const value of locale === "en" ? ["Trusted by Acme", "10,000 customers", "<blockquote>Amazing product — CEO</blockquote>", '<img alt="Customer logos">'] : ["Dipercaya oleh Acme", "10.000 pelanggan", "<blockquote>Produk hebat — CEO</blockquote>", '<img alt="Logo pelanggan">']) {
      reject(`invented social proof: ${value}`, append(value), "social-proof:");
    }
    // Regressions in the authority itself cannot silently pass either.
    const task = capabilities[0].tasks[0];
    const changedBoard = progress.split("\n").map((line) => line.startsWith(`| ${task} |`) ? line.replace(/DONE/, "WIP") : line).join("\n");
    assert(audit(html, locale, changedBoard).some((e) => e.startsWith("status:")), "board downgrade must invalidate shipped status");
  }
  console.log(`Claims self-test: ${rejected} false pages rejected across both locales; board downgrades rejected.`);
}

try {
  const progress = read("../../TASKS/PROGRESS.md");
  const pages = [["en", read("../build/index.html")], ["id", read("../build/id/index.html")]];
  const problems = pages.flatMap(([locale, html]) => audit(html, locale, progress).map((p) => `${locale}: ${p}`));
  if (problems.length) throw new Error(problems.join("\n"));
  // Always exercise the negative cases in npm run check:claims; --self-test
  // explicitly requests the same proof without needing a package.json edit.
  selfTest(pages, progress);
  console.log("16 capability statuses audited across build/index.html and build/id/index.html; all match TASKS/PROGRESS.md.");
} catch (error) {
  console.error(`Capability audit failed:\n${error.stack ?? error.message}`);
  process.exitCode = 1;
}
