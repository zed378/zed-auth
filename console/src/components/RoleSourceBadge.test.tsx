import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { RoleList, RoleSourceBadge } from "./RoleSourceBadge";
import { expectNoAxeViolations } from "../test/axe";

describe("RoleSourceBadge and RoleList", () => {
  it("renders a non-interactive direct badge without link mark or disclosure", () => {
    const { container } = render(<RoleSourceBadge roleKey="project.viewer" />);
    const badge = screen.getByText("project.viewer");
    expect(badge.tagName).toBe("SPAN");
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
    expect(container.querySelector("svg")).toBeNull();
  });

  it("renders delegated roles with tooltip parity and an aria-hidden link mark", () => {
    const { container } = render(
      <RoleSourceBadge roleKey="project.admin" delegatedFrom="Partner Org" />,
    );
    const button = screen.getByRole("button", { name: /project\.admin.*delegated from Partner Org/ });
    expect(button).toHaveAttribute("title", "Delegated from Partner Org");
    expect(container.querySelector("svg")).toHaveAttribute("aria-hidden", "true");
  });

  it.each(["", "   ", "\t"])("rejects empty roleKey (%j) and delegatedFrom", (blank) => {
    const consoleError = vi.spyOn(console, "error").mockImplementation(() => undefined);
    try {
      expect(() => render(<RoleSourceBadge roleKey={blank} />)).toThrow("role key");
      expect(() => render(<RoleSourceBadge roleKey="reader" delegatedFrom={blank} />)).toThrow(
        "source organization",
      );
    } finally {
      consoleError.mockRestore();
    }
  });

  it("renders an explicit sentence rather than a blank cell when RoleList has no roles", () => {
    const view = render(<RoleList roleKeys={[]} />);
    expect(screen.getByText("No access")).toBeVisible();

    view.rerender(<RoleList roleKeys={[]} none="No access to this project" />);
    expect(screen.getByText("No access to this project")).toBeVisible();
  });

  it("names every role and propagates delegated origin across the list", async () => {
    const { container } = render(
      <RoleList roleKeys={["reader", "editor"]} delegatedFrom="Upstream Org" />,
    );
    expect(
      screen.getByRole("button", { name: /reader.*delegated from Upstream Org/ }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: /editor.*delegated from Upstream Org/ }),
    ).toBeInTheDocument();
    await expectNoAxeViolations(container);
  });
});
