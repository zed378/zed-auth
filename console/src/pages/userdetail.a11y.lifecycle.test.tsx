import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useLocation, useNavigate } from "react-router-dom";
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

function LocationProbe() {
  const { search } = useLocation();
  const navigate = useNavigate();
  return <><output aria-label="Location search">{search}</output><button onClick={() => navigate(-1)}>Go back</button></>;
}

describe("User detail tab URL and ARIA lifecycle", () => {
  it("keeps the selected tab in the URL and restores it through browser history", async () => {
    const user = userEvent.setup();
    renderScreen(<><UserDetailPage /><LocationProbe /></>, "/users/member-1?source=detail&tab=sessions", "/users/:userId");
    await screen.findByRole("heading", { name: "Member" });

    expect(screen.getByRole("tab", { name: "Sessions" })).toHaveAttribute("aria-selected", "true");
    await user.click(screen.getByRole("tab", { name: "Profile" }));
    expect(screen.getByLabelText("Location search")).toHaveTextContent("?source=detail&tab=profile");
    expect(screen.getByRole("tab", { name: "Profile" })).toHaveAttribute("aria-selected", "true");

    await user.click(screen.getByRole("button", { name: "Go back" }));
    expect(await screen.findByRole("tab", { name: "Sessions" })).toHaveAttribute("aria-selected", "true");
    expect(screen.getByLabelText("Location search")).toHaveTextContent("?source=detail&tab=sessions");
  });

  it("keeps every tab's controlled panel reference present while inactive panels stay hidden", async () => {
    renderScreen(<UserDetailPage />, "/users/member-1", "/users/:userId");
    await screen.findByRole("heading", { name: "Member" });

    for (const tab of screen.getAllByRole("tab")) {
      const panelId = tab.getAttribute("aria-controls");
      expect(panelId).toBeTruthy();
      const panel = document.getElementById(panelId!);
      expect(panel).toHaveAttribute("role", "tabpanel");
      expect(panel).toHaveAttribute("aria-labelledby", tab.id);
      expect(panel?.hidden).toBe(tab.getAttribute("aria-selected") !== "true");
    }
  });
});
