import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Link, MemoryRouter, Route, Routes } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { AppRoutes } from "./routes";
import { RequireAuth } from "./RequireAuth";
import { AppShell } from "./shell/AppShell";
import { queryKeys } from "../lib/api/client";
import { OrgProvider } from "../lib/org/OrgProvider";
import { AuthProvider } from "../lib/auth/AuthProvider";
import { AuthError } from "../lib/auth/oidc";
import { clearToken, storeToken } from "../lib/auth/tokens";

/**
 * Silent renewal is stubbed at the OIDC boundary.
 *
 * It opens a hidden iframe against a real issuer and waits ten seconds for a
 * postMessage that jsdom will never deliver. Leaving it real would make every
 * test here a ten-second wait ending in the same answer — and would test the
 * iframe rather than the guard, which is what these tests are about.
 *
 * `renewalOutcome` lets one test assert the thing that matters about renewal
 * at this layer: that a failure degrades to a sign-in prompt rather than to a
 * blank screen (P1-21 DoD item 4).
 */
let renewalOutcome: () => Promise<void> = () =>
  Promise.reject(new AuthError("login_required", null));

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return {
    ...actual,
    renewSilently: () => renewalOutcome(),
  };
});

/**
 * The route guard (P1-21 DoD item 5).
 *
 * The claim is that a route the user's roles do not permit is **genuinely
 * unreachable by typing its URL**, not merely missing from the navigation. So
 * these tests navigate directly to the URL — hiding a nav item would pass a
 * test that clicked the nav item and prove nothing.
 *
 * None of this is a security control, and the tests say so where it matters:
 * the API enforces every permission independently (docs/PLAN/08). What this
 * prevents is a console that renders half a screen and then fails.
 */

const encode = (payload: Record<string, unknown>) =>
  `header.${btoa(JSON.stringify(payload)).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "")}.signature`;

function signIn(roles: string[] = [], sub = "user-1") {
  storeToken(encode({ sub, org_id: "org-1", exp: 2_000_000_000,
    ...(roles.length > 0 && { "urn:authservice:manager_roles": roles }),
  }), 3600);
}

const admin = { id: "org-1", name: "Acme", roles: ["ORG_ADMIN"] };
const owner = { ...admin, roles: ["ORG_OWNER"] };
const directory = (organizations: typeof admin[]) => Response.json({ organizations });

function mockReads(lookup: () => Response | Promise<Response>) {
  const reads: string[] = [];
  vi.stubGlobal("fetch", async (request: Request) => {
    const path = new URL(request.url).pathname;
    reads.push(path);
    if (path === "/v1/me/organizations") return lookup();
    if (path.endsWith("/events")) return Response.json({ events: [] });
    if (path.endsWith("/projects")) return Response.json({ projects: [
      { id: "p1", name: path.includes("/org-1/") ? "Inventory" : "Billing", created_at: "2026-01-01" },
    ] });
    if (path.endsWith("/project-grants")) return Response.json({ grants: [] });
    if (path === "/v1/organizations/org-1") return Response.json({ id: "org-1", name: "Acme" });
    return Response.json({ error: { code: "PERMISSION_DENIED" } }, { status: 403 });
  });
  return reads;
}

/**
 * A fresh client per render, with retries off.
 *
 * Retries would make a failing query take three attempts before the component
 * settles, so a test asserting an error state would wait for a timeout rather
 * than an assertion — and a shared client would leak one test's cache into the
 * next, which is how a guard test starts passing because of what ran before it.
 */
function renderAt(path: string, ui = <AppRoutes />, queryClient = new QueryClient({
  defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
})) {
  const view = render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <AuthProvider>
          <OrgProvider>{ui}</OrgProvider>
        </AuthProvider>
      </MemoryRouter>
    </QueryClientProvider>,
  );
  return { ...view, queryClient };
}

afterEach(() => vi.unstubAllGlobals());

beforeEach(() => {
  clearToken();
  sessionStorage.clear();

  // The console refuses to start without knowing which application it is, and
  // that refusal is deliberate (a console that cannot name itself cannot log
  // in). Supplying it here so these tests exercise the guard rather than the
  // configuration check, which has its own test below.
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");

  // No session, unless a test says otherwise.
  renewalOutcome = () => Promise.reject(new AuthError("login_required", null));
});

describe("a route that needs a role", () => {
  it("is unreachable by typing its URL without that role", async () => {
    signIn(["PROJECT_OWNER"]);
    const reads = mockReads(() => directory([]));

    renderAt("/audit-log");

    expect(await screen.findByText(/do not have access/i)).toBeInTheDocument();
    expect(reads).toEqual(["/v1/me/organizations"]);
    // And the screen itself is not rendered behind the message.
    expect(screen.queryByText(/Audit Log/i)).not.toBeInTheDocument();
  });

  it("renders for a caller who has it", async () => {
    signIn();
    const reads = mockReads(() => directory([admin]));

    renderAt("/audit-log");

    expect(await screen.findByText(/Audit Log/i)).toBeInTheDocument();
    await waitFor(() => expect(reads).toContain("/v1/organizations/org-1/events"));
  });

  it("accepts any one of the roles a route lists", async () => {
    signIn();
    mockReads(() => directory([{ ...admin, id: "elsewhere", roles: ["INSTANCE_OWNER"] }]));

    renderAt("/policies");

    expect(await screen.findByRole("heading", { name: "Access policies" })).toBeInTheDocument();
  });

  it("blocks /settings for roles without organization-owner access", async () => {
    signIn(["ORG_OWNER"]);
    const reads = mockReads(() => directory([admin]));

    renderAt("/settings");

    expect(await screen.findByText(/do not have access/i)).toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: /Organization settings/i })).not.toBeInTheDocument();
    expect(reads).toEqual(["/v1/me/organizations"]);
  });

  it.each(["/users", "/settings", "/policies"])("hides gated navigation and sends no screen reads for %s with no roles", async (path) => {
    signIn();
    const reads = mockReads(() => directory([]));
    renderAt(path, <AppShell><AppRoutes /></AppShell>);
    await screen.findByRole("heading", { name: /do not have access/i });
    expect(reads).toEqual(["/v1/me/organizations"]);
    expect(screen.getByRole("link", { name: "Overview" })).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: /Users|Projects|Settings|Policies|Audit Log|Organizations/ })).toBeNull();
    expect(screen.queryByRole("button", { name: "Search" })).toBeNull();
  });

  it("allows owner settings only in the owned organization after switching", async () => {
    signIn(["ORG_OWNER"]);
    const reads = mockReads(() => directory([owner, { ...admin, id: "org-2" }]));
    renderAt("/settings", <>
      <Link to="/settings?org=org-2">Admin only</Link>
      <Link to="/users?org=org-3">Unlisted</Link>
      <AppRoutes />
    </>);
    await screen.findByLabelText("Organization name");
    await userEvent.click(screen.getByText("Admin only"));
    await screen.findByRole("heading", { name: /do not have access/i });
    await userEvent.click(screen.getByText("Unlisted"));
    expect(screen.getByRole("heading", { name: /do not have access/i })).toBeInTheDocument();
    expect(reads).toEqual(["/v1/me/organizations", "/v1/organizations/org-1"]);
  });

  it("updates navigation and project actions when switching from owner to admin", async () => {
    signIn(["ORG_OWNER"]);
    mockReads(() => directory([owner, { ...admin, id: "org-2", name: "Beta" }]));
    renderAt("/projects", <AppShell><AppRoutes /></AppShell>);
    await screen.findByLabelText("Actions for Inventory", { selector: "summary" });
    expect(screen.getByRole("link", { name: "Settings" })).toBeVisible();
    await userEvent.click(screen.getByRole("button", { name: "Organization Acme" }));
    await userEvent.click(screen.getByRole("button", { name: /Beta/ }));
    await screen.findByRole("link", { name: "Billing" });
    expect(screen.getByRole("button", { name: "New project" })).toBeVisible();
    expect(screen.queryByLabelText("Actions for Billing", { selector: "summary" })).toBeNull();
    expect(screen.queryByText("Delete project")).toBeNull();
    expect(screen.queryByRole("link", { name: "Settings" })).toBeNull();
    expect(screen.getByRole("button", { name: "Search" })).toBeVisible();
  });

  it("waits for permissions without mounting the page or flashing a refusal", async () => {
    signIn();
    let finish!: (response: Response) => void;
    const reads = mockReads(() => new Promise<Response>((resolve) => { finish = resolve; }));
    renderAt("/audit-log");
    await screen.findByText("Checking your permissions.");
    expect(screen.queryByText(/do not have access|Audit log/i)).toBeNull();
    expect(reads).toEqual(["/v1/me/organizations"]);
    finish(directory([admin]));
    await screen.findByText(/Audit log/i);
  });

  it("retries a failed lookup and keeps the mounted page on a failed refetch", async () => {
    signIn();
    let fail = true;
    const reads = mockReads(() => fail ? Response.json({}, { status: 500 }) : directory([admin]));
    const { queryClient } = renderAt("/audit-log");
    await screen.findByRole("alert");
    expect(screen.queryByText(/do not have access|Audit log/i)).toBeNull();
    expect(reads).toEqual(["/v1/me/organizations"]);
    fail = false;
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));
    const heading = await screen.findByText(/Audit log/i);
    fail = true;
    await act(async () => { await queryClient.refetchQueries({ queryKey: queryKeys.administered }); });
    expect(reads.filter(path => path === "/v1/me/organizations")).toHaveLength(3);
    expect(screen.getByText(/Audit log/i)).toBe(heading);
  });

  it("does not read settings from the header when the role lookup fails", async () => {
    signIn();
    const reads = mockReads(() => Response.json({}, { status: 500 }));
    renderAt("/settings", <AppShell><AppRoutes /></AppShell>);
    await screen.findByText("We couldn't check your permissions.");
    expect(reads).toEqual(["/v1/me/organizations"]);
  });

  it("does not reuse another subject's cached roles", async () => {
    signIn();
    mockReads(() => directory([admin]));
    const first = renderAt("/audit-log");
    await screen.findByText(/Audit log/i);
    first.unmount();
    signIn([], "user-2");
    const reads = mockReads(() => directory([]));
    renderAt("/users", <AppRoutes />, first.queryClient);
    await screen.findByRole("heading", { name: /do not have access/i });
    expect(reads).toEqual(["/v1/me/organizations"]);
  });
});

describe("a route that needs only a session", () => {
  it("offers sign-in to an anonymous visitor rather than a blank screen", async () => {
    renderAt("/settings");

    expect(await screen.findByRole("heading", { name: /sign in/i })).toBeInTheDocument();
  });

  it("shows no password field, because the console has no credential form", async () => {
    renderAt("/settings");

    await screen.findByRole("heading", { name: /sign in/i });
    // docs/PLAN/02 § Constraints: the console logs in through the same hosted
    // page as every other client. A field here would be the backdoor that
    // constraint forbids.
    expect(document.querySelector('input[type="password"]')).toBeNull();
  });
});

describe("the two /auth routes", () => {
  it("are outside the guard, or establishing a session would be a redirect loop", async () => {
    // No token at all. The callback must still render — it is how a token is
    // obtained in the first place.
    renderAt("/auth/callback?error=access_denied&state=x");

    expect(await screen.findByText(/did not complete/i)).toBeInTheDocument();
  });
});

describe("a guard with no roles named", () => {
  it("passes any signed-in caller through", async () => {
    signIn([]);
    const reads = mockReads(() => directory([]));

    render(
      <MemoryRouter initialEntries={["/anything"]}>
        <AuthProvider>
          <Routes>
            <Route
              path="/anything"
              element={
                <RequireAuth>
                  <p>the protected content</p>
                </RequireAuth>
              }
            />
          </Routes>
        </AuthProvider>
      </MemoryRouter>,
    );

    expect(await screen.findByText("the protected content")).toBeInTheDocument();
    expect(reads).toEqual([]);
  });
});

describe("an unconfigured console", () => {
  it("says so rather than looping through a login it cannot start", async () => {
    vi.stubEnv("VITE_AUTH_CLIENT_ID", "");

    renderAt("/settings");

    expect(await screen.findByText(/Sign-in is unavailable/i)).toBeInTheDocument();
    expect(await screen.findByText("not_configured")).toBeInTheDocument();
  });
});

describe("a silent renewal that fails", () => {
  it("degrades to a sign-in prompt rather than a blank screen", async () => {
    renewalOutcome = () => Promise.reject(new AuthError("login_required", null));

    renderAt("/settings");

    expect(await screen.findByRole("heading", { name: /sign in/i })).toBeInTheDocument();
  });

  it("says something is wrong when the failure is not just a missing session", async () => {
    // A network failure, a misconfigured issuer, a broken token endpoint.
    // Telling the user to sign in again would send them round a loop that
    // cannot succeed.
    renewalOutcome = () => Promise.reject(new AuthError("renewal_failed", "the network is down"));

    renderAt("/settings");

    expect(await screen.findByText(/Sign-in is unavailable/i)).toBeInTheDocument();
  });
});
