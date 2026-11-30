import { render, screen, within } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";

import { AccountShell } from "./AccountShell";
import { AppShell } from "./AppShell";

vi.mock("./SideNav", () => ({ SideNav: () => <nav aria-label="Console" /> }));
vi.mock("./OrgSwitcher", () => ({ OrgSwitcher: () => null }));
vi.mock("./GlobalSearch", () => ({ GlobalSearch: () => null }));
vi.mock("./SessionBar", () => ({ SessionBar: () => null }));
vi.mock("../../lib/auth/AuthProvider", () => ({
  useAuth: () => ({ status: "anonymous", logout: vi.fn() }),
}));

describe("unsupported-width navigation boundary", () => {
  it("hides the admin skip link together with its target below tablet width", () => {
    render(<AppShell><h1>Users</h1></AppShell>);

    const main = screen.getByRole("main");
    const supportedContent = main.closest(".max-tablet\\:hidden");
    const skipLink = screen.getByRole("link", { name: "Skip to main content" });

    expect(supportedContent).not.toBeNull();
    expect(supportedContent).toContainElement(skipLink);
    expect(skipLink).toHaveAttribute("href", `#${main.id}`);
    expect(supportedContent?.querySelector("a")).toBe(skipLink);
    expect(supportedContent).not.toContainElement(screen.getByRole("heading", { name: "This screen is too narrow" }));
  });

  it("keeps personal account content and its skip target outside the admin boundary", () => {
    render(<MemoryRouter><AccountShell><h1>My account</h1></AccountShell></MemoryRouter>);

    const main = screen.getByRole("main");
    expect(within(main).getByRole("heading", { name: "My account" })).toBeInTheDocument();
    expect(main.closest(".max-tablet\\:hidden")).toBeNull();
    expect(screen.getByRole("link", { name: "Skip to main content" })).toHaveAttribute("href", `#${main.id}`);
    expect(screen.queryByRole("heading", { name: "This screen is too narrow" })).not.toBeInTheDocument();
  });
});
