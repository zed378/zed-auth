import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";

import { InstanceOrganizationsPage } from "./InstanceOrganizationsPage";
import { clearToken } from "../lib/auth/tokens";
import { renderScreen, signIn } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: async () => { throw new Error("No session"); } };
});

const organization = {
  id: "org-1", name: "Acme Corp", domain: "acme.example", status: "active",
  settings: {}, created_at: "2026-09-01T00:00:00Z", updated_at: "2026-09-01T00:00:00Z",
};

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn(["INSTANCE_OWNER"]);
});

it("requires the exact organization name before sending a suspension", async () => {
  const statusBodies: unknown[] = [];
  vi.stubGlobal("fetch", async (input: RequestInfo | URL) => {
    const request = input instanceof Request ? input : new Request(input);
    if (request.method === "PATCH") {
      statusBodies.push(JSON.parse(await request.text()));
      return Response.json({ ...organization, status: "suspended" });
    }
    return Response.json({ organizations: [organization], page_info: {} });
  });
  renderScreen(<InstanceOrganizationsPage />);

  await screen.findByText("Acme Corp");
  await userEvent.click(screen.getByRole("button", { name: "Suspend" }));
  expect(within(screen.getByRole("dialog")).getByText(/blocks every user's login/i)).toBeInTheDocument();
  const suspendButton = screen.getByRole("button", { name: "Suspend organization" });
  expect(suspendButton).toBeDisabled();
  expect(statusBodies).toEqual([]);

  const confirmation = screen.getByLabelText("Type Acme Corp to confirm");
  await userEvent.type(confirmation, "Acme Corp ");
  expect(suspendButton).toBeDisabled();
  expect(statusBodies).toEqual([]);
  await userEvent.clear(confirmation);
  await userEvent.type(confirmation, "Acme Corp");
  await userEvent.click(suspendButton);

  await waitFor(() => expect(statusBodies).toEqual([{ status: "suspended" }]));
});

it("reactivates without a destructive confirmation", async () => {
  const statusBodies: unknown[] = [];
  vi.stubGlobal("fetch", async (input: RequestInfo | URL) => {
    const request = input instanceof Request ? input : new Request(input);
    if (request.method === "PATCH") {
      statusBodies.push(JSON.parse(await request.text()));
      return Response.json(organization);
    }
    return Response.json({ organizations: [{ ...organization, status: "suspended" }], page_info: {} });
  });
  renderScreen(<InstanceOrganizationsPage />);

  await userEvent.click(await screen.findByRole("button", { name: "Reactivate" }));

  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  await waitFor(() => expect(statusBodies).toEqual([{ status: "active" }]));
});
