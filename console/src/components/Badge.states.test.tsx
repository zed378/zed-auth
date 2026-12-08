import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { Badge, StatusBadge, statusTone, type Tone } from "./Badge";
import { expectNoAxeViolations } from "../test/axe";

describe("Badge documented states and text enforcement", () => {
  it.each(["", "   ", "\t\n"])(
    "throws when constructed without visible text (%j)",
    (blank) => {
      const consoleError = vi.spyOn(console, "error").mockImplementation(() => undefined);
      try {
        expect(() => render(<Badge>{blank}</Badge>)).toThrow("A badge requires visible text.");
      } finally {
        consoleError.mockRestore();
      }
    },
  );

  it.each<[Tone, string]>([
    ["neutral", "text-text-primary"],
    ["positive", "text-success"],
    ["attention", "text-warning"],
    ["muted", "text-text-secondary"],
    ["revoked", "text-danger"],
  ])("renders %s tone with a decorative icon and visible label", async (tone, expectedClass) => {
    const { container } = render(<Badge tone={tone}>{`Status ${tone}`}</Badge>);
    const badge = screen.getByText(`Status ${tone}`);
    expect(badge).toBeVisible();
    expect(badge).toHaveClass(expectedClass);

    const icon = badge.querySelector("svg");
    expect(icon).not.toBeNull();
    expect(icon).toHaveAttribute("aria-hidden", "true");
    if (tone === "revoked") {
      expect(icon?.querySelector("path")).toBeInTheDocument();
    } else if (tone === "positive") {
      expect(icon?.querySelector("circle")).toHaveAttribute("fill", "currentColor");
    } else {
      expect(icon?.querySelector("circle")).toHaveAttribute("fill", "none");
    }

    await expectNoAxeViolations(container);
  });

  it("maps documented and unrecognized statuses via statusTone", () => {
    expect(statusTone("active")).toBe("positive");
    expect(statusTone("invited")).toBe("attention");
    expect(statusTone("locked")).toBe("attention");
    expect(statusTone("deactivated")).toBe("muted");
    expect(statusTone("revoked")).toBe("revoked");
    expect(statusTone("draft")).toBe("neutral");
    expect(statusTone("unknown-future-status")).toBe("neutral");
  });

  it("capitalizes StatusBadge labels while keeping decorative mark hidden from assistive tech", () => {
    render(<StatusBadge status="draft" />);
    const badge = screen.getByText("Draft");
    expect(badge).toHaveClass("text-text-primary");
    expect(badge.querySelector("svg")).toHaveAttribute("aria-hidden", "true");
  });
});
