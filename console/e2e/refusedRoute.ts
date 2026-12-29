import { expect, type Page, type Request } from "@playwright/test";

/** Observe browser reads only. Direct API assertions still exercise server enforcement. */
export async function expectRefusedRoute(page: Page, url: string) {
  const reads: string[] = [];
  function record(request: Request) {
    if (request.isNavigationRequest() && request.frame() === page.mainFrame()) reads.length = 0;
    const path = new URL(request.url()).pathname;
    if (request.method() === "GET" && /^\/v1\/organizations(?:\/|$)/.test(path)) reads.push(path);
  }
  page.on("request", record);
  try {
    await page.goto(url);
    await expect(page.getByRole("heading", { level: 1, name: "You do not have access to this" }))
      .toBeVisible({ timeout: 15_000 });
    expect(reads, `Screen reads on ${url}`).toEqual([]);
  } finally {
    page.off("request", record);
  }
}
