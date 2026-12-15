import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { InstanceOrganizationsPage } from "./InstanceOrganizationsPage";
import { clearToken } from "../lib/auth/tokens";
import { renderScreen, signIn, stubApi } from "../test/harness";

const org = { id: "org-1", name: "Acme", status: "active" };
const unavailable = { status: 503, body: { error: { code: "UNAVAILABLE" } } };

beforeEach(() => {
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn(["INSTANCE_OWNER"]);
});

afterEach(() => {
  clearToken();
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
});

it("shows loading until an empty organization list arrives", async () => {
  stubApi(() => ({ status: 200, body: { organizations: [] } }));
  renderScreen(<InstanceOrganizationsPage />);
  expect(screen.getByText("Loading organizations")).toBeInTheDocument();
  expect(await screen.findByRole("heading", { name: "No organizations yet" })).toBeInTheDocument();
  expect(screen.queryByText("Loading organizations")).not.toBeInTheDocument();
  expect(screen.queryByRole("table")).not.toBeInTheDocument();
});

it("retries a failed list request on demand", async () => {
  let reads = 0;
  stubApi(() => ++reads === 1 ? unavailable : { status: 200, body: { organizations: [org] } });
  renderScreen(<InstanceOrganizationsPage />);
  await userEvent.click(await screen.findByRole("button", { name: "Try again" }));
  expect(await screen.findByRole("cell", { name: "Acme" })).toBeInTheDocument();
  expect(reads).toBe(2);
});

it.each([403, 503])("handles a %i refresh after creation without repeating the write", async (status) => {
  const methods: string[] = [];
  stubApi((_, { method }) => {
    methods.push(method);
    if (method === "POST") return { status: 201, body: { ...org, id: "org-2", name: "Beta" } };
    if (methods.length === 1) return { status: 200, body: { organizations: [org] } };
    return status === 403 ? { status, body: { error: { code: "PERMISSION_DENIED" } } } : unavailable;
  });
  renderScreen(<InstanceOrganizationsPage />);
  await screen.findByText("Acme");
  await userEvent.click(await openCreate());
  const alert = await screen.findByRole("alert");
  if (status === 403) {
    expect(alert).toHaveTextContent(/do not have access/);
    expect(screen.queryByText("Acme")).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Try again" })).not.toBeInTheDocument();
  } else {
    expect(alert).toHaveTextContent(/last-known data/);
    expect(screen.getByText("Acme")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Try again" })).toBeEnabled();
  }
  expect(methods).toEqual(["GET", "POST", "GET"]);
});

async function openCreate() {
  await userEvent.click(screen.getByRole("button", { name: "Create organization" }));
  const form = within(screen.getByRole("region", { name: "Create organization" }));
  await userEvent.type(form.getByLabelText("Organization name"), " Beta ");
  return form.getByRole("button", { name: "Create organization" });
}

it("submits one trimmed organization on a double click and refreshes the list", async () => {
  const bodies: unknown[] = [];
  const created = { ...org, id: "org-2", name: "Beta" };
  let finish!: (response: Response) => void;
  const pending = new Promise<Response>((resolve) => { finish = resolve; });
  vi.stubGlobal("fetch", async (request: Request) => {
    if (request.method === "POST") {
      bodies.push(await request.json());
      return pending;
    }
    return Response.json({ organizations: bodies.length ? [created] : [] });
  });
  renderScreen(<InstanceOrganizationsPage />);
  const submit = await openCreate();
  await userEvent.dblClick(submit);
  await waitFor(() => expect(submit).toBeDisabled());
  finish(Response.json(created, { status: 201 }));
  expect(await screen.findByRole("cell", { name: "Beta" })).toBeInTheDocument();
  expect(bodies).toEqual([{ name: "Beta" }]);
});
