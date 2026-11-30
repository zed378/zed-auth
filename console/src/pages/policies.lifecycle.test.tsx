import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, expect, it, vi } from "vitest";

import { PoliciesPage } from "./PoliciesPage";
import { AuthProvider } from "../lib/auth/AuthProvider";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { OrgProvider } from "../lib/org/OrgProvider";
import { signIn } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: () => Promise.reject(new AuthError("login_required", null)) };
});

beforeEach(() => {
  clearToken(); sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn(["ORG_OWNER"]);
});

it("retains unchanged server field errors on blur, clears corrected errors on blur, and permits retry", async () => {
  const settings = {
    password_policy: { min_length: 16, require_uppercase: false },
    session_lifetime_hours: 24,
    allowed_login_methods: ["password"],
  };
  let reject = true;
  const writes = vi.fn(() => reject
    ? Response.json({ error: { code: "VALIDATION_ERROR", details: [
      { field: "settings.password_policy.min_length", issue: "Minimum was refused." },
      { field: "settings.password_policy.require_uppercase", issue: "Upper-case rule was refused." },
      { field: "settings.allowed_login_methods", issue: "Sign-in combination was refused." },
    ] } }, { status: 400 })
    : Response.json({}));
  vi.stubGlobal("fetch", async (request: Request) => {
    if (request.method === "PATCH") return writes();
    if (request.url.endsWith("/mfa-impact")) return Response.json({ members: 0, without_factor: 0, mfa_required: false });
    return Response.json({ id: "org-1", name: "Acme", settings });
  });
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  render(<QueryClientProvider client={client}><MemoryRouter><AuthProvider><OrgProvider>
    <PoliciesPage />
  </OrgProvider></AuthProvider></MemoryRouter></QueryClientProvider>);
  const minimum = await screen.findByLabelText("Minimum length");
  const uppercase = screen.getByLabelText("Require an upper-case letter");
  const password = screen.getByRole("checkbox", { name: "password" });
  await userEvent.clear(minimum); await userEvent.type(minimum, "18");
  await userEvent.click(screen.getByRole("button", { name: "Save policies" }));
  await waitFor(() => expect(minimum).toHaveAccessibleDescription("Minimum was refused."));
  for (const field of [minimum, uppercase, password]) {
    fireEvent.blur(field);
    expect(field).toHaveAttribute("aria-invalid", "true");
  }
  expect(writes).toHaveBeenCalledTimes(1);
  await userEvent.clear(minimum); await userEvent.type(minimum, "20");
  expect(minimum).toHaveAccessibleDescription("Minimum was refused.");
  fireEvent.blur(minimum);
  expect(minimum).not.toHaveAttribute("aria-invalid");
  await userEvent.click(uppercase);
  expect(uppercase).toHaveAccessibleDescription("Upper-case rule was refused.");
  fireEvent.blur(uppercase);
  expect(uppercase).not.toHaveAttribute("aria-invalid");
  expect(password).toHaveAccessibleDescription("Sign-in combination was refused.");
  reject = false;
  await userEvent.click(screen.getByRole("button", { name: "Save policies" }));
  await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("Saved."));
  expect(password).not.toHaveAttribute("aria-invalid");
  expect(writes).toHaveBeenCalledTimes(2);
});
