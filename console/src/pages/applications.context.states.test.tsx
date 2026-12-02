import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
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

const project = { id: "p1", name: "Inventory", created_at: "2026-11-25T00:00:00Z" };
const application = { id: "app-1", name: "Inventory web", type: "web", has_secret: true, redirect_uris: [] };
const projectsKey = [...queryKeys.projects, "org-1"];

function mount(cached = false) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  if (cached) client.setQueryData(projectsKey, [project]);
  render(<QueryClientProvider client={client}><MemoryRouter initialEntries={["/projects/p1"]}>
    <AuthProvider><Routes><Route path="/projects/:projectId" element={<ApplicationsPage />} /></Routes></AuthProvider>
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

it("recovers a failed project name request without refetching applications", async () => {
  const requests: string[] = [];
  let fail = true;
  vi.stubGlobal("fetch", async (request: Request) => {
    const path = new URL(request.url).pathname;
    requests.push(path);
    if (path.endsWith("/applications")) return Response.json({ applications: [application] });
    if (fail) throw new TypeError("Failed to fetch");
    return Response.json({ projects: [project] });
  });
  mount();
  await screen.findByText(application.name);
  expect(await screen.findByRole("alert")).toHaveTextContent("Could not load the project name.");
  expect(screen.getByRole("alert")).toHaveTextContent("Check your connection");
  const table = screen.getByRole("table");
  requests.length = 0;
  fail = false;
  await userEvent.click(screen.getByRole("button", { name: "Try again" }));
  await waitFor(() => expect(screen.queryByRole("alert")).not.toBeInTheDocument());
  expect(requests).toEqual(["/v1/organizations/org-1/projects"]);
  expect(screen.getByRole("table")).toBe(table);
  expect(screen.getByRole("table")).toHaveAccessibleName("Applications in Inventory");
});

it("marks a cached project name as stale and preserves a registration draft during recovery", async () => {
  let fail = false;
  vi.stubGlobal("fetch", async (request: Request) => {
    if (new URL(request.url).pathname.endsWith("/applications")) return Response.json({ applications: [application] });
    return fail ? Response.json({ error: { code: "internal_error" } }, { status: 500 })
      : Response.json({ projects: [project] });
  });
  const client = mount(true);
  await screen.findByText(application.name);
  await userEvent.click(screen.getByRole("button", { name: "Register application" }));
  await userEvent.type(screen.getByLabelText("Name"), "Unsaved registration");
  fail = true;
  await act(async () => { await client.invalidateQueries({ queryKey: projectsKey }); });
  expect(await screen.findByRole("alert")).toHaveTextContent("Showing the last-known project name.");
  expect(screen.getByRole("alert")).toHaveTextContent("Try again");
  expect(screen.getByLabelText("Name")).toHaveValue("Unsaved registration");
  await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
  fail = false;
  await userEvent.click(screen.getByRole("button", { name: "Try again" }));
  await waitFor(() => expect(screen.queryByRole("alert")).not.toBeInTheDocument());
  await userEvent.click(screen.getByRole("button", { name: "Register application" }));
  expect(screen.getByLabelText("Name")).toHaveValue("Unsaved registration");
});
