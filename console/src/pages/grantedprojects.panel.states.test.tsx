import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { GrantedProjectsPage } from "./GrantedProjectsPage";
import { queryKeys } from "../lib/api/client";
import { AuthProvider } from "../lib/auth/AuthProvider";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { signIn } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: () => Promise.reject(new AuthError("login_required", null)) };
});

const grant = {
  id: "g1", project_id: "p1", project_name: "Till", granting_org_id: "vendor",
  granting_org_name: "Acme Vendor", granted_role_keys: ["cashier"], holder_count: 1,
  status: "active", created_at: "2026-09-10T00:00:00Z", revoked_at: null,
};
const assignment = { user_id: "u1", project_id: "p1", project_grant_id: "g1", role_keys: ["cashier"] };
const member = { id: "u1", email: "private@bravo.test", display_name: "Private person", status: "active" };
const assignmentKey = [...queryKeys.delegatedGrants, "org-1", "g1"];
const usersKey = [...queryKeys.users, "org-1", ""];
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), {
  status, headers: { "Content-Type": "application/json" },
});
const denied = () => json({ error: { code: "unknown_proxy_code", message: "Private server detail" } }, 403);

function mount(cached = false) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData([...queryKeys.receivedGrants, "org-1"], [grant]);
  if (cached) {
    const old = { updatedAt: Date.now() - 60_000 };
    client.setQueryData(assignmentKey, [assignment], old);
    client.setQueryData(usersKey, { items: [member], complete: true }, old);
  }
  render(<QueryClientProvider client={client}><MemoryRouter initialEntries={["/granted-projects"]}>
    <AuthProvider><GrantedProjectsPage /></AuthProvider>
  </MemoryRouter></QueryClientProvider>);
  return client;
}

async function openPanel() {
  await userEvent.click(await screen.findByRole("button", { name: "Assign roles" }));
  return within(await screen.findByRole("dialog", { name: "Till from Acme Vendor" }));
}

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
});

it("updates an open assignment panel when the granting organization ends the grant", async () => {
  let current = grant;
  const writes: string[] = [];
  vi.stubGlobal("fetch", async (request: Request) => {
    if (request.method !== "GET") writes.push(request.method);
    if (request.url.includes("/user-grants")) return json({ grants: [assignment] });
    if (request.url.includes("/project-grants")) return json({ grants: [current] });
    return json({ users: [member] });
  });
  const client = mount();
  const panel = await openPanel();
  await userEvent.selectOptions(await panel.findByLabelText("Person"), "u1");
  await userEvent.click(panel.getByRole("checkbox"));
  expect(panel.getByRole("button", { name: "Assign roles" })).toBeEnabled();

  current = { ...grant, status: "revoked" };
  await act(async () => {
    await client.invalidateQueries({ queryKey: [...queryKeys.receivedGrants, "org-1"] });
  });
  expect(await panel.findByText("Acme Vendor ended this grant")).toBeInTheDocument();
  expect(panel.queryByLabelText("Person")).not.toBeInTheDocument();
  expect(panel.queryByRole("button", { name: "Assign roles" })).not.toBeInTheDocument();
  expect(panel.getByRole("button", { name: "Remove" })).toBeEnabled();
  expect(writes).toEqual([]);
});

describe("Granted Project panel collection states", () => {
  it("refreshes an open removal consequence and closes it when the assignment disappears", async () => {
    let current = [assignment];
    const writes: string[] = [];
    vi.stubGlobal("fetch", async (request: Request) => {
      if (request.method !== "GET") writes.push(request.method);
      return request.url.includes("/user-grants")
        ? json({ grants: current }) : json({ users: [member] });
    });
    const client = mount();
    client.setQueryData([...queryKeys.receivedGrants, "org-1"], [{ ...grant, granted_role_keys: ["cashier", "manager"] }]);
    const panel = await openPanel();
    await userEvent.click(await panel.findByRole("button", { name: "Remove" }));
    expect(screen.getByRole("dialog", { name: "Remove these roles?" })).toHaveTextContent("cashier");

    current = [{ ...assignment, role_keys: ["manager"] }];
    await act(async () => { await client.invalidateQueries({ queryKey: assignmentKey }); });
    await waitFor(() => expect(screen.getByRole("dialog", { name: "Remove these roles?" })).toHaveTextContent("manager"));
    expect(screen.getByRole("dialog", { name: "Remove these roles?" })).not.toHaveTextContent("cashier");

    current = [];
    await act(async () => { await client.invalidateQueries({ queryKey: assignmentKey }); });
    await waitFor(() => expect(screen.queryByRole("dialog", { name: "Remove these roles?" })).not.toBeInTheDocument());
    expect(panel.getByText(/Nobody in this organization/)).toBeInTheDocument();
    expect(writes).toEqual([]);
  });

  it("announces pending assignments and members without flashing an empty result", async () => {
    const pending: { url: string; finish: (response: Response) => void }[] = [];
    vi.stubGlobal("fetch", (request: Request) => new Promise<Response>((finish) => {
      pending.push({ url: request.url, finish });
    }));
    mount();
    const panel = await openPanel();
    expect(panel.getByText("Loading role assignments")).toBeInTheDocument();
    expect(panel.getByText("Loading organization members")).toBeInTheDocument();
    expect(panel.queryByText(/Nobody in this organization/)).not.toBeInTheDocument();
    expect(panel.queryByLabelText("Person")).not.toBeInTheDocument();
    expect(panel.getByRole("button", { name: "Assign roles" })).toBeDisabled();
    await act(async () => {
      for (const item of pending) item.finish(json(item.url.includes("/user-grants") ? { grants: [] } : { users: [member] }));
    });
    expect(await panel.findByText(/Nobody in this organization/)).toBeInTheDocument();
    expect(panel.getByLabelText("Person")).toBeInTheDocument();
  });

  it("keeps stale assignments and retries only their failed request", async () => {
    const requested: string[] = [];
    let fail = true;
    vi.stubGlobal("fetch", async (request: Request) => {
      requested.push(request.url);
      return request.url.includes("/user-grants")
        ? fail ? json({ error: { code: "SERVER_ERROR" } }, 500) : json({ grants: [assignment] })
        : json({ users: [member] });
    });
    mount(true);
    const panel = await openPanel();
    expect(await panel.findByRole("alert")).toHaveTextContent(/last-known data/i);
    expect(panel.getByText(member.email)).toBeInTheDocument();
    expect(panel.getByRole("button", { name: "Remove" })).toBeEnabled();
    const before = requested.length;
    fail = false;
    await userEvent.click(panel.getByRole("button", { name: "Try again" }));
    await waitFor(() => expect(panel.queryByRole("alert")).not.toBeInTheDocument());
    expect(requested.slice(before)).toHaveLength(1);
    expect(requested[before]).toContain("/project-grants/g1/user-grants");
    expect(panel.getByRole("button", { name: "Remove" })).toBeEnabled();
  });

  it("shows a request failure without inventing an empty assignment result", async () => {
    vi.stubGlobal("fetch", async (request: Request) => request.url.includes("/user-grants")
      ? json({ error: { code: "SERVER_ERROR" } }, 500) : json({ users: [member] }));
    mount();
    const panel = await openPanel();
    expect(await panel.findByRole("alert")).toHaveTextContent("The request could not be completed");
    expect(panel.queryByText(/Nobody in this organization/)).not.toBeInTheDocument();
    expect(panel.queryByText(/last-known data/i)).not.toBeInTheDocument();
    expect(panel.getByRole("button", { name: "Assign roles" })).toBeDisabled();
  });

  it("distinguishes a network failure from a server response", async () => {
    vi.stubGlobal("fetch", async (request: Request) => {
      if (request.url.includes("/user-grants")) throw new TypeError("Failed to fetch");
      return json({ users: [member] });
    });
    mount();
    const panel = await openPanel();
    expect(await panel.findByRole("alert")).toHaveTextContent("Could not reach the service");
    expect(panel.getByRole("button", { name: "Try again" })).toBeInTheDocument();
    expect(panel.queryByText(/Nobody in this organization/)).not.toBeInTheDocument();
  });

  it("suppresses cached assignments and an open removal confirmation after assignment denial", async () => {
    let deny = false;
    vi.stubGlobal("fetch", async (request: Request) => request.url.includes("/user-grants")
      ? deny ? denied() : json({ grants: [assignment] }) : json({ users: [member] }));
    const client = mount(true);
    const panel = await openPanel();
    await userEvent.click(await panel.findByRole("button", { name: "Remove" }));
    expect(await screen.findByRole("dialog", { name: "Remove these roles?" })).toBeInTheDocument();
    deny = true;
    await act(async () => { await client.invalidateQueries({ queryKey: assignmentKey }); });
    expect(await panel.findByRole("alert")).toHaveTextContent(/review your access/i);
    expect(screen.queryByRole("dialog", { name: "Remove these roles?" })).not.toBeInTheDocument();
    expect(panel.queryByText(member.email)).not.toBeInTheDocument();
    expect(panel.queryByText("u1")).not.toBeInTheDocument();
    expect(panel.queryByLabelText("Person")).not.toBeInTheDocument();
    expect(panel.queryByRole("button", { name: "Assign roles" })).not.toBeInTheDocument();
    expect(panel.queryByRole("button", { name: "Try again" })).not.toBeInTheDocument();
    expect(screen.queryByText("Private server detail")).not.toBeInTheDocument();
  });

  it("removes cached directory names and its selection while retaining independently allowed assignment IDs", async () => {
    let deny = false;
    vi.stubGlobal("fetch", async (request: Request) => request.url.includes("/user-grants")
      ? json({ grants: [assignment] }) : deny ? denied() : json({ users: [member] }));
    const client = mount(true);
    const panel = await openPanel();
    await userEvent.click(await panel.findByRole("button", { name: "Remove" }));
    deny = true;
    await act(async () => { await client.invalidateQueries({ queryKey: usersKey }); });
    expect(await panel.findByRole("alert")).toHaveTextContent(/review your access/i);
    expect(panel.getByText("u1")).toBeInTheDocument();
    expect(screen.queryByText(member.email)).not.toBeInTheDocument();
    expect(screen.queryByText("Private person")).not.toBeInTheDocument();
    expect(panel.queryByLabelText("Person")).not.toBeInTheDocument();
    expect(panel.queryByRole("button", { name: "Assign roles" })).not.toBeInTheDocument();
    const confirmation = within(screen.getByRole("dialog", { name: "Remove these roles?" }));
    expect(confirmation.getByText(/u1 will lose/)).toBeInTheDocument();
    expect(confirmation.getByRole("button", { name: "Remove roles" })).toBeEnabled();
    expect(panel.getByRole("button", { name: "Remove" })).toBeEnabled();
  });

  it("keeps stale directory data during a transient failure and retries only the directory", async () => {
    let fail = true;
    const requested: string[] = [];
    vi.stubGlobal("fetch", async (request: Request) => {
      requested.push(request.url);
      return request.url.includes("/user-grants") ? json({ grants: [assignment] })
        : fail ? json({ error: { code: "SERVER_ERROR" } }, 500) : json({ users: [member] });
    });
    mount(true);
    const panel = await openPanel();
    expect(await panel.findByRole("alert")).toHaveTextContent(/last-known data/i);
    expect(panel.getByText(member.email)).toBeInTheDocument();
    const before = requested.length;
    fail = false;
    await userEvent.click(panel.getByRole("button", { name: "Try again" }));
    await waitFor(() => expect(panel.queryByRole("alert")).not.toBeInTheDocument());
    expect(requested.slice(before)).toHaveLength(1);
    expect(requested[before]).toContain("/organizations/org-1/users");
  });
});
