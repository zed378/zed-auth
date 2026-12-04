import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { AccountPage } from "./AccountPage";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { expectNoAxeViolations } from "../test/axe";
import { renderScreen, signIn, stubApi } from "../test/harness";

/**
 * Personal account settings (P3-12).
 *
 * What these protect: the password rules are visible before anything is typed,
 * a refusal lands on the field it is about, linked sign-ins remain available,
 * and the screen is clean for
 * assistive technology.
 */

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return {
    ...actual,
    renewSilently: () => Promise.reject(new AuthError("login_required", null)),
  };
});

const me = {
  id: "11111111-1111-1111-1111-111111111111",
  email: "admin@example.test",
  display_name: "Admin",
  organization: { id: "22222222-2222-2222-2222-222222222222", name: "Acme" },
  password_policy: { min_length: 14, require_uppercase: true, max_age_days: 90, breach_checked: true },
  password_changed_at: null,
};

function api(onPassword?: () => { status: number; body: unknown }, policy = me.password_policy) {
  stubApi((url, init) => {
    if (url.endsWith("/v1/me/password") && init.method === "POST" && onPassword !== undefined) {
      return onPassword();
    }
    if (url.endsWith("/v1/me")) return { status: 200, body: { ...me, password_policy: policy } };
    if (url.endsWith("/v1/me/mfa")) {
      return {
        status: 200,
        body: { factors: [], recovery_codes_remaining: 0, mfa_required: false, available_types: ["totp"] },
      };
    }
    if (url.endsWith("/v1/me/identities")) {
      return {
        status: 200,
        body: { identities: [], available_providers: [], has_password: true },
      };
    }
    if (url.includes("/v1/me/sessions")) return { status: 200, body: { sessions: [] } };
    return { status: 404, body: { error: { code: "NOT_FOUND", message: "x" } } };
  });
}

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
});

describe("personal account settings", () => {
  it("shows the profile and the password rules before anything is typed", async () => {
    api();
    const { container } = renderScreen(<AccountPage />);

    expect(await screen.findByText("admin@example.test")).toBeInTheDocument();
    expect(screen.getByText("Acme")).toBeInTheDocument();
    expect(screen.getByText("At least 14 characters")).toBeInTheDocument();
    expect(screen.getByText("At least one uppercase letter")).toBeInTheDocument();
    expect(screen.getByText(/known data breach/)).toBeInTheDocument();
    expect(screen.getByText(/expire after 90 days/)).toBeInTheDocument();
    // The requirements describe the field that must meet them.
    expect(screen.getByLabelText("New password")).toHaveAttribute("aria-describedby", "password-requirements");
    await expectNoAxeViolations(container);
  });

  it("does not invent password requirements that the API did not return", async () => {
    api(undefined, { min_length: 8, require_uppercase: false, max_age_days: 0, breach_checked: false });
    renderScreen(<AccountPage />);
    expect(await screen.findByText("At least 8 characters")).toBeInTheDocument();
    expect(screen.queryByText(/uppercase letter|known data breach|expire after/)).not.toBeInTheDocument();
    expect(screen.getByLabelText("New password")).toHaveValue("");
  });

  it("keeps the submit action after the fields in an in-flow mobile footer", async () => {
    api();
    renderScreen(<AccountPage />);
    const confirm = await screen.findByLabelText("Confirm new password");
    const button = screen.getByRole("button", { name: "Change password" });
    expect(button.parentElement).toHaveClass("account-primary-actions");
    expect(confirm.compareDocumentPosition(button) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(button.closest(".account-settings")).toHaveClass("w-full", "min-w-0");
  });

  it("puts a refusal on the field it is about", async () => {
    api(() => ({
      status: 400,
      body: {
        error: {
          code: "VALIDATION_ERROR",
          message: "no",
          details: [{ field: "current_password", issue: "is not correct" }],
        },
      },
    }));
    renderScreen(<AccountPage />);

    await userEvent.type(await screen.findByLabelText("Current password"), "wrong");
    await userEvent.type(screen.getByLabelText("New password"), "A New Password 123");
    await userEvent.type(screen.getByLabelText("Confirm new password"), "A New Password 123");
    await userEvent.click(screen.getByRole("button", { name: "Change password" }));

    const current = screen.getByLabelText("Current password");
    expect(await screen.findByText("is not correct")).toBeInTheDocument();
    expect(current).toHaveAttribute("aria-invalid", "true");
    await waitFor(() => expect(current).toHaveFocus());
    expect(current).toHaveValue("wrong");
    expect(screen.getByLabelText("New password")).toHaveAttribute("aria-invalid", "false");
  });

  it("refuses to submit when the two new passwords differ", async () => {
    let posted = 0;
    api(() => {
      posted++;
      return { status: 204, body: null };
    });
    renderScreen(<AccountPage />);

    await userEvent.type(await screen.findByLabelText("Current password"), "current");
    await userEvent.type(screen.getByLabelText("New password"), "one thing");
    await userEvent.type(screen.getByLabelText("Confirm new password"), "another");

    expect(screen.queryByText("The two new passwords do not match.")).not.toBeInTheDocument();
    await userEvent.tab();
    expect(screen.getByText("The two new passwords do not match.")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Change password" }));
    await waitFor(() => expect(screen.getByLabelText("Confirm new password")).toHaveFocus());
    expect(posted).toBe(0);
  });

  it("validates untouched fields on submit and announces the first invalid field", async () => {
    const post = vi.fn(() => ({ status: 204, body: null }));
    api(post);
    renderScreen(<AccountPage />);
    const current = await screen.findByLabelText("Current password");
    await userEvent.click(screen.getByRole("button", { name: "Change password" }));
    await waitFor(() => expect(current).toHaveFocus());
    expect(screen.getByRole("status")).toHaveTextContent("Check 3 fields: Current password, New password, Confirm new password.");
    expect(post).not.toHaveBeenCalled();
  });

  it("reads autofilled passwords on submit without requiring change events", async () => {
    const post = vi.fn(() => ({ status: 204, body: null }));
    api(post);
    renderScreen(<AccountPage />);
    const current = await screen.findByLabelText("Current password") as HTMLInputElement;
    current.value = "autofilled current";
    (screen.getByLabelText("New password") as HTMLInputElement).value = "Autofilled New Password";
    (screen.getByLabelText("Confirm new password") as HTMLInputElement).value = "Autofilled New Password";
    fireEvent.submit(current.closest("form") as HTMLFormElement);
    await waitFor(() => expect(post).toHaveBeenCalledOnce());
    expect(await screen.findByText(/Your password is changed/)).toBeInTheDocument();
    expect(current).toHaveValue("");
    expect(screen.getByLabelText("New password")).toHaveValue("");
    expect(screen.getByLabelText("Confirm new password")).toHaveValue("");
  });

  it("retains passwords only in memory after a network failure and allows retry", async () => {
    let requests = 0;
    api(() => {
      requests++;
      if (requests === 1) throw new TypeError("offline");
      return { status: 204, body: null };
    });
    const { unmount } = renderScreen(<AccountPage />);
    const current = await screen.findByLabelText("Current password");
    await userEvent.type(current, "current secret");
    await userEvent.type(screen.getByLabelText("New password"), "New Secret Password");
    await userEvent.type(screen.getByLabelText("Confirm new password"), "New Secret Password");
    await userEvent.click(screen.getByRole("button", { name: "Change password" }));
    expect(await screen.findByText(/Changes could not be saved/)).toHaveTextContent("Try again.");
    expect(current).toHaveValue("current secret");
    expect(screen.getByLabelText("New password")).toHaveValue("New Secret Password");
    expect(screen.getByLabelText("Confirm new password")).toHaveValue("New Secret Password");
    expect(JSON.stringify(sessionStorage)).not.toContain("Secret Password");
    expect(JSON.stringify(localStorage)).not.toContain("Secret Password");
    await userEvent.click(screen.getByRole("button", { name: "Change password" }));
    expect(await screen.findByText(/Your password is changed/)).toBeInTheDocument();
    unmount();
    renderScreen(<AccountPage />);
    expect(await screen.findByLabelText("Current password")).toHaveValue("");
  });

  it("says the change happened and that other sessions were signed out", async () => {
    api(() => ({ status: 204, body: null }));
    renderScreen(<AccountPage />);

    await userEvent.type(await screen.findByLabelText("Current password"), "current");
    await userEvent.type(screen.getByLabelText("New password"), "A New Password 123");
    await userEvent.type(screen.getByLabelText("Confirm new password"), "A New Password 123");
    await userEvent.click(screen.getByRole("button", { name: "Change password" }));

    expect(await screen.findByRole("status", { name: "" })).toHaveTextContent(/signed out everywhere else/);
    expect(screen.getByLabelText("Current password")).toHaveValue("");
  });

  it("shows linked sign-ins honestly when no external providers are enabled", async () => {
    api();
    renderScreen(<AccountPage />);

    const section = screen.getByRole("region", { name: "Linked sign-ins" });
    expect(await screen.findByText("No linked sign-ins yet")).toBeInTheDocument();
    expect(section.querySelector("button, a")).toBeNull();
  });
});
