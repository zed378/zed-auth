import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";
import { ProjectsPage } from "./ProjectsPage";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { renderScreen, signIn, stubApi } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: () => Promise.reject(new AuthError("login_required", null)) };
});

const project = { id: "p1", name: "Inventory", created_at: "2026-11-30T00:00:00Z" };
beforeEach(() => {
  clearToken(); sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn(["ORG_OWNER"]);
});

it("confirms deletion, displays every blocking resource and offers actionable links", async () => {
  const deletes = vi.fn();
  stubApi((_url, { method }) => {
    if (method === "DELETE") {
      deletes();
      return { status: 409, body: { error: { code: "CONFLICT", message: "This project still has resources in it. Delete or move them first.", details: [
        { field: "applications", issue: "2 still belong to this project" },
        { field: "roles", issue: "1 still belong to this project" },
      ] } } };
    }
    return { status: 200, body: { projects: [project] } };
  });
  renderScreen(<ProjectsPage />, "/projects");
  const user = userEvent.setup();
  await user.click(await screen.findByLabelText("Actions for Inventory", { selector: "summary" }));
  await user.click(screen.getByRole("button", { name: "Delete project" }));
  const dialog = screen.getByRole("dialog", { name: "Delete Inventory?" });
  expect(deletes).not.toHaveBeenCalled();
  expect(dialog).toHaveTextContent("Applications and roles must be removed first");
  await user.click(within(dialog).getByRole("button", { name: "Delete project" }));
  const alert = await within(dialog).findByRole("alert");
  expect(alert).toHaveTextContent("Applications: 2 still belong to this project");
  expect(alert).toHaveTextContent("Roles: 1 still belong to this project");
  expect(within(alert).getByRole("link", { name: "Review applications" })).toHaveAttribute("href", "/projects/p1");
  expect(within(alert).getByRole("link", { name: "Review roles" })).toHaveAttribute("href", "/projects/p1/roles");
  expect(deletes).toHaveBeenCalledTimes(1);
  expect(screen.getByRole("link", { name: "Inventory" })).toBeInTheDocument();
});

it("removes an empty project only after confirmation and refreshes the list", async () => {
  let deleted = false;
  stubApi((url, { method }) => {
    if (method === "DELETE") { expect(url).toContain("/v1/organizations/org-1/projects/p1"); deleted = true; return { status: 204, body: null }; }
    return { status: 200, body: { projects: deleted ? [] : [project] } };
  });
  renderScreen(<ProjectsPage />, "/projects");
  const user = userEvent.setup();
  await user.click(await screen.findByLabelText("Actions for Inventory", { selector: "summary" }));
  await user.click(screen.getByRole("button", { name: "Delete project" }));
  await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Delete project" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  expect(await screen.findByText("No projects yet")).toBeInTheDocument();
});

it("does not expose deletion to organization administrators", async () => {
  signIn(["ORG_ADMIN"]);
  stubApi(() => ({ status: 200, body: { projects: [project] } }));
  renderScreen(<ProjectsPage />, "/projects");
  await screen.findByRole("link", { name: "Inventory" });
  expect(screen.queryByLabelText("Actions for Inventory", { selector: "summary" })).not.toBeInTheDocument();
});
