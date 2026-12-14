import { existsSync, readFileSync, readdirSync } from "node:fs";
import { load } from "cheerio";

const root = new URL(process.env.SITE_BASE_URL ?? "/", process.env.SITE_URL ?? "https://zedth.my.id");
const read = (file) => readFileSync(`build/${file}`, "utf8");
const robots = read("robots.txt");
const files = readdirSync("build", { recursive: true }).map(file => file.replaceAll("\\", "/"));
const failures = [];
let checked = 0;

for (const lang of ["en", "id"]) {
  const prefix = lang === "id" ? "id/" : "";
  const sitemap = `${prefix}sitemap.xml`;
  const xml = load(read(sitemap), { xmlMode: true });
  const urls = new Set(xml("url > loc").map((_, el) => xml(el).text()).get());
  if (!robots.split(/\r?\n/).includes(`Sitemap: ${new URL(sitemap, root)}`)) failures.push(`${sitemap}: robots`);
  for (const route of ["", "about/", "contact/", "changelog/", "docs/", "404.html"]) {
    const file = prefix + (route.endsWith("html") ? route : `${route}index.html`);
    if (!files.includes(file)) failures.push(`${file}: missing`);
  }

  for (const file of files.filter(f => f.endsWith(".html") && f.startsWith("id/") === (lang === "id"))) {
    checked++;
    const $ = load(read(file));
    const check = (ok, what) => { if (!ok) failures.push(`${file}: ${what}`); };
    const attr = (selector, key) => $(selector).length === 1 ? $(selector).attr(key)?.trim() : undefined;
    const meta = name => attr(`meta[property="og:${name}"]`, "content");
    check($("html").attr("lang") === lang, "language");
    check(attr("nav.navbar", "aria-label") && $("main").length === 1 && $("footer.footer").length === 1, "landmarks");
    check($("h1").length === 1 && $("h1").text().trim(), "heading");
    const skip = $("body a").first();
    const target = $("main").closest(".main-wrapper").attr("id");
    check(target && skip.text().trim() && skip.attr("href") === `#${target}`, "skip link");
    $("nav.navbar, footer.footer").find("a, button, input").each((_, el) => {
      check($(el).attr("aria-label")?.trim() || $(el).text().trim(), `unnamed ${el.name}`);
    });
    check(attr(".navbar__search-input", "aria-label") === (lang === "id" ? "Cari" : "Search"), "search label");
    check($("title").length === 1 && $("title").text().trim(), "title");
    check(attr('meta[name="description"]', "content"), "description");
    const canonical = attr('link[rel="canonical"]', "href");
    const route = file.slice(prefix.length).replace(/\/?index\.html$/, "");
    const expected = new URL(prefix + route, root).href;
    check(canonical === expected || canonical === `${expected}/`, "canonical");
    check(meta("url") === canonical && meta("title") && meta("description"), "Open Graph");
    const image = meta("image");
    check(image?.startsWith(root.href) && existsSync(`build/${image.slice(root.href.length)}`), "social image");
    const path = route && canonical?.endsWith("/") ? `${route}/` : route;
    const links = $("nav.navbar a, footer.footer a").map((_, el) => $(el).attr("href")).get();
    for (const destination of ["docs", "changelog", "about", "contact", "docs/self-hosting"]) {
      check(links.includes(root.pathname + prefix + destination), `navigation ${destination}`);
    }
    for (const locale of ["en", "id", "x-default"]) {
      const href = new URL((locale === "id" ? "id/" : "") + path, root).href;
      check(attr(`link[rel="alternate"][hreflang="${locale}"]`, "href") === href, `hreflang ${locale}`);
      if (locale !== "x-default" && route !== "404.html") {
        check($("nav.navbar .dropdown__menu a").toArray().some(el => $(el).attr("href") === new URL(href).pathname), `locale switch ${locale}`);
      }
    }
    if (route === "404.html") {
      check(!urls.has(canonical) && attr('meta[name="robots"]', "content")?.includes("noindex"), "404 indexing");
    } else check(urls.has(canonical), "sitemap");
  }
}
if (failures.length) {
  console.error(`${failures.length} layout failures`, failures.slice(0, 20));
  process.exitCode = 1;
} else console.log(`${checked} pages passed layout and metadata checks.`);
