import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";

import { ProjectGrantsPage } from "./ProjectGrantsPage";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { renderScreen, signIn } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: () => Promise.reject(new AuthError("login_required", null)) };
});

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
});

it("retries failed role loading inside a retained grant draft without refetching other resources", async () => {
  let roleReads = 0;
  let finish!: (response: Response) => void;
  const requests: Request[] = [];
  vi.stubGlobal("fetch", async (request: Request) => {
    requests.push(request);
    if (request.url.includes("/roles")) {
      roleReads += 1;
      if (roleReads === 1) return Response.json({ error: { code: "SERVER_ERROR" } }, { status: 500 });
      return new Promise<Response>((resolve) => { finish = resolve; });
    }
    if (request.url.includes("/grants")) return Response.json({ grants: [] });
    return Response.json({ projects: [{ id: "p1", name: "First" }] });
  });
  renderScreen(<ProjectGrantsPage />, "/projects/p1/grants", "/projects/:projectId/grants");
  const user = userEvent.setup();
  await user.click(await screen.findByRole("button", { name: "Create grant" }));
  await screen.findByText(/roles could not be loaded/);
  const partner = "3f2b8c1e-5d4a-4f7b-9c2e-1a6d8e0b7c45";
  await user.type(screen.getByLabelText("Organization ID"), partner);
  const before = requests.length;
  await user.click(screen.getByRole("button", { name: "Retry loading roles" }));
  await waitFor(() => expect(roleReads).toBe(2));
  expect(requests.slice(before).map((request) => new URL(request.url).pathname)).toEqual([
    "/v1/organizations/org-1/projects/p1/roles",
  ]);
  expect(screen.queryByRole("button", { name: "Retry loading roles" })).not.toBeInTheDocument();
  expect(screen.getByLabelText("Organization ID")).toHaveValue(partner);
  expect(screen.getByRole("dialog", { name: "Create a Project Grant" })).toBeInTheDocument();
  expect(screen.getByText(/Loading this project's roles/)).toBeInTheDocument();

  await act(async () => { finish(Response.json({ roles: [{ key: "cashier", display_name: "Cashier" }] })); });
  await user.click(await screen.findByLabelText(/cashier/));
  expect(screen.queryByRole("button", { name: "Retry loading roles" })).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Review" }));
  expect(screen.getByRole("dialog", { name: "Confirm the grant" })).toBeInTheDocument();
  expect(within(screen.getByRole("dialog")).getByText(partner)).toBeInTheDocument();
  expect(requests.every((request) => request.method === "GET")).toBe(true);
});
