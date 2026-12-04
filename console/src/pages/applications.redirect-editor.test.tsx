import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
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
const app = { id: "app-1", name: "Portal", type: "web", has_secret: true,
  redirect_uris: ["https://portal.example/callback"],
  post_logout_redirect_uris: ["https://portal.example/logout"] };
function mount() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData([...queryKeys.projects, "org-1"], [{ id: "p1", name: "Inventory" }]);
  render(<QueryClientProvider client={client}><MemoryRouter initialEntries={["/projects/p1"]}>
    <AuthProvider><Routes><Route path="/projects/:projectId" element={<ApplicationsPage />} /></Routes></AuthProvider>
  </MemoryRouter></QueryClientProvider>);
}
beforeEach(() => {
  clearToken(); sessionStorage.clear(); signIn();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
});
it("edits URI rows, offers per-row undo, and saves only on request", async () => {
  const patches: unknown[] = [];
  vi.stubGlobal("fetch", async (request: Request) => {
    if (request.method === "PATCH") { patches.push(await request.json()); return Response.json(app); }
    return Response.json({ applications: [app] });
  });
  mount(); await userEvent.click(await screen.findByRole("button", { name: "Edit redirect URIs" }));
  await userEvent.click(await screen.findByRole("button", { name: "Remove Redirect URI 1" }));
  expect(screen.queryByLabelText("Redirect URI 1")).not.toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Undo removal" }));
  const callback = screen.getByLabelText("Redirect URI 1");
  await userEvent.clear(callback); await userEvent.type(callback, "https://portal.example/updated");
  await userEvent.type(screen.getByLabelText("New redirect URI"), "https://other.example/callback");
  await userEvent.click(screen.getByRole("button", { name: "Add redirect URI" }));
  await userEvent.click(screen.getByRole("button", { name: "Remove Post-logout redirect URI 1" }));
  expect(patches).toEqual([]);
  await userEvent.click(screen.getByRole("button", { name: "Save redirect URIs" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  expect(patches).toEqual([{ redirect_uris: ["https://portal.example/updated", "https://other.example/callback"], post_logout_redirect_uris: [] }]);
});
it("shows malformed and wildcard URI feedback inline and blocks saving", async () => {
  const patches = vi.fn();
  vi.stubGlobal("fetch", async (request: Request) => {
    if (request.method === "PATCH") { patches(); return Response.json(app); }
    return Response.json({ applications: [app] });
  });
  mount(); await userEvent.click(await screen.findByRole("button", { name: "Edit redirect URIs" }));
  const callback = await screen.findByLabelText("Redirect URI 1"), logout = screen.getByLabelText("Post-logout redirect URI 1");
  await userEvent.clear(callback); await userEvent.type(callback, "https://*.example/callback");
  await userEvent.clear(logout); await userEvent.type(logout, "not a URI");
  expect(callback).toHaveAttribute("aria-invalid", "true");
  expect(logout).toHaveAttribute("aria-invalid", "true");
  expect(document.getElementById(callback.getAttribute("aria-describedby")!)?.textContent).toMatch(/wildcards are not allowed/i);
  expect(document.getElementById(logout.getAttribute("aria-describedby")!)?.textContent).toMatch(/enter a valid absolute uri/i);
  await userEvent.click(screen.getByRole("button", { name: "Save redirect URIs" }));
  expect(patches).not.toHaveBeenCalled(); expect(screen.getByRole("dialog")).toBeInTheDocument();
});
it("puts the API's rejection on the row whose URI it quotes", async () => {
  const rows = { ...app, redirect_uris: ["https://one.example/cb", "https://two.example/cb"],
    post_logout_redirect_uris: ["https://one.example/cb"] };
  // The shape internal/application answers with: one field, the URI quoted.
  const issue = 'post-logout redirect URI "https://one.example/cb" points somewhere refused';
  vi.stubGlobal("fetch", async (request: Request) => request.method === "PATCH"
    ? Response.json({ error: { code: "VALIDATION_ERROR", details: [{ field: "application", issue }] } }, { status: 400 })
    : Response.json({ applications: [rows] }));
  mount(); await userEvent.click(await screen.findByRole("button", { name: "Edit redirect URIs" }));
  await userEvent.click(screen.getByRole("button", { name: "Save redirect URIs" }));
  await waitFor(() => expect(screen.getByLabelText("Post-logout redirect URI 1")).toHaveAttribute("aria-invalid", "true"));
  expect(screen.getByLabelText("Redirect URI 1")).toHaveAttribute("aria-invalid", "false");
  expect(screen.getByLabelText("Redirect URI 2")).toHaveAttribute("aria-invalid", "false");
  const id = screen.getByLabelText("Post-logout redirect URI 1").getAttribute("aria-describedby");
  expect(document.getElementById(id!)?.textContent).toContain(issue);
});

it("refuses to drop a cleared row silently, and accepts a hostname that looks hexadecimal", async () => {
  const patches: unknown[] = [];
  vi.stubGlobal("fetch", async (request: Request) => {
    if (request.method === "PATCH") { patches.push(await request.json()); return Response.json(app); }
    return Response.json({ applications: [app] });
  });
  mount(); await userEvent.click(await screen.findByRole("button", { name: "Edit redirect URIs" }));
  const callback = await screen.findByLabelText("Redirect URI 1");
  await userEvent.clear(callback);
  await userEvent.click(screen.getByRole("button", { name: "Save redirect URIs" }));
  expect(callback).toHaveAttribute("aria-invalid", "true");
  expect(patches).toEqual([]);
  await userEvent.type(callback, "https://fe90.example/cb");
  await userEvent.click(screen.getByRole("button", { name: "Save redirect URIs" }));
  await waitFor(() => expect(patches).toHaveLength(1));
});
