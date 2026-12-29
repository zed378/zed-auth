import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { GlobalSearch } from "./GlobalSearch";
import { AuthProvider } from "../../lib/auth/AuthProvider";
import { clearToken } from "../../lib/auth/tokens";
import { storeSession } from "../../test/harness";

const json = (body: unknown, status = 200) => Response.json(body, { status });
const organizations = [{ id: "org-1", name: "Acme", roles: ["ORG_ADMIN"] }];
const failure = (status = 500) => json({ error: { code: "SERVER_ERROR", message: "Private service detail" } }, status);

function mount() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={client}><MemoryRouter><AuthProvider>
    <GlobalSearch />
  </AuthProvider></MemoryRouter></QueryClientProvider>);
  return client;
}

async function search() {
  await screen.findByRole("button", { name: "Search" });
  fireEvent.keyDown(window, { key: "k", ctrlKey: true });
  const input = await screen.findByRole("combobox");
  fireEvent.change(input, { target: { value: "billing" } });
  return input;
}

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  storeSession();
});

describe("Global Search shared failure recovery", () => {
  it("announces a definitive error even while another directory is still loading", async () => {
    let finishUsers!: (response: Response) => void;
    vi.stubGlobal("fetch", async (request: Request) => {
      if (request.url.includes("/me/organizations")) return json({ organizations });
      if (request.url.includes("/projects")) return failure();
      return new Promise<Response>((resolve) => { finishUsers = resolve; });
    });
    mount();
    const input = await search();
    expect(await screen.findByRole("alert")).toHaveTextContent("The request could not be completed");
    expect(input).toHaveValue("billing");
    expect(screen.queryByText("No matching resources.")).not.toBeInTheDocument();
    expect(screen.queryByText("Searching…")).not.toBeInTheDocument();
    await act(async () => { finishUsers(json({ users: [] })); });
  });

  it("retries only the failed directory and preserves the search text and successful data", async () => {
    let fail = true;
    const requests: string[] = [];
    vi.stubGlobal("fetch", async (request: Request) => {
      requests.push(new URL(request.url).pathname);
      if (request.url.includes("/me/organizations")) return json({ organizations });
      if (request.url.includes("/projects")) return fail ? failure() : json({ projects: [{ id: "p1", name: "Billing" }] });
      return json({ users: [] });
    });
    mount();
    const input = await search();
    await screen.findByRole("alert");
    await waitFor(() => expect(requests).toHaveLength(3));
    const before = requests.length;
    fail = false;
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByRole("option", { name: /Billing.*p1.*Project/i })).toBeInTheDocument();
    expect(input).toHaveValue("billing");
    expect(requests.slice(before)).toEqual(["/v1/organizations/org-1/projects"]);
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("replaces stale matches with permission guidance without exposing server detail or retry", async () => {
    let deny = false;
    vi.stubGlobal("fetch", async (request: Request) => {
      if (request.url.includes("/me/organizations")) return json({ organizations });
      if (request.url.includes("/projects")) return deny ? failure(403) : json({ projects: [{ id: "p1", name: "Billing private project" }] });
      return json({ users: [] });
    });
    const client = mount();
    await search();
    await screen.findByRole("option", { name: /Billing private project/i });
    deny = true;
    await act(async () => { await client.invalidateQueries({ queryKey: ["global-search", "projects", "org-1"] }); });
    expect(await screen.findByRole("alert")).toHaveTextContent("You do not have access to this");
    expect(screen.queryByRole("option")).not.toBeInTheDocument();
    expect(screen.queryByText(/private service detail|Billing private project/)).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Try again" })).not.toBeInTheDocument();
  });

  it("offers connection recovery after a network failure", async () => {
    vi.stubGlobal("fetch", async (request: Request) => {
      if (request.url.includes("/me/organizations")) return json({ organizations });
      if (request.url.includes("/projects")) throw new TypeError("Failed to fetch");
      return json({ users: [] });
    });
    mount();
    await search();
    expect(await screen.findByRole("alert")).toHaveTextContent("Could not reach the service");
    expect(screen.getByRole("button", { name: "Try again" })).toBeInTheDocument();
  });
});
