import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes, useLocation } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { OrgSwitcher } from "./OrgSwitcher";
import { AuthError } from "../../lib/auth/oidc";
import { AuthProvider } from "../../lib/auth/AuthProvider";
import { clearToken } from "../../lib/auth/tokens";
import { OrgProvider } from "../../lib/org/OrgProvider";
import { useOrgId } from "../../lib/api/queries";
import { queryKeys } from "../../lib/api/client";
import { storeSession, stubApi } from "../../test/harness";

vi.mock("../../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../../lib/auth/oidc")>("../../lib/auth/oidc");
  return {
    ...actual,
    renewSilently: () => Promise.reject(new AuthError("login_required", null)),
  };
});

const HOME = "org-1";
const OTHER = "org-2";
const organizations = [
  { id: HOME, name: "Acme Corporation", roles: ["ORG_ADMIN"] },
  { id: OTHER, name: "Beta Industries", roles: ["ORG_OWNER"] },
];

function renderSwitcher() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const result = render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={["/users"]}>
        <AuthProvider>
          <OrgProvider>
            <OrgSwitcher />
            <Routes><Route path="*" element={<Probe />} /></Routes>
          </OrgProvider>
        </AuthProvider>
      </MemoryRouter>
    </QueryClientProvider>,
  );
  return { ...result, queryClient };
}

function Probe() {
  const orgId = useOrgId();
  const location = useLocation();
  return <><p data-testid="active-org">{orgId}</p><p data-testid="url">{location.pathname + location.search}</p></>;
}

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  storeSession();
});

describe("organization switcher recovery and focus", () => {
  it.each([0, 1])("closes an open popup when a refreshed directory leaves %s organizations", async (count) => {
    let available = organizations;
    stubApi((url) => url.includes("/me/organizations")
      ? { status: 200, body: { organizations: available } }
      : { status: 200, body: { id: HOME, name: "Acme Corporation" } });
    const { queryClient } = renderSwitcher();
    await userEvent.click(await screen.findByRole("button", { name: /acme corporation/i }));
    expect(screen.getByLabelText("Filter organizations")).toHaveFocus();

    available = organizations.slice(0, count);
    await act(async () => { await queryClient.refetchQueries({ queryKey: queryKeys.administered }); });

    await waitFor(() => expect(screen.queryByLabelText("Filter organizations")).not.toBeInTheDocument());
    expect(screen.queryByRole("button", { name: /beta industries/i })).not.toBeInTheDocument();
    expect(screen.getByText("Acme Corporation")).toBeInTheDocument();
    expect(screen.getByTestId("active-org")).toHaveTextContent(HOME);
    if (count === 0) {
      expect(screen.getByRole("status")).toHaveTextContent(/you do not administer this organization/i);
    } else {
      expect(screen.queryByText(/you do not administer this organization/i)).not.toBeInTheDocument();
    }

    available = organizations;
    await act(async () => { await queryClient.refetchQueries({ queryKey: queryKeys.administered }); });
    expect(await screen.findByRole("button", { name: /acme corporation/i })).toHaveAttribute("aria-expanded", "false");
    expect(screen.queryByLabelText("Filter organizations")).not.toBeInTheDocument();
    expect(screen.queryByText(/you do not administer this organization/i)).not.toBeInTheDocument();
  });

  it("offers a request-local retry when the administered list fails", async () => {
    let requests = 0;
    stubApi((url) => {
      if (url.includes("/me/organizations")) {
        requests += 1;
        return requests === 1
          ? { status: 500, body: { error: { code: "SERVER_ERROR", message: "unavailable" } } }
          : { status: 200, body: { organizations } };
      }
      return { status: 200, body: { id: HOME, name: "Acme Corporation" } };
    });

    renderSwitcher();

    expect(await screen.findByRole("alert")).toHaveTextContent(/couldn't load the organizations/i);
    expect(await screen.findByText("Acme Corporation")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));

    expect(await screen.findByRole("button", { name: /acme corporation/i })).toBeInTheDocument();
    expect(requests).toBe(2);
  });

  it("returns keyboard focus to the trigger when Escape closes the choices", async () => {
    stubApi((url) => url.includes("/me/organizations")
      ? { status: 200, body: { organizations } }
      : { status: 200, body: { id: HOME, name: "Acme Corporation" } });

    renderSwitcher();

    const trigger = await screen.findByRole("button", { name: /acme corporation/i });
    await userEvent.click(trigger);
    expect(screen.getByLabelText(/filter organizations/i)).toHaveFocus();
    await userEvent.keyboard("{Escape}");

    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(trigger).toHaveFocus();
  });

  it("returns focus to the trigger after choosing another organization", async () => {
    stubApi((url) => url.includes("/me/organizations")
      ? { status: 200, body: { organizations } }
      : { status: 200, body: { id: HOME, name: "Acme Corporation" } });

    renderSwitcher();

    const trigger = await screen.findByRole("button", { name: /acme corporation/i });
    await userEvent.click(trigger);
    await userEvent.click(within(screen.getByRole("list")).getByRole("button", { name: /beta industries/i }));

    expect(screen.getByTestId("active-org")).toHaveTextContent(OTHER);
    expect(screen.getByRole("button", { name: /beta industries/i })).toHaveFocus();
  });
});
