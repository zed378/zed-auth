import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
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

const application = { id: "app-1", name: "Portal", type: "web", has_secret: true,
  redirect_uris: ["https://portal.example/callback"], post_logout_redirect_uris: ["https://portal.example/logout"] };

function mount() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData([...queryKeys.projects, "org-1"], [{ id: "p1", name: "Inventory" }]);
  render(<QueryClientProvider client={client}><MemoryRouter initialEntries={["/projects/p1"]}>
    <AuthProvider><Link to="/projects/p2">Other project</Link><Routes>
      <Route path="/projects/:projectId" element={<ApplicationsPage />} />
    </Routes></AuthProvider>
  </MemoryRouter></QueryClientProvider>);
}

beforeEach(() => {
  clearToken(); sessionStorage.clear(); signIn();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
});

it("edits the existing URI lists, supports undo, and patches only redirects", async () => {
  const bodies: unknown[] = [];
  const urls: string[] = [];
  vi.stubGlobal("fetch", async (request: Request) => {
    if (request.method === "PATCH") {
      bodies.push(await request.json()); urls.push(new URL(request.url).pathname);
      return Response.json(application);
    }
    return Response.json({ applications: [application] });
  });
  mount();
  await userEvent.click(await screen.findByRole("button", { name: "Edit redirect URIs" }));
  const redirects = screen.getByLabelText("Redirect URIs");
  expect(redirects).toHaveValue(application.redirect_uris[0]);
  expect(screen.getByLabelText("Post-logout redirect URIs")).toHaveValue(application.post_logout_redirect_uris[0]);
  await userEvent.clear(redirects);
  await userEvent.click(screen.getByRole("button", { name: "Undo changes" }));
  expect(redirects).toHaveValue(application.redirect_uris[0]);
  expect(bodies).toEqual([]);
  expect(screen.getByRole("dialog")).toBeInTheDocument();
  await userEvent.clear(redirects);
  await userEvent.type(redirects, " https://new.example/callback \n\nhttps://other.example/cb");
  await userEvent.clear(screen.getByLabelText("Post-logout redirect URIs"));
  await userEvent.click(screen.getByRole("button", { name: "Save redirect URIs" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  expect(bodies).toEqual([{ redirect_uris: ["https://new.example/callback", "https://other.example/cb"], post_logout_redirect_uris: [] }]);
  expect(urls).toEqual(["/v1/organizations/org-1/projects/p1/applications/app-1"]);
});

it("retains a draft rejected by the application's backend validation and allows correction", async () => {
  let reject = true;
  const patches = vi.fn();
  vi.stubGlobal("fetch", async (request: Request) => {
    if (request.method !== "PATCH") return Response.json({ applications: [application] });
    patches();
    return reject ? Response.json({ error: { code: "VALIDATION_ERROR", details: [{ field: "application", issue: "Wildcards are not allowed." }] } }, { status: 400 })
      : Response.json(application);
  });
  mount();
  await userEvent.click(await screen.findByRole("button", { name: "Edit redirect URIs" }));
  const redirects = screen.getByLabelText("Redirect URIs");
  await userEvent.clear(redirects);
  await userEvent.type(redirects, "https://*.example/callback");
  await userEvent.click(screen.getByRole("button", { name: "Save redirect URIs" }));
  await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("Wildcards are not allowed."));
  expect(redirects).toHaveValue("https://*.example/callback");
  reject = false;
  await userEvent.clear(redirects);
  await userEvent.type(redirects, "https://valid.example/callback");
  await userEvent.click(screen.getByRole("button", { name: "Save redirect URIs" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  expect(patches).toHaveBeenCalledTimes(2);
});

it("hides redirect editing for SAML and users without organization administration", async () => {
  vi.stubGlobal("fetch", async () => Response.json({ applications: [{ ...application, type: "saml" }] }));
  mount();
  await screen.findByText("Portal");
  expect(screen.queryByRole("button", { name: "Edit redirect URIs" })).not.toBeInTheDocument();
});

it("does not allow a project owner to edit redirect registrations", async () => {
  signIn(["PROJECT_OWNER"]);
  vi.stubGlobal("fetch", async () => Response.json({ applications: [application] }));
  mount();
  await screen.findByText("Portal");
  expect(screen.queryByRole("button", { name: "Edit redirect URIs" })).not.toBeInTheDocument();
});

it("discards an unsaved redirect draft when navigating to another project", async () => {
  vi.stubGlobal("fetch", async () => Response.json({ applications: [application] }));
  mount();
  await userEvent.click(await screen.findByRole("button", { name: "Edit redirect URIs" }));
  await userEvent.type(screen.getByLabelText("Redirect URIs"), "/unsaved");
  await userEvent.click(screen.getByRole("link", { name: "Other project" }));
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  await userEvent.click(await screen.findByRole("button", { name: "Edit redirect URIs" }));
  expect(screen.getByLabelText("Redirect URIs")).toHaveValue(application.redirect_uris[0]);
});
