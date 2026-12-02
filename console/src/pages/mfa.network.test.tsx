import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { MfaTab } from "./MfaTab";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { renderScreen, signIn } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: () => Promise.reject(new AuthError("login_required", null)) };
});

const factor = { id: "f1", type: "totp", label: "Phone", created_at: "2026-09-10T00:00:00Z", last_used_at: null };
const mfa = { factors: [factor], recovery_codes_remaining: 7, mfa_required: false, available_types: ["totp"] };
const json = (body: unknown) => new Response(JSON.stringify(body), {
  status: 200, headers: { "Content-Type": "application/json" },
});

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
});

describe("MFA network recovery", () => {
  it("explains an administrator reset connection failure and retries the same member", async () => {
    let offline = true;
    const changes: string[] = [];
    vi.stubGlobal("fetch", async (request: Request) => {
      if (request.method === "POST") {
        changes.push(request.url);
        if (offline) throw new TypeError("Private transport failure");
        return json({ factors_removed: 1, recovery_codes_removed: 7 });
      }
      return json(mfa);
    });
    renderScreen(<MfaTab orgId="org-1" userId="member-1" />);
    await userEvent.click(await screen.findByRole("button", { name: "Reset multi-factor" }));
    const dialog = screen.getByRole("dialog");
    await userEvent.click(within(dialog).getByRole("button", { name: "Reset" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Could not reach the service. Check your connection and try the reset again.");
    expect(screen.queryByText(/Private transport failure/)).not.toBeInTheDocument();
    expect(screen.getByText("Phone")).toBeInTheDocument();
    expect(screen.getByRole("dialog")).toBe(dialog);
    offline = false;
    await userEvent.click(within(dialog).getByRole("button", { name: "Reset" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    expect(changes).toHaveLength(2);
    expect(changes.every((url) => url.endsWith("/organizations/org-1/users/member-1/mfa-reset"))).toBe(true);
  });

  it.each([true, false])("identifies a connection failure and retries the same MFA read (self=%s)", async (self) => {
    const requests: string[] = [];
    let offline = true;
    vi.stubGlobal("fetch", async (request: Request) => {
      requests.push(request.url);
      if (offline) throw new TypeError("Private transport failure");
      return json(mfa);
    });
    renderScreen(<MfaTab orgId="org-1" userId={self ? "admin-1" : "member-1"} />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Could not reach the service");
    expect(screen.queryByText("Private transport failure")).not.toBeInTheDocument();
    offline = false;
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByText("Phone")).toBeInTheDocument();
    expect(requests).toHaveLength(2);
    expect(requests.every((url) => url.endsWith(self ? "/v1/me/mfa" : "/users/member-1/mfa"))).toBe(true);
  });

  it.each(["remove", "replace"] as const)("announces a failed %s without claiming success and permits a retry", async (action) => {
    let offline = true;
    let changes = 0;
    vi.stubGlobal("fetch", async (request: Request) => {
      if (request.method !== "GET") {
        changes++;
        if (offline) throw new TypeError("Private transport failure");
        return action === "remove" ? new Response(null, { status: 204 }) : json({ codes: ["safe-code"] });
      }
      return json(mfa);
    });
    renderScreen(<MfaTab orgId="org-1" userId="admin-1" />);
    const open = async () => {
      await userEvent.click(await screen.findByRole("button", {
        name: action === "remove" ? /Remove authenticator app/ : "Replace recovery codes",
      }));
      await userEvent.click(within(screen.getByRole("dialog")).getByRole("button", {
        name: action === "remove" ? "Remove" : "Replace",
      }));
    };
    await open();
    expect(await screen.findByRole("alert")).toHaveTextContent("Could not reach the service. Check your connection and try again.");
    expect(screen.queryByText("Private transport failure")).not.toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(screen.getByText("Phone")).toBeInTheDocument();
    expect(screen.queryByText("safe-code")).not.toBeInTheDocument();
    offline = false;
    await open();
    if (action === "replace") expect(await screen.findByText("safe-code")).toBeInTheDocument();
    else await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    expect(changes).toBe(2);
  });
});
