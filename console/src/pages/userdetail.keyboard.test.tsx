import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { UserDetailPage } from "./UserDetailPage";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { renderScreen, signIn, stubApi } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: () => Promise.reject(new AuthError("login_required", null)) };
});

let methods: string[];
beforeEach(() => {
  methods = [];
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
  stubApi((url, { method }) => {
    methods.push(method);
    const path = new URL(url).pathname;
    if (path.endsWith("/grants")) return { status: 200, body: { grants: [] } };
    if (path.endsWith("/projects")) return { status: 200, body: { projects: [] } };
    if (path.endsWith("/sessions")) return { status: 200, body: { sessions: [] } };
    if (path.endsWith("/mfa")) return { status: 200, body: { factors: [], recovery_codes_remaining: 0 } };
    return { status: 200, body: {
      id: "member-1", email: "member@example.test", display_name: "Member", status: "active",
      email_verified: true, created_at: "2026-09-10T00:00:00Z",
    } };
  });
});

afterEach(() => {
  expect(methods.length).toBeGreaterThan(0);
  expect(methods.every((method) => method === "GET")).toBe(true);
});

function expectSelected(name: string) {
  const selected = screen.getByRole("tab", { name });
  expect(selected).toHaveFocus();
  expect(selected).toHaveAttribute("aria-selected", "true");
  expect(selected).toHaveAttribute("tabindex", "0");
  for (const tab of screen.getAllByRole("tab")) {
    if (tab !== selected) {
      expect(tab).toHaveAttribute("aria-selected", "false");
      expect(tab).toHaveAttribute("tabindex", "-1");
    }
  }
  expect(screen.getByRole("tabpanel", { name })).toHaveAttribute("id", selected.getAttribute("aria-controls"));
}

describe("User detail keyboard tabs", () => {
  it("selects and focuses tabs with arrows, wraps at both ends and retains panel associations", async () => {
    const user = userEvent.setup();
    renderScreen(<UserDetailPage />, "/users/member-1", "/users/:userId");
    await screen.findByRole("heading", { name: "Member" }, { timeout: 5_000 });
    screen.getByRole("tab", { name: "Profile" }).focus();
    await user.keyboard("{ArrowRight}");
    expectSelected("Grants");
    await user.keyboard("{ArrowRight}");
    expectSelected("Sessions");
    await user.keyboard("{ArrowRight}");
    expectSelected("Multi-factor");
    await user.keyboard("{ArrowRight}");
    expectSelected("Profile");
    await user.keyboard("{ArrowLeft}");
    expectSelected("Multi-factor");
  });

  it("uses Home and End from a deep-linked tab and keeps ordinary Tab navigation available", async () => {
    const user = userEvent.setup();
    renderScreen(<UserDetailPage />, "/users/member-1?tab=sessions", "/users/:userId");
    await screen.findByRole("heading", { name: "Member" }, { timeout: 5_000 });
    screen.getByRole("tab", { name: "Sessions" }).focus();
    await user.keyboard("{End}");
    expectSelected("Multi-factor");
    await user.keyboard("{Home}");
    expectSelected("Profile");
    await user.tab();
    expect(screen.getByRole("button", { name: "Deactivate this user" })).toHaveFocus();
    await user.tab({ shift: true });
    expectSelected("Profile");
    await user.keyboard("{ArrowDown}");
    expectSelected("Profile");
  });
});
