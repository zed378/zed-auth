import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";

import { MfaTab } from "./MfaTab";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { renderScreen, signIn } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: () => Promise.reject(new AuthError("login_required", null)) };
});

const setupKey = "JBSWY3DPEHPK3PXP";
const mfa = { factors: [], recovery_codes_remaining: 0, mfa_required: false, available_types: ["totp"] };
const enrollment = {
  factor_id: "11111111-1111-1111-1111-111111111111", secret: setupKey,
  provisioning_uri: "otpauth://totp/test", digits: 6, period: 30,
  qr: { size: 21, rows: Array.from({ length: 21 }, () => "1".repeat(21)) },
};

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  localStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
});

function stubConfirm(handler: (request: Request) => Promise<Response>) {
  let calls = 0;
  vi.stubGlobal("fetch", async (input: Request) => {
    if (input.url.endsWith("/confirm")) { calls++; return handler(input); }
    return json(input.method === "POST" ? enrollment : mfa, input.method === "POST" ? 201 : 200);
  });
  return () => calls;
}

function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

async function openForm() {
  const rendered = renderScreen(<MfaTab orgId="org-1" userId="admin-1" />);
  await userEvent.click(await screen.findByRole("button", { name: "Add authenticator app" }));
  const dialog = screen.getByRole("dialog", { name: "Add an authenticator app" });
  const field = await within(dialog).findByLabelText(/6-digit code/);
  return { ...rendered, dialog, field, confirm: within(dialog).getByRole("button", { name: "Confirm" }) };
}

it("validates on blur and submit, announces a summary and focuses the code without a request", async () => {
  const calls = stubConfirm(async () => json({}));
  const { field, dialog, confirm } = await openForm();
  await userEvent.type(field, "12");
  expect(field).toHaveAttribute("aria-invalid", "false");
  fireEvent.blur(field);
  expect(await within(dialog).findByText("Enter the 6-digit code from your authenticator app.")).toBeInTheDocument();
  await userEvent.click(confirm);
  expect(within(dialog).getByRole("status")).toHaveTextContent("Check 1 field: Authenticator code.");
  await waitFor(() => expect(field).toHaveFocus());
  expect(calls()).toBe(0);
}, 10000);

it("maps API field errors, preserves the code and submits updated DOM values on Enter", async () => {
  const submitted: unknown[] = [];
  const calls = stubConfirm(async (request) => {
    submitted.push(await request.json());
    return json({ error: { code: "VALIDATION_ERROR", message: "Invalid code", details: [
      { field: "code", issue: "Use the current code shown by your app." },
    ] } }, 400);
  });
  const { field, dialog } = await openForm();
  await userEvent.type(field, "123456{Enter}");
  expect(await within(dialog).findByText("Use the current code shown by your app.")).toBeInTheDocument();
  await waitFor(() => expect(field).toHaveFocus());
  expect(field).toHaveValue("123456");
  expect(within(dialog).getByRole("status")).toHaveTextContent("Check 1 field: Authenticator code.");
  // Browser autofill does not necessarily emit change events.
  (field as HTMLInputElement).value = "654321";
  fireEvent.submit(field.closest("form")!);
  await waitFor(() => expect(calls()).toBe(2));
  expect(submitted).toEqual([{ code: "123456" }, { code: "654321" }]);
});

it("retains the code after network failure and forgets it when the dialog closes", async () => {
  stubConfirm(async () => { throw new TypeError("offline"); });
  const { field, dialog, confirm } = await openForm();
  await userEvent.type(field, "123456");
  await userEvent.click(confirm);
  expect(await within(dialog).findByText("The code could not be confirmed. Your entry is retained. Try again.")).toBeInTheDocument();
  expect(field).toHaveValue("123456");
  const stored = JSON.stringify({ session: { ...sessionStorage }, local: { ...localStorage } });
  expect(stored).not.toContain("123456");
  expect(stored).not.toContain(setupKey);
  await userEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Add authenticator app" }));
  expect(await screen.findByLabelText(/6-digit code/)).toHaveValue("");
});

it("locks input and dismissal during confirmation and prevents duplicate requests", async () => {
  let finish!: (response: Response) => void;
  const calls = stubConfirm(() => new Promise((resolve) => { finish = resolve; }));
  const { field, dialog, confirm } = await openForm();
  await userEvent.type(field, "123456");
  await userEvent.click(confirm);
  await waitFor(() => expect(calls()).toBe(1));
  expect(field).toBeDisabled();
  expect(confirm).toBeDisabled();
  expect(within(dialog).getByRole("button", { name: "Cancel" })).toBeDisabled();
  expect(within(dialog).queryByRole("button", { name: "Close dialog" })).not.toBeInTheDocument();
  fireEvent.submit(field.closest("form")!);
  await userEvent.keyboard("{Escape}");
  expect(dialog).toBeInTheDocument();
  expect(calls()).toBe(1);
  finish(json({ error: { code: "RATE_LIMITED", message: "limited" } }, 429));
  expect(await within(dialog).findByText("Too many attempts. Wait a few minutes and try again.")).toBeInTheDocument();
  expect(field).toBeEnabled();
});
