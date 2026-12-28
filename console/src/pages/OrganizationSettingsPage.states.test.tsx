import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { OrganizationSettingsPage } from "./OrganizationSettingsPage";
import { clearToken } from "../lib/auth/tokens";
import { renderScreen, signIn, stubApi } from "../test/harness";

const org = { id: "org-1", name: "Acme", domain: null, status: "active", settings: {} };

beforeEach(() => {
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn(["ORG_OWNER"]);
});

afterEach(() => {
  clearToken();
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
});

async function editName() {
  renderScreen(<OrganizationSettingsPage />);
  await userEvent.type(await screen.findByLabelText("Organization name"), " Ltd");
  return screen.getByRole<HTMLButtonElement>("button", { name: "Save settings" });
}

it("keeps the saved profile through a failed refresh and retries only the read", async () => {
  const methods: string[] = [];
  stubApi((_, { method }) => {
    methods.push(method);
    if (method === "PATCH") return { status: 200, body: { ...org, name: "ACME Ltd" } };
    if (methods.length === 1) return { status: 200, body: org };
    if (methods.length === 3) return { status: 503, body: { error: { code: "UNAVAILABLE" } } };
    return { status: 200, body: { ...org, name: "Acme Holdings" } };
  });
  await userEvent.click(await editName());
  expect(await screen.findByText(/Showing last-known organization details/)).toBeInTheDocument();
  expect(screen.getByLabelText("Organization name")).toHaveValue("ACME Ltd");
  await userEvent.click(screen.getByRole("button", { name: "Try again" }));
  expect(await screen.findByDisplayValue("Acme Holdings")).toBeInTheDocument();
  expect(methods).toEqual(["GET", "PATCH", "GET", "GET"]);
});

it("ignores another form submission while the settings PATCH is pending", async () => {
  const writes: Request[] = [];
  let finish!: (response: Response) => void;
  const pending = new Promise<Response>((resolve) => { finish = resolve; });
  vi.stubGlobal("fetch", (request: Request) => {
    if (request.method === "GET") return Promise.resolve(Response.json(org));
    writes.push(request);
    return pending;
  });
  const save = await editName();
  await userEvent.click(save);
  await waitFor(() => expect(save).toBeDisabled());
  fireEvent.submit(save.form!);
  finish(Response.json({ ...org, name: "Acme Ltd" }));
  await screen.findByText("Settings saved.");
  expect(writes.map((request) => request.method)).toEqual(["PATCH"]);
  expect(await writes[0].json()).toEqual({ name: "Acme Ltd", domain: null });
});
