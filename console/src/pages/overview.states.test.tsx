import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, useLocation } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { OverviewPage } from "./OverviewPage";
import { AuthProvider } from "../lib/auth/AuthProvider";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { signIn } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: () => Promise.reject(new AuthError("login_required", null)) };
});

const organization = { id: "org-1", name: "Private workspace", settings: { mfa_required: true } };
const today = new Date().toISOString().slice(0, 10);
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), {
  status, headers: { "Content-Type": "application/json" },
});
const success = (path: string) => path.endsWith("/users")
  ? { users: [{ id: "u1", status: "active" }, { id: "u2", status: "invited" }] }
  : path.endsWith("/projects") ? { projects: [{ id: "p1", name: "Inventory" }] }
  : path.endsWith("/events") ? { events: [{ occurred_at: `${today}T00:00:00Z` }] }
  : organization;

function mount() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={client}><MemoryRouter>
    <AuthProvider><OverviewPage /><Location /></AuthProvider>
  </MemoryRouter></QueryClientProvider>);
  return client;
}

function Location() {
  return <output aria-label="Current location">{useLocation().pathname}</output>;
}

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
});

describe("Overview shared state adoption", () => {
  it.each([
    ["organization settings", "/v1/organizations/org-1", "Organization settings"],
    ["projects", "/v1/organizations/org-1/projects", "Key figures"],
    ["users", "/v1/organizations/org-1/users", "Key figures"],
    ["recent activity", "/v1/organizations/org-1/events", "Recent activity"],
  ])("offers connection guidance and request-local recovery for offline %s", async (_label, failedPath, region) => {
    let offline = true;
    const requests: string[] = [];
    vi.stubGlobal("fetch", async (request: Request) => {
      const path = new URL(request.url).pathname;
      requests.push(path);
      if (offline && path === failedPath) throw new TypeError("Failed to fetch");
      return json(success(path));
    });
    mount();
    const section = screen.getByRole("region", { name: region });
    const alerts = await within(section).findAllByRole("alert");
    for (const alert of alerts) {
      expect(alert).toHaveTextContent("Could not reach the service");
      expect(alert).toHaveTextContent("Check your connection and try again.");
      expect(alert).not.toHaveTextContent("Failed to fetch");
    }
    const before = requests.length;
    offline = false;
    await userEvent.click(within(alerts[0]!).getByRole("button", { name: "Try again" }));
    await waitFor(() => expect(within(section).queryByRole("alert")).not.toBeInTheDocument());
    expect(requests.slice(before)).toEqual([failedPath]);
    expect(screen.getByLabelText("Current location")).toHaveTextContent(/^\/$/);
    expect(screen.getByText("Required")).toBeInTheDocument();
  });

  it("retries a failed KPI without navigating to its drill-down destination", async () => {
    let fail = true;
    const requests: string[] = [];
    vi.stubGlobal("fetch", async (request: Request) => {
      const path = new URL(request.url).pathname;
      requests.push(path);
      return fail && path.endsWith("/projects") ? json({ error: { code: "internal_error" } }, 500) : json(success(path));
    });
    mount();
    const alert = await screen.findByRole("alert");
    const retry = within(alert).getByRole("button", { name: "Try again" });
    expect(retry.closest("a")).toBeNull();
    const before = requests.length;
    fail = false;
    await userEvent.click(retry);
    await waitFor(() => expect(screen.queryByRole("alert")).not.toBeInTheDocument());
    expect(requests.slice(before)).toEqual(["/v1/organizations/org-1/projects"]);
    expect(screen.getByLabelText("Current location")).toHaveTextContent(/^\/$/);
  });

  it("announces pending sections without showing an empty activity message or fabricated settings", async () => {
    const pending: (() => void)[] = [];
    vi.stubGlobal("fetch", (request: Request) => new Promise<Response>((resolve) => {
      pending.push(() => resolve(json(success(new URL(request.url).pathname))));
    }));
    mount();
    expect(await screen.findByText("Loading recent activity")).toBeInTheDocument();
    expect(screen.getByText("Loading organization settings")).toBeInTheDocument();
    expect(screen.queryByText(/Nothing has happened/)).not.toBeInTheDocument();
    expect(screen.queryByText("Not required")).not.toBeInTheDocument();
    await act(async () => pending.forEach((finish) => finish()));
    expect(await screen.findByRole("heading", { name: organization.name })).toBeInTheDocument();
  });

  it("retries only failed activity while keeping the other dashboard sections usable", async () => {
    let fail = true;
    const requests: string[] = [];
    vi.stubGlobal("fetch", async (request: Request) => {
      const path = new URL(request.url).pathname;
      requests.push(path);
      return fail && path.endsWith("/events") ? json({ error: { code: "internal_error" } }, 500) : json(success(path));
    });
    mount();
    const activity = screen.getByRole("region", { name: "Recent activity" });
    expect(await within(activity).findByRole("alert")).toBeInTheDocument();
    expect(screen.getByText("Required")).toBeInTheDocument();
    expect(screen.queryByText(/Nothing has happened/)).not.toBeInTheDocument();
    const before = requests.length;
    fail = false;
    await userEvent.click(within(activity).getByRole("button", { name: "Try again" }));
    expect(await screen.findByRole("table")).toBeInTheDocument();
    expect(requests.slice(before)).toEqual(["/v1/organizations/org-1/events"]);
  });

  it("retains last-known activity and settings after refresh failure and recovers locally", async () => {
    let fail = false;
    vi.stubGlobal("fetch", async (request: Request) => fail
      ? json({ error: { code: "internal_error" } }, 500)
      : json(success(new URL(request.url).pathname)));
    const client = mount();
    const table = await screen.findByRole("table");
    fail = true;
    await act(async () => { await client.invalidateQueries(); });
    const activity = screen.getByRole("region", { name: "Recent activity" });
    expect(await within(activity).findByRole("alert")).toHaveTextContent(/last-known data/i);
    expect(screen.getByRole("table")).toBe(table);
    expect(screen.getByText("Required")).toBeInTheDocument();
    await waitFor(() => expect(screen.getAllByText(/Showing last-known data/)).toHaveLength(5));
    fail = false;
    await userEvent.click(within(activity).getByRole("button", { name: "Try again" }));
    await waitFor(() => expect(within(activity).queryByRole("alert")).not.toBeInTheDocument());
    expect(screen.getByRole("table")).toBe(table);
  });

  it("hides cached user counts and invitation details when only users access is refused", async () => {
    let deny = false;
    vi.stubGlobal("fetch", async (request: Request) => {
      const path = new URL(request.url).pathname;
      return deny && path.endsWith("/users")
        ? json({ error: { code: "UNKNOWN_DENIAL", message: "Secret user data" } }, 403) : json(success(path));
    });
    const client = mount();
    expect(await screen.findByRole("link", { name: "Review them" })).toBeInTheDocument();
    deny = true;
    await act(async () => { await client.invalidateQueries({ queryKey: ["users"] }); });
    await waitFor(() => expect(screen.getAllByText("You do not have access to this")).toHaveLength(2));
    expect(screen.queryByRole("link", { name: "Review them" })).not.toBeInTheDocument();
    expect(screen.queryByText(/Secret user data/)).not.toBeInTheDocument();
    expect(screen.queryByRole("link", { name: /Active users|Pending invites/ })).not.toBeInTheDocument();
    expect(screen.getByRole("table")).toBeInTheDocument();
    expect(screen.getByText("Required")).toBeInTheDocument();
  });

  it("suppresses the cached dashboard and all resource links after organization access is refused", async () => {
    let deny = false;
    vi.stubGlobal("fetch", async (request: Request) => deny
      ? json({ error: { code: "PERMISSION_DENIED", message: organization.name } }, 403)
      : json(success(new URL(request.url).pathname)));
    const client = mount();
    await screen.findByRole("heading", { name: organization.name });
    deny = true;
    await act(async () => { await client.invalidateQueries({ queryKey: ["organizations"] }); });
    expect(await screen.findByRole("alert")).toHaveTextContent(/review your access/i);
    expect(screen.queryByText(organization.name)).not.toBeInTheDocument();
    expect(screen.queryByRole("table")).not.toBeInTheDocument();
    expect(screen.queryByText("Required")).not.toBeInTheDocument();
    expect(screen.queryByRole("link")).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Try again" })).not.toBeInTheDocument();
  });
});
