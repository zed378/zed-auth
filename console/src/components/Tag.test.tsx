import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { Tag } from "./Tag";
import { expectNoAxeViolations } from "../test/axe";

describe("Tag", () => {
  it("renders non-interactive metadata text without status icons", async () => {
    const { container } = render(<Tag>Staging</Tag>);
    const tag = screen.getByText("Staging");
    expect(tag).toBeVisible();
    expect(tag.tagName).toBe("SPAN");
    expect(container.querySelector("svg, button")).toBeNull();
    await expectNoAxeViolations(container);
  });

  it.each(["", "   ", "\n\t"])("refuses empty or whitespace-only text (%j)", (blank) => {
    const consoleError = vi.spyOn(console, "error").mockImplementation(() => undefined);
    try {
      expect(() => render(<Tag>{blank}</Tag>)).toThrow("A tag requires visible text.");
    } finally {
      consoleError.mockRestore();
    }
  });
});
