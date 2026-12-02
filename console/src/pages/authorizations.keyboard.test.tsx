import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";

import { AuthorizationsPage } from "./AuthorizationsPage";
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

it.each([200, 500])("keeps keyboard focus in access during a delayed %s grant response", async (status) => {
  const methods: string[] = [];
  let finish!: (response: Response) => void;
  vi.stubGlobal("fetch", (request: Request) => {
    methods.push(request.method);
    if (request.url.includes("/grants")) return new Promise<Response>((resolve) => { finish = resolve; });
    if (request.url.includes("/users")) return Promise.resolve(Response.json({ users: [
      { id: "u1", email: "budi@example.test", status: "active" },
    ] }));
    if (request.url.includes("/roles")) return Promise.resolve(Response.json({ roles: [] }));
    return Promise.resolve(Response.json({ projects: [{ id: "p1", name: "Till" }] }));
  });
  renderScreen(<AuthorizationsPage />, "/projects/p1/authorizations", "/projects/:projectId/authorizations");
  const search = await screen.findByRole("searchbox");
  await screen.findByRole("button", { name: /budi@example.test/ });
  search.focus();
  await userEvent.tab();
  expect(screen.getByRole("button", { name: /budi@example.test/ })).toHaveFocus();
  await userEvent.keyboard("{Enter}");
  const panel = await screen.findByRole("region", { name: "Access for budi@example.test" });
  expect(panel).toHaveFocus();
  expect(screen.getByText("Loading user access")).toBeInTheDocument();
  await waitFor(() => expect(finish).toBeTypeOf("function"));
  await act(async () => { finish(Response.json(status === 200 ? { grants: [] } : { error: { code: "SERVER_ERROR" } }, { status })); });
  expect(panel).toHaveFocus();
  if (status === 200) {
    await screen.findByRole("button", { name: "Find someone else" });
    await userEvent.tab();
    expect(screen.getByRole("link", { name: "Their full profile and every project" })).toHaveFocus();
    await userEvent.tab();
    expect(screen.getByRole("button", { name: "Find someone else" })).toHaveFocus();
    await userEvent.keyboard("{Enter}");
    expect(search).toHaveFocus();
    expect(screen.queryByRole("region", { name: "Access for budi@example.test" })).not.toBeInTheDocument();
  } else {
    await screen.findByRole("button", { name: "Try again" });
    await userEvent.tab();
    expect(screen.getByRole("button", { name: "Try again" })).toHaveFocus();
  }
  expect(methods.every((method) => method === "GET")).toBe(true);
});
