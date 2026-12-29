import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, useLocation } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { AuthProvider } from "../../lib/auth/AuthProvider";
import { clearToken, storeToken } from "../../lib/auth/tokens";
import { OrgProvider } from "../../lib/org/OrgProvider";
import { expectNoAxeViolations } from "../../test/axe";
import { GlobalSearch } from "./GlobalSearch";
import { SEARCH_MAX_PAGES } from "./searchResults";

const token = (roles: string[] | null = ["ORG_ADMIN"]) => `header.${btoa(JSON.stringify({
  sub: "user-1", org_id: "org-1", ...(roles === null ? {} : { "urn:authservice:manager_roles": roles }), exp: 2_000_000_000,
})).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "")}.signature`;

function renderSearch(roles: string[] | null = ["ORG_ADMIN"], initialEntries = ["/users"]) {
  storeToken(token(roles), 3600);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const view = render(<QueryClientProvider client={client}>
    <MemoryRouter initialEntries={initialEntries}>
      <AuthProvider>
        <OrgProvider>
          <GlobalSearch />
          <LocationProbe />
        </OrgProvider>
      </AuthProvider>
    </MemoryRouter>
  </QueryClientProvider>);
  return { ...view, client };
}

function LocationProbe() {
  const location = useLocation();
  return <output data-testid="location">{location.pathname + location.search}</output>;
}

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

function requestedPaths(): string[] {
  return vi.mocked(fetch).mock.calls.map(([input]) =>
    new URL(typeof input === "string" ? input : input instanceof URL ? input.href : input.url).pathname,
  );
}

beforeEach(() => {
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL) => {
    const url = new URL(typeof input === "string" ? input : input instanceof URL ? input.href : input.url);
    if (url.pathname === "/v1/me/organizations") {
      return Response.json({ organizations: [{ id: "org-1", name: "Acme", roles: ["ORG_ADMIN"] }] });
    }
    if (url.pathname === "/v1/organizations/org-1/projects") {
      return Response.json({ projects: [{ id: "project-1", name: "Billing", created_at: "", updated_at: "" }] });
    }
    if (url.pathname === "/v1/organizations/org-1/users") {
      return Response.json({ users: [{ id: "user-2", email: "billing@example.test", display_name: "Rina", status: "active", mfa_enabled: false, email_verified: true, created_at: "", updated_at: "" }] });
    }
    if (/^\/v1\/organizations\/org-1\/users\/[0-9a-f-]+$/i.test(url.pathname)) {
      return Response.json({ error: { code: "PERMISSION_DENIED", message: "Forbidden" } }, { status: 403 });
    }
    if (/^\/v1\/organizations\/org-1\/projects\/[0-9a-f-]+$/i.test(url.pathname)) {
      return Response.json({ error: { code: "NOT_FOUND", message: "Not found" } }, { status: 404 });
    }
    return Response.json({ error: { code: "NOT_FOUND", message: "Not found" } }, { status: 404 });
  }));
});

afterEach(() => {
  vi.useRealTimers();
  clearToken();
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
});

describe("global search", () => {
  it("opens from Ctrl+K, groups matches, supports arrow and Enter selection", async () => {
    const user = userEvent.setup();
    renderSearch();
    await screen.findByRole("button", { name: "Search" });
    await user.keyboard("{Control>}k{/Control}");

    const input = await screen.findByRole("combobox", { name: "Search organizations, projects, and users" });
    await user.type(input, "billing");

    const option = await screen.findByRole("option", { name: /Billing.*project-1.*Project/i });
    expect(screen.getByRole("group", { name: "Project results" })).toContainElement(option);
    expect(await screen.findByRole("option", { name: /Rina.*billing@example.test.*User/i })).toBeInTheDocument();

    await user.keyboard("{ArrowDown}{Enter}");
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(screen.getByTestId("location")).toHaveTextContent("/users/user-2?org=org-1");
  });

  it("ignores Enter while the shown results belong to an earlier query", async () => {
    const user = userEvent.setup();
    renderSearch();
    await screen.findByRole("button", { name: "Search" });
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    const input = await screen.findByRole("combobox");
    await user.type(input, "billing");
    await screen.findByRole("option", { name: /Billing.*project-1.*Project/i });
    fireEvent.change(input, { target: { value: "zzz" } });
    expect(screen.queryByRole("option")).not.toBeInTheDocument();
    fireEvent.keyDown(input, { key: "Enter" });
    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(screen.getByTestId("location")).toHaveTextContent(/^\/users$/);
  });

  it("keeps ordinary signed-in users out of directory search", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => Response.json({ organizations: [] })));
    const { client } = renderSearch(["PROJECT_OWNER"]);
    await waitFor(() => expect(client.isFetching()).toBe(0));
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    expect(screen.queryByRole("button", { name: "Search" })).not.toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(requestedPaths()).toEqual(["/v1/me/organizations"]);
  });

  it("derives directory endpoint scope from the server and never calls org endpoints the caller does not administer", async () => {
    vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL) => {
      const url = new URL(typeof input === "string" ? input : input instanceof URL ? input.href : input.url);
      if (url.pathname === "/v1/me/organizations") {
        return Response.json({ organizations: [{ id: "org-1", name: "Acme", roles: ["ORG_ADMIN"] }] });
      }
      return Response.json({ error: { code: "PERMISSION_DENIED", message: "Forbidden" } }, { status: 403 });
    }));

    // Caller switched to org-2 in the URL, but server says they only administer org-1.
    const { client } = renderSearch(["ORG_ADMIN"], ["/users?org=org-2"]);
    await waitFor(() => expect(client.isFetching()).toBe(0));
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    expect(screen.queryByRole("button", { name: "Search" })).toBeNull();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.queryByText(/forbidden|not found|permission denied/i)).toBeNull();
    const paths = requestedPaths();
    expect(paths).toContain("/v1/me/organizations");
    expect(paths).not.toContain("/v1/organizations");
    expect(paths.some((path) => path.includes("/v1/organizations/org-2/"))).toBe(false);
  });

  it("scopes identifier lookups to the active org and does not distinguish forbidden from absent", async () => {
    const user = userEvent.setup();
    renderSearch();
    await screen.findByRole("button", { name: "Search" });
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    await user.type(await screen.findByRole("combobox"), "123e4567-e89b-42d3-a456-426614174000");

    expect(await screen.findByText("No matching resources.")).toBeInTheDocument();
    expect(screen.queryByText(/forbidden|not found|permission denied/i)).not.toBeInTheDocument();
    const paths = requestedPaths();
    expect(paths).toContain("/v1/organizations/org-1/projects/123e4567-e89b-42d3-a456-426614174000");
    expect(paths).toContain("/v1/organizations/org-1/users/123e4567-e89b-42d3-a456-426614174000");
    expect(paths.some((path) => path.includes("org-2"))).toBe(false);
  });

  it("bounds unsearchable list requests, filters only fetched pages, and reports partial results", async () => {
    const user = userEvent.setup();
    let projectRequests = 0;
    vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL) => {
      const url = new URL(typeof input === "string" ? input : input instanceof URL ? input.href : input.url);
      if (url.pathname === "/v1/me/organizations") {
        return Response.json({ organizations: [{ id: "org-1", name: "Acme", roles: ["ORG_ADMIN"] }] });
      }
      if (url.pathname === "/v1/organizations/org-1/projects") {
        projectRequests += 1;
        const pageToken = url.searchParams.get("page_token");
        if (pageToken === null) {
          return Response.json({
            projects: [{ id: "project-1", name: "Billing Core", created_at: "", updated_at: "" }],
            page_info: { next_page_token: "p2" },
          });
        }
        if (pageToken === "p2") {
          return Response.json({
            projects: [{ id: "project-2", name: "Billing Edge", created_at: "", updated_at: "" }],
            page_info: { next_page_token: "p3" },
          });
        }
        return Response.json({
          projects: [{ id: "project-3", name: "Billing Later Page", created_at: "", updated_at: "" }],
        });
      }
      if (url.pathname === "/v1/organizations/org-1/users") {
        return Response.json({ users: [] });
      }
      return Response.json({ error: { code: "NOT_FOUND", message: "Not found" } }, { status: 404 });
    }));

    renderSearch();
    await user.click(await screen.findByRole("button", { name: "Search" }));
    const input = await screen.findByRole("combobox");
    await user.type(input, "billing");

    expect(await screen.findByRole("option", { name: /Billing Core/i })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: /Billing Edge/i })).toBeInTheDocument();
    expect(screen.queryByRole("option", { name: /Billing Later Page/i })).not.toBeInTheDocument();
    expect(projectRequests).toBe(SEARCH_MAX_PAGES);
    expect(screen.getByText(/partial results: searched only the first 2 projects/i)).toBeInTheDocument();

    await user.clear(input);
    await user.type(input, "later");
    expect(await screen.findByText("No matching resources.")).toBeInTheDocument();
    expect(screen.getByText(/partial results: searched only the first 2 projects/i)).toBeInTheDocument();
  });

  it("prevents stale responses and late stale errors from overwriting newer search results", async () => {
    const staleSuccess = deferred<Response>();
    const newerSuccess = deferred<Response>();
    const staleFailure = deferred<Response>();
    const newerSuccessAfterError = deferred<Response>();

    vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL) => {
      const url = new URL(typeof input === "string" ? input : input instanceof URL ? input.href : input.url);
      if (url.pathname === "/v1/me/organizations") {
        return Response.json({ organizations: [{ id: "org-1", name: "Acme", roles: ["ORG_ADMIN"] }] });
      }
      if (url.pathname === "/v1/organizations/org-1/projects") {
        return Response.json({ projects: [] });
      }
      if (url.pathname === "/v1/organizations/org-1/users") {
        const search = url.searchParams.get("search");
        if (search === "alpha") return staleSuccess.promise;
        if (search === "beta") return newerSuccess.promise;
        if (search === "gamma") return staleFailure.promise;
        if (search === "delta") return newerSuccessAfterError.promise;
      }
      return Response.json({ error: { code: "NOT_FOUND", message: "Not found" } }, { status: 404 });
    }));

    renderSearch();
    await screen.findByRole("button", { name: "Search" });
    vi.useFakeTimers();
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    const input = screen.getByRole("combobox");

    fireEvent.change(input, { target: { value: "alpha" } });
    await act(async () => { await vi.advanceTimersByTimeAsync(250); });

    fireEvent.change(input, { target: { value: "beta" } });
    await act(async () => { await vi.advanceTimersByTimeAsync(250); });

    await act(async () => {
      newerSuccess.resolve(Response.json({
        users: [{ id: "user-beta", email: "beta@example.test", display_name: "Beta User", status: "active", mfa_enabled: false, email_verified: true, created_at: "", updated_at: "" }],
      }));
    });
    await act(async () => { await vi.advanceTimersByTimeAsync(1); });
    expect(screen.getByRole("option", { name: /Beta User/i })).toBeInTheDocument();

    await act(async () => {
      staleSuccess.resolve(Response.json({
        users: [{ id: "user-alpha", email: "alpha@example.test", display_name: "Alpha User", status: "active", mfa_enabled: false, email_verified: true, created_at: "", updated_at: "" }],
      }));
    });
    await act(async () => { await vi.advanceTimersByTimeAsync(1); });
    expect(screen.getByRole("option", { name: /Beta User/i })).toBeInTheDocument();
    expect(screen.queryByRole("option", { name: /Alpha User/i })).not.toBeInTheDocument();

    fireEvent.change(input, { target: { value: "gamma" } });
    await act(async () => { await vi.advanceTimersByTimeAsync(250); });
    fireEvent.change(input, { target: { value: "delta" } });
    await act(async () => { await vi.advanceTimersByTimeAsync(250); });

    await act(async () => {
      newerSuccessAfterError.resolve(Response.json({
        users: [{ id: "user-delta", email: "delta@example.test", display_name: "Delta User", status: "active", mfa_enabled: false, email_verified: true, created_at: "", updated_at: "" }],
      }));
    });
    await act(async () => { await vi.advanceTimersByTimeAsync(1); });
    expect(screen.getByRole("option", { name: /Delta User/i })).toBeInTheDocument();

    await act(async () => {
      staleFailure.resolve(Response.json({ error: { code: "INTERNAL", message: "Boom" } }, { status: 500 }));
    });
    await act(async () => { await vi.advanceTimersByTimeAsync(1); });
    expect(screen.getByRole("option", { name: /Delta User/i })).toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("avoids loading flash for fast responses and shows loading only when slow", async () => {
    const slowUsers = deferred<Response>();
    let mode: "fast" | "slow" = "fast";

    vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL) => {
      const url = new URL(typeof input === "string" ? input : input instanceof URL ? input.href : input.url);
      if (url.pathname === "/v1/me/organizations") {
        return Response.json({ organizations: [{ id: "org-1", name: "Acme", roles: ["ORG_ADMIN"] }] });
      }
      if (url.pathname === "/v1/organizations/org-1/projects") {
        return Response.json({ projects: [] });
      }
      if (url.pathname === "/v1/organizations/org-1/users") {
        if (mode === "fast") {
          return Response.json({ users: [] });
        }
        return slowUsers.promise;
      }
      return Response.json({ error: { code: "NOT_FOUND", message: "Not found" } }, { status: 404 });
    }));

    renderSearch();
    await screen.findByRole("button", { name: "Search" });
    vi.useFakeTimers();
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    const input = screen.getByRole("combobox");

    fireEvent.change(input, { target: { value: "fast" } });
    await act(async () => { await vi.advanceTimersByTimeAsync(250); });
    await act(async () => { await vi.advanceTimersByTimeAsync(1); });
    expect(screen.queryByText("Searching…")).not.toBeInTheDocument();
    expect(screen.getByText("No matching resources.")).toBeInTheDocument();

    mode = "slow";
    fireEvent.change(input, { target: { value: "slow" } });
    await act(async () => { await vi.advanceTimersByTimeAsync(250); });
    await act(async () => { await vi.advanceTimersByTimeAsync(199); });
    expect(screen.queryByText("Searching…")).not.toBeInTheDocument();

    await act(async () => { await vi.advanceTimersByTimeAsync(1); });
    expect(screen.getByText("Searching…")).toBeInTheDocument();

    await act(async () => {
      slowUsers.resolve(Response.json({
        users: [{ id: "user-slow", email: "slow@example.test", display_name: "Slow User", status: "active", mfa_enabled: false, email_verified: true, created_at: "", updated_at: "" }],
      }));
    });
    await act(async () => { await vi.advanceTimersByTimeAsync(1); });
    expect(screen.queryByText("Searching…")).not.toBeInTheDocument();
    expect(screen.getByRole("option", { name: /Slow User/i })).toBeInTheDocument();
  });

  it("keeps the search input and retries failed requests on error", async () => {
    const user = userEvent.setup();
    let failUsers = true;
    vi.stubGlobal("fetch", vi.fn(async (input: RequestInfo | URL) => {
      const url = new URL(typeof input === "string" ? input : input instanceof URL ? input.href : input.url);
      if (url.pathname === "/v1/me/organizations") {
        return Response.json({ organizations: [{ id: "org-1", name: "Acme", roles: ["ORG_ADMIN"] }] });
      }
      if (url.pathname === "/v1/organizations/org-1/projects") {
        return Response.json({ projects: [] });
      }
      if (url.pathname === "/v1/organizations/org-1/users") {
        if (failUsers) {
          return Response.json({ error: { code: "INTERNAL", message: "Service failed" } }, { status: 500 });
        }
        return Response.json({
          users: [{ id: "user-2", email: "billing@example.test", display_name: "Rina", status: "active", mfa_enabled: false, email_verified: true, created_at: "", updated_at: "" }],
        });
      }
      return Response.json({ error: { code: "NOT_FOUND", message: "Not found" } }, { status: 404 });
    }));

    renderSearch();
    await user.click(await screen.findByRole("button", { name: "Search" }));
    const input = await screen.findByRole("combobox");
    await user.type(input, "billing");

    expect(await screen.findByRole("alert")).toHaveTextContent(/request could not be completed/i);
    expect(input).toHaveValue("billing");

    failUsers = false;
    await user.click(screen.getByRole("button", { name: /try again/i }));
    expect(await screen.findByRole("option", { name: /Rina/i })).toBeInTheDocument();
  });

  it("dismisses with Escape and returns focus to the opener", async () => {
    const user = userEvent.setup();
    renderSearch();
    const opener = await screen.findByRole("button", { name: "Search" });
    await user.click(opener);
    expect(screen.getByRole("combobox")).toHaveFocus();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(opener).toHaveFocus();
  });

  it("reports the results popup as expanded while the search dialog is open", async () => {
    const user = userEvent.setup();
    renderSearch();
    const opener = await screen.findByRole("button", { name: "Search" });
    await user.click(opener);

    const input = screen.getByRole("combobox");
    expect(input).toHaveAttribute("aria-expanded", "true");

    await user.keyboard("{Escape}");
    expect(screen.queryByRole("combobox")).not.toBeInTheDocument();
  });

  it("passes automated WCAG 2.1 AA checks across closed, empty, and result states", async () => {
    const user = userEvent.setup();
    const { container } = renderSearch();
    await screen.findByRole("button", { name: "Search" });
    await expectNoAxeViolations(container);

    await user.click(screen.getByRole("button", { name: "Search" }));
    await expectNoAxeViolations(container);

    const input = screen.getByRole("combobox");
    await user.type(input, "billing");
    await screen.findByRole("option", { name: /Billing.*project-1.*Project/i });
    await expectNoAxeViolations(container);

    await user.clear(input);
    await user.type(input, "nomatch");
    await screen.findByText("No matching resources.");
    await expectNoAxeViolations(container);
  });
});
