import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { Modal } from "./Modal";
import { Table } from "./Table";

const row = { id: "billing", name: "Billing" };
const tableProps = {
  caption: "Projects",
  columns: [{ key: "name", header: "Name", cell: (item: typeof row) => item.name }],
  rows: [row],
  rowKey: (item: typeof row) => item.id,
  status: "ready" as const,
  what: "projects",
};

describe("PF-48 regressions", () => {
  it("marks the loading table busy and announces loading outside the busy region", () => {
    const view = render(<Table {...tableProps} status="loading" />);
    const table = screen.getByRole("table", { name: "Projects" });
    expect(table).toHaveAttribute("aria-busy", "true");
    const status = screen.getByRole("status");
    expect(status).toHaveTextContent(/loading.*projects/i);
    expect(status).toHaveClass("sr-only");
    expect(table).not.toContainElement(status);
    view.rerender(<Table {...tableProps} />);
    expect(table).not.toHaveAttribute("aria-busy", "true");
    expect(screen.queryByRole("status")).not.toBeInTheDocument();
  });

  it.each([
    { busy: false, previousCursor: undefined, nextCursor: undefined },
    { busy: true, previousCursor: null, nextCursor: "next" },
  ])("explains disabled pagination when busy=$busy", async (pagination) => {
    const onCursorChange = vi.fn();
    render(<Table {...tableProps} pagination={{ ...pagination, onCursorChange }} />);
    const nav = screen.getByRole("navigation", { name: "Table pagination" });
    for (const name of ["Previous page", "Next page"]) {
      const button = within(nav).getByRole("button", { name });
      expect(button).toBeDisabled();
      expect(button).toHaveAttribute("title", expect.stringMatching(pagination.busy ? /loading/i : /no .*page/i));
      await userEvent.click(button);
    }
    expect(onCursorChange).not.toHaveBeenCalled();
  });

  it("closes a selected row menu and restores keyboard focus to its summary", async () => {
    const onSelect = vi.fn();
    const user = userEvent.setup();
    render(<Table {...tableProps} rowActions={[{ label: "Inspect", onSelect }]} />);
    const summary = screen.getByLabelText("Actions for billing", { selector: "summary" });
    await user.click(summary);
    const details = summary.closest("details");
    expect(details).toHaveAttribute("open");
    await user.tab();
    expect(screen.getByRole("button", { name: "Inspect" })).toHaveFocus();
    await user.keyboard("{Enter}");
    expect(onSelect).toHaveBeenCalledExactlyOnceWith(row);
    expect(details).not.toHaveAttribute("open");
    expect(summary).toHaveFocus();
  });

  it.each(["", "7.5px"])("compensates the scrollbar with computed padding %j and restores inline styles", (padding) => {
    const previousPadding = document.body.style.paddingRight;
    const previousOverflow = document.body.style.overflow;
    const computedStyle = window.getComputedStyle.bind(window);
    const width = vi.spyOn(document.documentElement, "clientWidth", "get").mockReturnValue(window.innerWidth - 20);
    const styles = vi.spyOn(globalThis, "getComputedStyle").mockImplementation((element, pseudo) => {
      const result = computedStyle(element, pseudo);
      if (element === document.body) Object.defineProperty(result, "paddingRight", { value: padding });
      return result;
    });
    document.body.style.paddingRight = "";
    const view = render(<Modal open title="Scroll lock" onClose={() => undefined}>Content</Modal>);
    try {
      expect(document.body.style.paddingRight).toBe(padding === "" ? "20px" : "27.5px");
      expect(document.body.style.overflow).toBe("hidden");
      view.unmount();
      expect(document.body.style.paddingRight).toBe("");
      expect(document.body.style.overflow).toBe(previousOverflow);
    } finally {
      view.unmount();
      width.mockRestore();
      styles.mockRestore();
      document.body.style.paddingRight = previousPadding;
      document.body.style.overflow = previousOverflow;
    }
  });
});
