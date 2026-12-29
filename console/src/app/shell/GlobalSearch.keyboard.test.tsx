import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { MemoryRouter, useLocation } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { AuthProvider } from "../../lib/auth/AuthProvider";
import { clearToken } from "../../lib/auth/tokens";
import { storeSession } from "../../test/harness";
import { GlobalSearch } from "./GlobalSearch";

function LocationProbe() {
  const location = useLocation();
  return <div data-testid="location">{location.pathname + location.search}</div>;
}

async function search() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={client}><MemoryRouter initialEntries={["/users"]}><AuthProvider>
    <GlobalSearch /><LocationProbe />
  </AuthProvider></MemoryRouter></QueryClientProvider>);
  await screen.findByRole("button", { name: "Search" });
  fireEvent.keyDown(window, { key: "k", ctrlKey: true });
  const input = await screen.findByRole("combobox");
  fireEvent.change(input, { target: { value: "billing" } });
  await screen.findByRole("option", { name: /Billing project.*p1.*Project/i });
  return { input, client };
}

beforeEach(() => {
  sessionStorage.clear();
  clearToken();
  storeSession();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  vi.stubGlobal("fetch", async (request: Request) => {
    if (request.url.includes("/me/organizations")) return Response.json({ organizations: [{ id: "org-1", name: "Acme", roles: ["ORG_ADMIN"] }] });
    if (request.url.includes("/projects")) return Response.json({ projects: [{ id: "p1", name: "Billing project" }] });
    return Response.json({ users: [{ id: "u1", display_name: "Billing person", email: "billing@example.test" }] });
  });
});

afterEach(() => {
  clearToken();
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
});

describe("Global Search accessible result feedback", () => {
  it("announces the current result count without moving focus or retaining a stale count", async () => {
    const { input } = await search();
    const announcement = within(screen.getByRole("dialog")).getByRole("status");
    expect(announcement).toHaveTextContent("2 matching resources.");
    expect(announcement).toHaveAttribute("aria-live", "polite");
    expect(input).toHaveFocus();

    fireEvent.change(input, { target: { value: "billing project" } });
    expect(announcement).toBeEmptyDOMElement();
    await screen.findByRole("option", { name: /Billing project.*p1.*Project/i });
    expect(announcement).toHaveTextContent("1 matching resource.");
    expect(input).toHaveFocus();
  });

  it("clears the successful result count when a refresh fails", async () => {
    const { input, client } = await search();
    const announcement = within(screen.getByRole("dialog")).getByRole("status");
    expect(announcement).toHaveTextContent("2 matching resources.");
    vi.stubGlobal("fetch", async () => { throw new TypeError("Failed to fetch"); });
    await act(async () => {
      await client.invalidateQueries({ queryKey: ["global-search", "projects", "org-1"] });
    });
    expect(await screen.findByRole("alert")).toHaveTextContent("Could not reach the service");
    expect(announcement).toBeEmptyDOMElement();
    expect(input).toHaveValue("billing");
    expect(screen.queryByRole("option")).not.toBeInTheDocument();
  });

  it("leaves IME candidate navigation and confirmation to the input method", async () => {
    const { input } = await search();
    const selected = input.getAttribute("aria-activedescendant");
    fireEvent.keyDown(input, { key: "ArrowDown", isComposing: true });
    expect(input).toHaveAttribute("aria-activedescendant", selected);
    fireEvent.keyDown(input, { key: "Enter", isComposing: true });
    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(screen.getByTestId("location")).toHaveTextContent(/^\/users$/);
    expect(input).toHaveFocus();

    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(input.getAttribute("aria-activedescendant")).not.toBe(selected);
    fireEvent.keyDown(input, { key: "Enter" });
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(screen.getByTestId("location")).toHaveTextContent("/users/u1?org=org-1");
  });
});
