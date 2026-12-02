import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { OrganizationSettingsPage } from "./OrganizationSettingsPage";
import { AuthProvider } from "../lib/auth/AuthProvider";
import { AuthError } from "../lib/auth/oidc";
import { clearToken, storeToken } from "../lib/auth/tokens";
import { expectNoAxeViolations } from "../test/axe";
import { renderScreen, signIn, stubApi } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return {
    ...actual,
    renewSilently: () => Promise.reject(new AuthError("login_required", null)),
  };
});

const baseOrg = {
  id: "org-1",
  name: "Acme Corp",
  domain: "acme.example",
  status: "active" as const,
  settings: {
    password_policy: { min_length: 12, require_uppercase: true, max_age_days: 90 },
    mfa_required: false,
    session_lifetime_hours: 12,
    allowed_login_methods: ["password"],
  },
  created_at: "2026-09-01T00:00:00Z",
  updated_at: "2026-09-01T00:00:00Z",
};

function stubSettingsFetch(
  handler: (
    url: string,
    init: { method: string; body: unknown },
  ) => Promise<{ status: number; body: unknown }> | { status: number; body: unknown },
) {
  vi.stubGlobal("fetch", async (input: RequestInfo | URL) => {
    const url =
      typeof input === "string" ? input : input instanceof Request ? input.url : input.toString();
    const method = input instanceof Request ? input.method : "GET";
    let body: unknown = undefined;
    if (input instanceof Request && method !== "GET" && method !== "HEAD") {
      const raw = await input.clone().text();
      if (raw !== "") body = JSON.parse(raw);
    }
    const result = await handler(url, { method, body });
    return new Response(result.status === 204 ? null : JSON.stringify(result.body), {
      status: result.status,
      headers: { "Content-Type": "application/json" },
    });
  });
}

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn(["ORG_OWNER"]);
});

describe("loading, empty, error, and permission-denied states", () => {
  it("shows a loading skeleton while the organization is being read", () => {
    vi.stubGlobal("fetch", () => new Promise(() => {}));

    renderScreen(<OrganizationSettingsPage />);

    expect(screen.getByRole("heading", { name: "Organization settings" })).toBeInTheDocument();
    expect(screen.getByText("Loading organization settings")).toBeInTheDocument();
  });

  it("shows an explicit empty state when no active organization is selected", () => {
    clearToken();
    const payload = btoa(JSON.stringify({ sub: "owner-1", roles: ["ORG_OWNER"], exp: 2_000_000_000 }))
      .replace(/\+/g, "-")
      .replace(/\//g, "_")
      .replace(/=+$/, "");
    storeToken(`header.${payload}.signature`, 3600);

    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });
    render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={["/settings"]}>
          <AuthProvider>
            <Routes>
              <Route path="*" element={<OrganizationSettingsPage />} />
            </Routes>
          </AuthProvider>
        </MemoryRouter>
      </QueryClientProvider>,
    );

    expect(screen.getByRole("heading", { name: "No organization selected" })).toBeInTheDocument();
  });

  it("shows an empty domain state when the organization has no domain configured", async () => {
    stubApi(() => ({ status: 200, body: { ...baseOrg, domain: null } }));

    renderScreen(<OrganizationSettingsPage />);

    const domainInput = await screen.findByLabelText("Domain");
    expect(domainInput).toHaveValue("");
    expect(screen.getByText("Not configured")).toBeInTheDocument();
    expect(screen.getByText(/No domain is configured for this organization/i)).toBeInTheDocument();
  });

  it("retries a failed initial organization read without reloading the page", async () => {
    let calls = 0;
    stubApi(() => {
      calls++;
      if (calls === 1) {
        return { status: 500, body: { error: { code: "INTERNAL", message: "boom" } } };
      }
      return { status: 200, body: baseOrg };
    });

    renderScreen(<OrganizationSettingsPage />);

    expect(await screen.findByRole("alert")).toHaveTextContent(/could not be completed/i);
    await userEvent.click(screen.getByRole("button", { name: /try again/i }));

    expect(await screen.findByLabelText("Organization name")).toHaveValue("Acme Corp");
    expect(calls).toBe(2);
  });

  it("denies access without retry when the caller lacks ORG_OWNER or INSTANCE_OWNER", () => {
    signIn(["ORG_ADMIN"]);
    stubApi(() => ({ status: 200, body: baseOrg }));

    renderScreen(<OrganizationSettingsPage />);

    expect(screen.getByRole("alert")).toHaveTextContent(/do not have access/i);
    expect(screen.queryByRole("button", { name: /try again/i })).not.toBeInTheDocument();
    expect(screen.queryByLabelText("Organization name")).not.toBeInTheDocument();
  });

  it("renders permission-denied without retry when the API refuses the organization read", async () => {
    stubApi(() => ({
      status: 403,
      body: { error: { code: "PERMISSION_DENIED", message: "Forbidden" } },
    }));

    renderScreen(<OrganizationSettingsPage />);

    expect(await screen.findByRole("alert")).toHaveTextContent(/do not have access/i);
    expect(screen.queryByRole("button", { name: /try again/i })).not.toBeInTheDocument();
  });
});

describe("explicit save and validation", () => {
  it("disables Save with a reason until something changes, and never auto-saves on edit", async () => {
    let patchCalls = 0;
    stubSettingsFetch((_url, init) => {
      if (init.method === "PATCH") patchCalls++;
      return { status: 200, body: baseOrg };
    });

    renderScreen(<OrganizationSettingsPage />);

    const saveButton = await screen.findByRole("button", { name: "Save settings" });
    expect(saveButton).toBeDisabled();
    expect(saveButton).toHaveAttribute("title", expect.stringMatching(/change the organization/i));

    const nameInput = screen.getByLabelText("Organization name");
    await userEvent.clear(nameInput);
    await userEvent.type(nameInput, "Acme Updated");

    expect(patchCalls).toBe(0);
    expect(saveButton).toBeEnabled();
    expect(screen.getByRole("button", { name: "Discard changes" })).toBeInTheDocument();
  });

  it("saves updated name and domain via PATCH, and sends domain: null when cleared", async () => {
    const sentBodies: unknown[] = [];
    let currentOrg: Omit<typeof baseOrg, "domain"> & { domain: string | null } = { ...baseOrg };
    stubSettingsFetch((_url, init) => {
      if (init.method === "PATCH") {
        sentBodies.push(init.body);
        const patch = init.body as { name?: string; domain?: string | null };
        currentOrg = {
          ...currentOrg,
          name: patch.name ?? currentOrg.name,
          domain: patch.domain === undefined ? currentOrg.domain : patch.domain,
        };
        return { status: 200, body: currentOrg };
      }
      return { status: 200, body: currentOrg };
    });

    renderScreen(<OrganizationSettingsPage />);

    const nameInput = await screen.findByLabelText("Organization name");
    const domainInput = screen.getByLabelText("Domain");

    await userEvent.clear(nameInput);
    await userEvent.type(nameInput, "Acme Holdings");
    await userEvent.clear(domainInput);
    await userEvent.click(screen.getByRole("button", { name: "Save settings" }));

    expect(await screen.findByText("Settings saved.")).toBeInTheDocument();
    expect(sentBodies).toEqual([{ name: "Acme Holdings", domain: null }]);
    expect(screen.getByText("Not configured")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Save settings" })).toBeDisabled();
  });

  it("discards unsaved edits back to what the server holds", async () => {
    stubApi(() => ({ status: 200, body: baseOrg }));

    renderScreen(<OrganizationSettingsPage />);

    const nameInput = await screen.findByLabelText("Organization name");
    await userEvent.clear(nameInput);
    await userEvent.type(nameInput, "Changed Name");
    await userEvent.click(screen.getByRole("button", { name: "Discard changes" }));

    expect(nameInput).toHaveValue("Acme Corp");
    expect(screen.getByRole("button", { name: "Save settings" })).toBeDisabled();
  });

  it("refuses blank organization name and domains with whitespace, focusing the invalid field", async () => {
    let patchCalls = 0;
    stubSettingsFetch((_url, init) => {
      if (init.method === "PATCH") patchCalls++;
      return { status: 200, body: baseOrg };
    });

    renderScreen(<OrganizationSettingsPage />);

    const nameInput = await screen.findByLabelText("Organization name");
    await userEvent.clear(nameInput);
    await userEvent.click(screen.getByRole("button", { name: "Save settings" }));

    expect(nameInput).toHaveAttribute("aria-invalid", "true");
    expect(nameInput).toHaveFocus();
    expect(screen.getByText("Enter an organization name.", { selector: "p" })).toBeInTheDocument();
    expect(patchCalls).toBe(0);

    await userEvent.type(nameInput, "Acme Corp");
    const domainInput = screen.getByLabelText("Domain");
    await userEvent.clear(domainInput);
    await userEvent.type(domainInput, "bad domain.example");
    await userEvent.tab();

    expect(domainInput).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByText("Domain cannot contain spaces.", { selector: "p" })).toBeInTheDocument();
  });

  it("preserves user entries and maps field errors when the server rejects a save", async () => {
    stubSettingsFetch((_url, init) => {
      if (init.method === "PATCH") {
        return {
          status: 400,
          body: {
            error: {
              code: "VALIDATION_ERROR",
              message: "Domain is invalid.",
              details: [{ field: "domain", issue: "domain is already claimed by another organization" }],
            },
          },
        };
      }
      return { status: 200, body: baseOrg };
    });

    renderScreen(<OrganizationSettingsPage />);

    const domainInput = await screen.findByLabelText("Domain");
    await userEvent.clear(domainInput);
    await userEvent.type(domainInput, "taken.example");
    await userEvent.click(screen.getByRole("button", { name: "Save settings" }));

    expect(await screen.findByText("domain is already claimed by another organization", { selector: "p" })).toBeInTheDocument();
    expect(domainInput).toHaveAttribute("aria-invalid", "true");
    expect(domainInput).toHaveValue("taken.example");
    expect(domainInput).toHaveFocus();
  });

  it("preserves user entries on permission denial or network failure during save", async () => {
    let mode: "forbidden" | "network" = "forbidden";
    vi.stubGlobal("fetch", async (input: RequestInfo | URL) => {
      const method = input instanceof Request ? input.method : "GET";
      if (method === "PATCH") {
        if (mode === "network") throw new TypeError("Failed to fetch");
        return Response.json(
          { error: { code: "PERMISSION_DENIED", message: "Forbidden" } },
          { status: 403 },
        );
      }
      return Response.json(baseOrg, { status: 200 });
    });

    renderScreen(<OrganizationSettingsPage />);

    const nameInput = await screen.findByLabelText("Organization name");
    await userEvent.clear(nameInput);
    await userEvent.type(nameInput, "Draft Name");
    await userEvent.click(screen.getByRole("button", { name: "Save settings" }));

    expect(await screen.findByText(/organization owner access is required/i)).toHaveAttribute("role", "status");
    expect(nameInput).toHaveValue("Draft Name");

    mode = "network";
    await userEvent.click(screen.getByRole("button", { name: "Save settings" }));

    expect(await screen.findByText(/your entries are retained/i)).toHaveAttribute("role", "status");
    expect(nameInput).toHaveValue("Draft Name");
  });
});

describe("honest blocked-feature boundaries and accessibility", () => {
  it("shows suspended organization status badge when suspended", async () => {
    stubApi(() => ({ status: 200, body: { ...baseOrg, status: "suspended" } }));

    renderScreen(<OrganizationSettingsPage />);

    expect(await screen.findByText("Suspended")).toBeInTheDocument();
  });

  it("marks domain verification and branding as unavailable with no fake saveable controls", async () => {
    stubApi(() => ({ status: 200, body: baseOrg }));

    const { container } = renderScreen(<OrganizationSettingsPage />);

    expect(await screen.findByText("Verification not available")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /verify domain/i })).not.toBeInTheDocument();

    const brandingSection = screen.getByRole("region", { name: /Branding \(logo and accent colour\)/i });
    expect(within(brandingSection).getByText("Not available")).toBeInTheDocument();
    expect(within(brandingSection).queryByRole("button")).not.toBeInTheDocument();
    expect(brandingSection.querySelector('input[type="file"]')).toBeNull();
    expect(brandingSection.querySelector('input[type="color"]')).toBeNull();

    await expectNoAxeViolations(container);
  });
});
