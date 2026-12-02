import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { UserDetailPage } from "./UserDetailPage";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { renderScreen, signIn } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: () => Promise.reject(new AuthError("login_required", null)) };
});

const original = {
  id: "member-1",
  email: "member@example.test",
  username: "member",
  display_name: "Member",
  status: "active",
  email_verified: true,
  created_at: "2026-09-10T00:00:00Z",
};
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), {
  status,
  headers: { "Content-Type": "application/json" },
});

let profile: typeof original;
let updates: unknown[];
let rejectUpdate: boolean;

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
  profile = { ...original };
  updates = [];
  rejectUpdate = false;
  vi.stubGlobal("fetch", async (input: RequestInfo | URL, init?: RequestInit) => {
    const request = input instanceof Request ? input : new Request(input, init);
    if (request.method === "PATCH") {
      const body: unknown = await request.clone().json();
      updates.push(body);
      if (rejectUpdate) {
        return json({ error: {
          code: "VALIDATION_ERROR",
          message: "Profile is invalid.",
          details: [{ field: "display_name", issue: "That display name is unavailable." }],
        } }, 400);
      }
      profile = { ...profile, ...(body as Partial<typeof original>) };
    }
    return json(profile);
  });
});

function mount() {
  renderScreen(<UserDetailPage />, "/users/member-1", "/users/:userId");
}

describe("user profile editing", () => {
  it("keeps a draft local until explicit Save and reflects the saved API result", async () => {
    const user = userEvent.setup();
    mount();
    await screen.findByRole("heading", { name: "Member" });

    await user.click(screen.getByRole("button", { name: "Edit profile" }));
    const displayName = screen.getByRole("textbox", { name: "Display name" });
    await user.clear(displayName);
    await user.type(displayName, "  Ada Lovelace  ");
    expect(updates).toHaveLength(0);
    expect(screen.getByRole("heading", { name: "Member" })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Save profile" }));
    expect(await screen.findByRole("status")).toHaveTextContent("Profile saved.");
    expect(updates).toEqual([{
      email: "member@example.test",
      username: "member",
      display_name: "Ada Lovelace",
    }]);
    expect(screen.getByRole("heading", { name: "Ada Lovelace" })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Edit profile" }));
    expect(screen.getByRole("textbox", { name: "Display name" })).toHaveValue("Ada Lovelace");
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    await waitFor(() => expect(screen.getByRole("button", { name: "Edit profile" })).toHaveFocus());
  });

  it("maps a server field rejection, focuses it, and retains the submitted value", async () => {
    const user = userEvent.setup();
    rejectUpdate = true;
    mount();
    await screen.findByRole("heading", { name: "Member" });
    await user.click(screen.getByRole("button", { name: "Edit profile" }));
    const displayName = screen.getByRole("textbox", { name: "Display name" });
    await user.clear(displayName);
    await user.type(displayName, "Taken name");
    await user.click(screen.getByRole("button", { name: "Save profile" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("That display name is unavailable.");
    await waitFor(() => expect(displayName).toHaveFocus());
    expect(displayName).toHaveValue("Taken name");
    expect(updates).toHaveLength(1);
  });
});
