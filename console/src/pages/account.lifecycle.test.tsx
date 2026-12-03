import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { AccountPage } from "./AccountPage";

const identity = vi.hoisted(() => ({ subject: "first-user", orgId: "org-1", restoring: false }));
vi.mock("../lib/auth/AuthProvider", () => ({
  useAuth: () => ({ claims: identity.restoring ? null : { subject: identity.subject, orgId: identity.orgId } }),
}));
vi.mock("../lib/api/queries", async () => ({
  ...await vi.importActual<typeof import("../lib/api/queries")>("../lib/api/queries"),
  useOrgId: () => identity.orgId,
}));
vi.mock("./LinkedIdentitiesSection", () => ({ LinkedIdentitiesSection: () => null }));
vi.mock("./MfaTab", () => ({ MyFactors: () => null }));
vi.mock("./SessionsTab", () => ({ SessionsTab: () => null }));

const profile = (id: string) => ({
  id, email: `${id}@example.test`, display_name: id,
  organization: { id: "home-org", name: "Home organization" },
  password_policy: { min_length: 14, require_uppercase: true, max_age_days: 90, breach_checked: true },
  password_changed_at: null,
});
const json = (body: unknown) => new Response(JSON.stringify(body), {
  headers: { "Content-Type": "application/json" },
});

function mount(client = new QueryClient({ defaultOptions: { queries: { retry: false } } })) {
  const tree = () => <QueryClientProvider client={client}><AccountPage /></QueryClientProvider>;
  const view = render(tree());
  return { client, refreshIdentity: () => view.rerender(tree()) };
}

beforeEach(() => {
  identity.subject = "first-user";
  identity.orgId = "org-1";
  identity.restoring = false;
});

describe("Account identity lifecycle", () => {
  it("waits for identity restoration even when an organization context is already available", async () => {
    identity.restoring = true;
    const fetch = vi.fn(async () => json(profile(identity.subject)));
    vi.stubGlobal("fetch", fetch);
    const view = mount();
    await act(async () => { await Promise.resolve(); });
    expect(fetch).not.toHaveBeenCalled();
    expect(screen.queryByLabelText("Current password")).not.toBeInTheDocument();
    identity.restoring = false;
    view.refreshIdentity();
    expect(await screen.findByText("first-user@example.test")).toBeInTheDocument();
    expect(fetch).toHaveBeenCalledTimes(1);
  });

  it("isolates cached profile data and password drafts when the subject changes in the same organization", async () => {
    let finish!: (response: Response) => void;
    vi.stubGlobal("fetch", async () => identity.subject === "first-user"
      ? json(profile("first-user")) : new Promise<Response>((resolve) => { finish = resolve; }));
    const view = mount();
    fireEvent.change(await screen.findByLabelText("Current password"), { target: { value: "private draft" } });
    identity.subject = "second-user";
    view.refreshIdentity();
    expect(screen.queryByText("first-user@example.test")).not.toBeInTheDocument();
    expect(screen.queryByLabelText("Current password")).not.toBeInTheDocument();
    await waitFor(() => expect(finish).toBeTypeOf("function"));
    await act(async () => { finish(json(profile("second-user"))); });
    expect(await screen.findByText("second-user@example.test")).toBeInTheDocument();
    expect(screen.getByLabelText("Current password")).toHaveValue("");
  });

  it("discards password drafts when switching directly to an already cached organization context", async () => {
    vi.stubGlobal("fetch", async () => json(profile("first-user")));
    const view = mount();
    const original = await screen.findByLabelText("Current password");
    fireEvent.change(original, { target: { value: "context-bound secret" } });
    view.client.setQueryData(["me", "org-2", "first-user"], profile("first-user"));
    identity.orgId = "org-2";
    view.refreshIdentity();
    expect(screen.getByLabelText("Current password")).not.toBe(original);
    expect(screen.getByLabelText("Current password")).toHaveValue("");
  });

  it("does not show a late password-save success message in the next identity's form", async () => {
    let finish!: (response: Response) => void;
    vi.stubGlobal("fetch", async (request: Request) => request.method === "POST"
      ? new Promise<Response>((resolve) => { finish = resolve; }) : json(profile(identity.subject)));
    const view = mount();
    fireEvent.change(await screen.findByLabelText("Current password"), { target: { value: "old" } });
    fireEvent.change(screen.getByLabelText("New password"), { target: { value: "New Password 12345" } });
    fireEvent.change(screen.getByLabelText("Confirm new password"), { target: { value: "New Password 12345" } });
    fireEvent.submit(screen.getByLabelText("Current password").closest("form")!);
    await act(async () => { await Promise.resolve(); });
    identity.subject = "second-user";
    view.refreshIdentity();
    await screen.findByText("second-user@example.test");
    await act(async () => { finish(new Response(null, { status: 204 })); });
    expect(screen.queryByText(/Your password is changed/)).not.toBeInTheDocument();
    expect(screen.getByLabelText("Current password")).toHaveValue("");
  });
});
