import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { GrantedProjectsPage } from "./GrantedProjectsPage";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { renderScreen, signIn } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return { ...actual, renewSilently: () => Promise.reject(new AuthError("login_required", null)) };
});

const grant = {
  id: "g1", project_id: "p1", project_name: "Till", granting_org_id: "vendor",
  granting_org_name: "Acme Vendor", granted_role_keys: ["cashier", "manager"], holder_count: 0,
  status: "active", created_at: "2026-09-10T00:00:00Z", revoked_at: null,
};
const member = { id: "u1", email: "person@bravo.test", display_name: "Person", status: "active" };
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), {
  status, headers: { "Content-Type": "application/json" },
});

function stub(write: (request: Request) => Promise<Response>) {
  vi.stubGlobal("fetch", async (request: Request) => {
    if (request.method === "POST") return write(request);
    if (request.url.includes("/user-grants")) return json({ grants: [] });
    if (request.url.includes("/project-grants")) return json({ grants: [grant] });
    return json({ users: [member] });
  });
}

async function open() {
  renderScreen(<GrantedProjectsPage />, "/granted-projects");
  await userEvent.click(await screen.findByRole("button", { name: "Assign roles" }));
  const dialog = await screen.findByRole("dialog");
  await within(dialog).findByLabelText("Person");
  return { dialog, panel: within(dialog), user: userEvent.setup() };
}

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
});

describe("delegated assignment form", () => {
  it("validates on blur and native submit, announces errors and focuses the first invalid field", async () => {
    const write = vi.fn();
    stub(write);
    const { dialog, panel, user } = await open();
    const person = panel.getByLabelText("Person");
    await user.click(person);
    expect(person).not.toHaveAttribute("aria-invalid", "true");
    await user.tab();
    expect(person).toHaveAccessibleDescription("Choose a person.");
    fireEvent.submit(dialog.querySelector("form")!);
    await waitFor(() => expect(person).toHaveFocus());
    expect(panel.getByRole("status")).toHaveTextContent("Check 2 fields: Person, Roles.");
    await user.selectOptions(person, "u1");
    fireEvent.submit(dialog.querySelector("form")!);
    await waitFor(() => expect(panel.getByRole("checkbox", { name: /cashier/ })).toHaveFocus());
    expect(panel.getByRole("group", { name: /Roles Acme Vendor has shared/ })).toHaveAccessibleDescription("Select at least one role.");
    expect(write).not.toHaveBeenCalled();
  });

  it("maps API errors to both fields and retains the selected person and roles for retry", async () => {
    const bodies: unknown[] = [];
    let reject = true;
    stub(async (request) => {
      bodies.push(await request.json());
      return reject ? json({ error: { code: "VALIDATION_ERROR", message: "Review assignment", details: [
        { field: "user_id", issue: "This person cannot receive this grant." },
        { field: "role_keys", issue: "Review the shared roles." },
      ] } }, 400) : json({}, 201);
    });
    const { panel, user } = await open();
    const person = panel.getByLabelText("Person");
    await user.selectOptions(person, "u1");
    await user.click(panel.getByRole("checkbox", { name: /cashier/ }));
    await user.click(panel.getByRole("checkbox", { name: /manager/ }));
    await user.click(panel.getByRole("button", { name: "Assign roles" }));
    await waitFor(() => expect(person).toHaveAccessibleDescription("This person cannot receive this grant."));
    expect(person).toHaveFocus();
    expect(person).toHaveValue("u1");
    expect(panel.getByRole("checkbox", { name: /cashier/ })).toBeChecked();
    expect(panel.getByRole("group", { name: /Roles Acme Vendor has shared/ })).toHaveAccessibleDescription("Review the shared roles.");
    reject = false;
    await user.click(panel.getByRole("button", { name: "Assign roles" }));
    await waitFor(() => expect(person).toHaveValue(""));
    expect(panel.getByRole("checkbox", { name: /cashier/ })).not.toBeChecked();
    expect(bodies).toEqual(Array(2).fill({ user_id: "u1", role_keys: ["cashier", "manager"] }));
  });

  it("retains entries after network failure and prevents duplicate writes or dismissal while saving", async () => {
    let finish: (() => void) | undefined;
    const write = vi.fn(() => new Promise<Response>((_resolve, reject) => {
      finish = () => reject(new TypeError("Failed to fetch"));
    }));
    stub(write);
    const { dialog, panel, user } = await open();
    const person = panel.getByLabelText("Person");
    await user.selectOptions(person, "u1");
    await user.click(panel.getByRole("checkbox", { name: /cashier/ }));
    await user.click(panel.getByRole("button", { name: "Assign roles" }));
    expect(person).toBeDisabled();
    expect(panel.getByRole("checkbox", { name: /cashier/ })).toBeDisabled();
    await user.click(panel.getByRole("button", { name: "Close panel" }));
    expect(dialog).toBeInTheDocument();
    fireEvent.submit(dialog.querySelector("form")!);
    expect(write).toHaveBeenCalledTimes(1);
    await act(async () => { finish?.(); });
    expect(panel.getByRole("status")).toHaveTextContent("Your entries are retained. Try again.");
    expect(person).toHaveValue("u1");
    expect(panel.getByRole("checkbox", { name: /cashier/ })).toBeChecked();
  });
});
