import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { GridRegion, ResponsiveGrid } from "./ResponsiveGrid";

describe("ResponsiveGrid and GridRegion validation and class merging", () => {
  it("merges custom className on both ResponsiveGrid and GridRegion without dropping grid tokens", () => {
    render(
      <ResponsiveGrid aria-label="Shell grid" className="mt-4">
        <GridRegion
          columns={{ mobile: 4, tablet: 8, desktop: 8, wide: 9 }}
          aria-label="Primary"
          className="bg-bg-surface"
        >
          Main
        </GridRegion>
      </ResponsiveGrid>,
    );

    expect(screen.getByLabelText("Shell grid")).toHaveClass("grid", "grid-cols-4", "mt-4");
    expect(screen.getByLabelText("Primary")).toHaveClass(
      "col-span-4",
      "desktop:col-span-8",
      "bg-bg-surface",
    );
  });

  it("rejects missing breakpoint keys at runtime", () => {
    const consoleError = vi.spyOn(console, "error").mockImplementation(() => undefined);
    try {
      expect(() =>
        render(
          // @ts-expect-error Verify runtime guard when a breakpoint key is omitted.
          <GridRegion columns={{ mobile: 4, tablet: 8, desktop: 12 }}>Missing wide</GridRegion>,
        ),
      ).toThrow("Grid regions require mobile, tablet, desktop and wide spans.");
    } finally {
      consoleError.mockRestore();
    }
  });

  it.each([
    ["tablet", { mobile: 4, tablet: 9, desktop: 12, wide: 12 }],
    ["desktop", { mobile: 4, tablet: 8, desktop: 13, wide: 12 }],
    ["wide", { mobile: 4, tablet: 8, desktop: 12, wide: 13 }],
    ["mobile", { mobile: 0, tablet: 8, desktop: 12, wide: 12 }],
    ["tablet", { mobile: 4, tablet: 2.5, desktop: 12, wide: 12 }],
  ] as const)("rejects invalid %s span at runtime", (breakpoint, columns) => {
    const consoleError = vi.spyOn(console, "error").mockImplementation(() => undefined);
    try {
      expect(() =>
        render(
          // @ts-expect-error Verify runtime validation for non-integer or out-of-range spans.
          <GridRegion columns={columns}>Invalid</GridRegion>,
        ),
      ).toThrow(`Invalid ${breakpoint} grid span`);
    } finally {
      consoleError.mockRestore();
    }
  });
});
