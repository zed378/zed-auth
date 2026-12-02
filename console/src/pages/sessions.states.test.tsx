import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { SessionsTab } from "./SessionsTab";
import { queryKeys } from "../lib/api/client";
import { AuthProvider } from "../lib/auth/AuthProvider";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { signIn } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: () => Promise.reject(new AuthError("login_required", null)) };
});

const current = {
  id: "current", device: { browser: "Chrome", os: "Windows" }, current: true,
  location: "Jakarta, ID", auth_methods: ["pwd"], created_at: "2026-11-27T01:00:00Z",
  last_active_at: "2026-11-27T02:00:00Z", expires_at: "2026-11-28T01:00:00Z",
};
const other = { ...current, id: "other", device: { browser: "Safari", os: "iOS" }, current: false };
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), {
  status, headers: { "Content-Type": "application/json" },
});

function mount(cached = false) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  if (cached) client.setQueryData([...queryKeys.sessions, "org-1", "me"], [current, other], { updatedAt: 1 });
  return render(<QueryClientProvider client={client}><MemoryRouter><AuthProvider>
    <SessionsTab orgId="org-1" userId="admin-1" />
  </AuthProvider></MemoryRouter></QueryClientProvider>);
}

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
});

describe("session request feedback", () => {
  it.each([false, true])("identifies a network failure and retries only the session read (cached=%s)", async (cached) => {
    const requests: string[] = [];
    let offline = true;
    vi.stubGlobal("fetch", async (request: Request) => {
      requests.push(request.url);
      if (offline) throw new TypeError("Failed to fetch");
      return json({ sessions: [current, other] });
    });
    mount(cached);
    const table = cached ? screen.getByRole("table") : null;
    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("Could not reach the service");
    expect(alert).toHaveTextContent("Check your connection and try again.");
    if (cached) {
      expect(alert).toHaveTextContent("Showing last-known data");
      expect(screen.getByText("Safari on iOS")).toBeInTheDocument();
    }
    offline = false;
    const before = requests.length;
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));
    await waitFor(() => expect(screen.queryByRole("alert")).not.toBeInTheDocument());
    expect(await screen.findByText("Safari on iOS")).toBeInTheDocument();
    expect(requests).toHaveLength(before + 1);
    expect(requests.every((url) => url.includes("/v1/me/sessions"))).toBe(true);
    if (cached) expect(screen.getByRole("table")).toBe(table);
  });

  it("announces a failed revoke-all as an error and replaces it after a successful retry", async () => {
    let posts = 0;
    vi.stubGlobal("fetch", async (request: Request) => {
      if (request.method === "POST") {
        posts++;
        return posts === 1
          ? json({ error: { code: "INTERNAL", message: "The service could not finish signing out sessions." } }, 500)
          : json({ revoked: 1 });
      }
      return json({ sessions: [current, other] });
    });
    mount();
    const action = await screen.findByRole("button", { name: "Revoke all other sessions" });
    await userEvent.click(action);
    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("The service could not finish signing out sessions.");
    expect(alert).toHaveTextContent("Try revoking the other sessions again.");
    expect(screen.getByText("Safari on iOS")).toBeInTheDocument();
    await userEvent.click(action);
    expect(await screen.findByRole("status")).toHaveTextContent("1 other session was signed out.");
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    expect(posts).toBe(2);
  });

  it("explains why revoke-all is unavailable when only the current session remains", async () => {
    vi.stubGlobal("fetch", async () => json({ sessions: [current] }));
    mount();
    const action = await screen.findByRole("button", { name: "Revoke all other sessions" });
    expect(action).toBeDisabled();
    expect(action).toHaveAttribute("title", "There are no other active sessions to revoke.");
  });
});
