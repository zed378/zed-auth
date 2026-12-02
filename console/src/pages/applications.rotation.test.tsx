import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Link, MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, expect, it, vi } from "vitest";
import { ApplicationsPage } from "./ApplicationsPage";
import { queryKeys } from "../lib/api/client";
import { AuthProvider } from "../lib/auth/AuthProvider";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { signIn } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: () => Promise.reject(new AuthError("login_required", null)) };
});

const application = { id: "app-1", name: "Portal", type: "web", has_secret: true, redirect_uris: [] };

function mount() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData([...queryKeys.projects, "org-1"], [{ id: "p1", name: "Inventory" }]);
  render(<QueryClientProvider client={client}><MemoryRouter initialEntries={["/projects/p1"]}>
    <AuthProvider><Link to="/projects/p2">Other project</Link>
      <Routes><Route path="/projects/:projectId" element={<ApplicationsPage />} /></Routes>
    </AuthProvider>
  </MemoryRouter></QueryClientProvider>);
  return client;
}

beforeEach(() => {
  clearToken(); sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
});

it("confirms the 24-hour overlap before rotating and reveals the secret only once", async () => {
  const requests: string[] = [];
  vi.stubGlobal("fetch", async (request: Request) => {
    if (request.method !== "POST") return Response.json({ applications: [application] });
    requests.push(request.url);
    return Response.json({ client_secret: "rotated-once", previous_secret_expires_at: "2026-12-01T12:00:00Z" });
  });
  const client = mount();
  await userEvent.click(await screen.findByRole("button", { name: "Rotate secret" }));
  const dialog = screen.getByRole("dialog", { name: "Rotate the secret for Portal?" });
  expect(dialog).toHaveTextContent("24 hours");
  expect(requests).toEqual([]);
  await userEvent.click(within(dialog).getByRole("button", { name: "Rotate secret" }));
  expect(await screen.findByLabelText("Client secret")).toHaveValue("rotated-once");
  await waitFor(() => expect(client.getMutationCache().getAll().every((mutation) => mutation.state.status === "success")).toBe(true));
  expect(client.getMutationCache().getAll().map((mutation) => mutation.state.data)).not.toContain("rotated-once");
  expect(new URL(requests[0]).pathname).toBe("/v1/organizations/org-1/projects/p1/applications/app-1/rotate-secret");
  expect(new URL(requests[0]).searchParams.get("overlap_hours")).toBe("24");
  await userEvent.keyboard("{Escape}");
  expect(screen.getByLabelText("Client secret")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("checkbox"));
  await userEvent.click(screen.getByRole("button", { name: "Done" }));
  expect(screen.queryByDisplayValue("rotated-once")).not.toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Rotate secret" }));
  expect(screen.queryByDisplayValue("rotated-once")).not.toBeInTheDocument();
  expect(requests).toHaveLength(1);
});

it("offers rotation only for confidential applications", async () => {
  vi.stubGlobal("fetch", async () => Response.json({ applications: [application,
    { ...application, id: "spa", name: "Public portal", type: "spa", has_secret: false },
    { ...application, id: "saml", name: "SAML portal", type: "saml", has_secret: false },
  ] }));
  mount();
  await screen.findByText("Public portal");
  expect(screen.getAllByRole("button", { name: "Rotate secret" })).toHaveLength(1);
});

it("hides credential actions from a project owner without organization administration", async () => {
  signIn(["PROJECT_OWNER"]);
  vi.stubGlobal("fetch", async () => Response.json({ applications: [application] }));
  mount();
  await screen.findByText("Portal");
  expect(screen.queryByRole("button", { name: "Rotate secret" })).not.toBeInTheDocument();
});

it("keeps a successfully issued secret when refreshing the application list fails", async () => {
  const invalidation = vi.spyOn(QueryClient.prototype, "invalidateQueries").mockRejectedValue(new Error("Refresh failed"));
  try {
    vi.stubGlobal("fetch", async (request: Request) => request.method === "POST"
      ? Response.json({ client_secret: "committed-secret" }) : Response.json({ applications: [application] }));
    mount();
    await userEvent.click(await screen.findByRole("button", { name: "Rotate secret" }));
    await userEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Rotate secret" }));
    expect(await screen.findByLabelText("Client secret")).toHaveValue("committed-secret");
  } finally { invalidation.mockRestore(); }
});

it("retains the confirmation after failure and retries without exposing server details", async () => {
  let fail = true;
  vi.stubGlobal("fetch", async (request: Request) => {
    if (request.method !== "POST") return Response.json({ applications: [application] });
    return fail ? Response.json({ error: { code: "INTERNAL_ERROR", message: "private diagnostic" } }, { status: 500 })
      : Response.json({ client_secret: "retry-secret" });
  });
  mount();
  await userEvent.click(await screen.findByRole("button", { name: "Rotate secret" }));
  await userEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Rotate secret" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("The secret could not be rotated. Try again.");
  expect(screen.queryByText("private diagnostic")).not.toBeInTheDocument();
  fail = false;
  await userEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Rotate secret" }));
  expect(await screen.findByLabelText("Client secret")).toHaveValue("retry-secret");
});

it("locks pending confirmation and discards a late secret after project navigation", async () => {
  let finish!: (response: Response) => void;
  const posts = vi.fn();
  vi.stubGlobal("fetch", async (request: Request) => {
    if (request.method !== "POST") return Response.json({ applications: [application] });
    posts();
    return new Promise<Response>((resolve) => { finish = resolve; });
  });
  mount();
  await userEvent.click(await screen.findByRole("button", { name: "Rotate secret" }));
  await userEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Rotate secret" }));
  await waitFor(() => expect(finish).toBeTypeOf("function"));
  expect(screen.getByRole("button", { name: "Cancel" })).toBeDisabled();
  await userEvent.keyboard("{Escape}");
  expect(screen.getByRole("dialog")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("link", { name: "Other project" }));
  await act(async () => { finish(Response.json({ client_secret: "old-project-secret" })); });
  expect(screen.queryByLabelText("Client secret")).not.toBeInTheDocument();
  expect(posts).toHaveBeenCalledTimes(1);
});
