import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { RedirectUrisEditor } from "./RedirectUrisEditor";
import { clearToken } from "../lib/auth/tokens";
import { renderScreen, signIn } from "../test/harness";

const callback = "https://portal.example/callback";

beforeEach(() => {
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
});

afterEach(() => {
  clearToken();
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
});

function mount(uris = [callback], type = "web") {
  const onClose = vi.fn();
  renderScreen(<RedirectUrisEditor orgId="org-1" projectId="project-1" onClose={onClose}
    application={{ id: "app-1", name: "Portal", type, redirect_uris: uris }} />);
  return onClose;
}

const save = () => screen.getByRole("button", { name: "Save redirect URIs" });

it.each([
  ["web", ` ${callback}`, /whitespace/],
  ["web", `${callback}#part`, /Fragments/],
  ["web", "http://portal.example/cb", /loopback/],
  ["web", "https://169.254.1.1/cb", /Link-local/],
  ["web", "https://[fe80::1]/cb", /Link-local/],
  ["web", "com.example.app:/cb", /only supported for native/],
  ["native", "example:/cb", /reverse-DNS/],
] as const)("blocks %s redirect %s before PATCH", async (type, uri, reason) => {
  const fetch = vi.fn();
  vi.stubGlobal("fetch", fetch);
  mount([callback], type);
  const row = screen.getByLabelText("Redirect URI 1");
  fireEvent.change(row, { target: { value: uri } });
  expect(row).toHaveAccessibleDescription(reason);
  await userEvent.click(save());
  expect(screen.getByText("Correct the highlighted URIs before saving.")).toBeInTheDocument();
  expect(fetch).not.toHaveBeenCalled();
});

it("preserves loopback ports, query strings and a native custom scheme in the PATCH", async () => {
  const uris = ["http://localhost:8080/cb", "http://127.0.0.1:3000/cb?x=1", "http://[::1]/cb", "com.example.app:/cb"];
  const requests: Request[] = [];
  vi.stubGlobal("fetch", async (request: Request) => {
    requests.push(request);
    return Response.json({});
  });
  const close = mount(uris, "native");
  await userEvent.click(save());
  await waitFor(() => expect(close).toHaveBeenCalledOnce());
  expect(requests.map((request) => request.method)).toEqual(["PATCH"]);
  expect(await requests[0].json()).toEqual({ redirect_uris: uris, post_logout_redirect_uris: [] });
});

it("edits one duplicate independently and undoes its removal at the original position", async () => {
  const last = "https://last.example/cb";
  mount([callback, callback, last]);
  const row = (index: number) => screen.getByLabelText(`Redirect URI ${index}`);
  await userEvent.type(row(2), "?next=2");
  await userEvent.click(screen.getByRole("button", { name: "Remove Redirect URI 2" }));
  expect(row(2)).toHaveValue(last);
  await userEvent.click(screen.getByRole("button", { name: "Undo removal" }));
  expect(row(1)).toHaveValue(callback);
  expect(row(2)).toHaveValue(`${callback}?next=2`);
  expect(row(3)).toHaveValue(last);
});

it("locks the editor until the server responds and surfaces an unquoted rejection", async () => {
  let finish!: (response: Response) => void;
  const pending = new Promise<Response>((resolve) => { finish = resolve; });
  vi.stubGlobal("fetch", () => pending);
  const close = mount([callback, "https://gone.example/cb"]);
  await userEvent.click(screen.getByRole("button", { name: "Remove Redirect URI 2" }));
  const row = screen.getByLabelText("Redirect URI 1");
  await userEvent.type(row, "/new");
  const submit = save();
  await userEvent.click(submit);
  await waitFor(() => expect(submit).toBeDisabled());
  expect(row).toBeDisabled();
  expect(screen.getByRole("button", { name: "Undo removal" })).toBeDisabled();
  expect(screen.getByRole("button", { name: "Cancel" })).toBeDisabled();
  await userEvent.keyboard("{Escape}");
  const issue = "Registration limit reached.";
  finish(Response.json({ error: { details: [{ field: "application", issue }] } }, { status: 400 }));
  expect(await screen.findByText(issue)).toBeInTheDocument();
  expect(row).toHaveValue(`${callback}/new`);
  expect(row).toBeEnabled();
  expect(submit).toBeEnabled();
  expect(close).not.toHaveBeenCalled();
});
