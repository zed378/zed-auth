import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { AccountPage } from "./AccountPage";
import { AuthProvider } from "../lib/auth/AuthProvider";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { signIn } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: () => Promise.reject(new AuthError("login_required", null)) };
});

const me = {
  id: "admin-1", email: "private@example.test", display_name: "Private account",
  organization: { id: "org-1", name: "Private organization" },
  password_policy: { min_length: 14, require_uppercase: true, max_age_days: 90, breach_checked: true },
  password_changed_at: null,
};
const key = ["me", "org-1", "admin-1"];
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), {
  status, headers: { "Content-Type": "application/json" },
});
const unavailable = () => json({ error: { code: "SERVER_ERROR" } }, 500);
const denied = () => json({ error: { code: "unknown_gateway_code", message: "Private server detail" } }, 403);

function stubProfile(read: () => Response | Promise<Response>) {
  const requests: string[] = [];
  vi.stubGlobal("fetch", async (request: Request) => {
    const path = new URL(request.url).pathname;
    requests.push(path);
    if (path === "/v1/me") return read();
    if (path === "/v1/me/mfa") return json({ factors: [], recovery_codes_remaining: 0, mfa_required: false, available_types: ["totp"] });
    if (path === "/v1/me/sessions") return json({ sessions: [] });
    if (path === "/v1/me/identities") return json({ identities: [], available_providers: [], has_password: true });
    return json({ error: { code: "NOT_FOUND" } }, 404);
  });
  return requests;
}

function mount(cached = false) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  if (cached) client.setQueryData(key, me, { updatedAt: Date.now() - 60_000 });
  render(<QueryClientProvider client={client}><MemoryRouter initialEntries={["/account"]}>
    <AuthProvider><AccountPage /></AuthProvider>
  </MemoryRouter></QueryClientProvider>);
  return client;
}

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
});

describe("Account profile states", () => {
  it("announces loading without flashing empty profile fields or password-policy defaults", async () => {
    let finish!: (response: Response) => void;
    stubProfile(() => new Promise<Response>((resolve) => { finish = resolve; }));
    mount();
    const loading = await screen.findByText("Loading your profile");
    expect(loading.closest("[aria-busy]")).toHaveAttribute("aria-busy", "true");
    expect(screen.queryByText("Email")).not.toBeInTheDocument();
    expect(screen.queryByText("No profiles yet")).not.toBeInTheDocument();
    expect(screen.queryByLabelText("Current password")).not.toBeInTheDocument();
    await act(async () => { finish(json(me)); });
    expect(await screen.findByText(me.email)).toBeInTheDocument();
    expect(screen.getByText(me.organization.name)).toBeInTheDocument();
    expect(screen.getByText("At least 14 characters")).toBeInTheDocument();
    expect(screen.queryByText("Loading your profile")).not.toBeInTheDocument();
  });

  it.each(["server", "network"])("offers request-local retry after an initial %s failure", async (failure) => {
    let fail = true;
    const requests = stubProfile(() => {
      if (!fail) return json(me);
      if (failure === "network") throw new TypeError("offline");
      return unavailable();
    });
    mount();
    expect(await screen.findByRole("alert")).toHaveTextContent(failure === "network"
      ? "Could not reach the service" : "The request could not be completed");
    expect(screen.queryByText("Email")).not.toBeInTheDocument();
    expect(screen.queryByLabelText("Current password")).not.toBeInTheDocument();
    const count = requests.length;
    fail = false;
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByText(me.email)).toBeInTheDocument();
    expect(requests.slice(count)).toEqual(["/v1/me"]);
  });

  it("keeps stale details and the mounted password draft while retrying a failed profile refresh", async () => {
    let fail = true;
    const requests = stubProfile(() => fail ? unavailable() : json(me));
    mount(true);
    const current = screen.getByLabelText("Current password");
    await userEvent.type(current, "memory-only secret");
    expect(await screen.findByRole("alert")).toHaveTextContent("Showing last-known profile details");
    expect(screen.getByText(me.email)).toBeInTheDocument();
    expect(screen.getByText(me.display_name)).toBeInTheDocument();
    expect(screen.getByText(me.organization.name)).toBeInTheDocument();
    const details = screen.getByText("Email").closest("dl");
    const count = requests.length;
    fail = false;
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));
    await waitFor(() => expect(screen.queryByRole("alert")).not.toBeInTheDocument());
    expect(screen.getByText("Email").closest("dl")).toBe(details);
    expect(screen.getByLabelText("Current password")).toBe(current);
    expect(current).toHaveValue("memory-only secret");
    expect(requests.slice(count)).toEqual(["/v1/me"]);
  });

  it.each([false, true])("hides profile data and policy/password controls on HTTP 403 (cached: %s)", async (cached) => {
    stubProfile(denied);
    mount(cached);
    expect(await screen.findByRole("alert")).toHaveTextContent("You do not have access to this");
    expect(screen.queryByText(me.email)).not.toBeInTheDocument();
    expect(screen.queryByText(me.display_name)).not.toBeInTheDocument();
    expect(screen.queryByText(me.organization.name)).not.toBeInTheDocument();
    expect(screen.queryByText("At least 14 characters")).not.toBeInTheDocument();
    expect(screen.queryByLabelText("Current password")).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Change password" })).not.toBeInTheDocument();
    expect(screen.queryByText("Private server detail")).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Try again" })).not.toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Multi-factor authentication" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Where you are signed in" })).toBeInTheDocument();
  });

  it("clears the mounted password draft when profile access is denied during use", async () => {
    let deny = false;
    stubProfile(() => deny ? denied() : json(me));
    const client = mount();
    await userEvent.type(await screen.findByLabelText("Current password"), "discard this secret");
    deny = true;
    await act(async () => { await client.invalidateQueries({ queryKey: key, exact: true }); });
    expect(await screen.findByRole("alert")).toHaveTextContent(/review your access/i);
    expect(screen.queryByLabelText("Current password")).not.toBeInTheDocument();
    deny = false;
    await act(async () => { await client.invalidateQueries({ queryKey: key, exact: true }); });
    expect(await screen.findByLabelText("Current password")).toHaveValue("");
    expect(screen.getByText(me.email)).toBeInTheDocument();
  });
});
