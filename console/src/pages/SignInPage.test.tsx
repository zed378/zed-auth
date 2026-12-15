import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";

import { SignInPage } from "./SignInPage";
import { beginLogin } from "../lib/auth/oidc";
import { renderScreen } from "../test/harness";

vi.mock("../lib/auth/oidc", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../lib/auth/oidc")>();
  return {
    ...actual,
    renewSilently: async () => { throw new actual.AuthError("login_required", null); },
    beginLogin: vi.fn(() => new Promise<string>(() => {})),
  };
});

afterEach(() => {
  history.replaceState(null, "", "/");
  vi.unstubAllEnvs();
});

it("starts hosted login once with the full destination", async () => {
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  const destination = "/projects/42?tab=roles#members";
  history.replaceState(null, "", destination);
  renderScreen(<SignInPage />, destination);
  expect(beginLogin).not.toHaveBeenCalled();
  await userEvent.dblClick(screen.getByRole("button", { name: "Continue to sign in" }));
  expect(beginLogin).toHaveBeenCalledOnce();
  expect(vi.mocked(beginLogin).mock.calls[0][1]).toBe(destination);
  expect(screen.getByRole("button", { name: /Taking you there/ })).toBeDisabled();
});
