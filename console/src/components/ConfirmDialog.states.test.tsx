import { useState } from "react";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { ConfirmDialog } from "./ConfirmDialog";

const base = {
  open: true,
  title: "Revoke grant?",
  verb: "Revoke",
  consequence: "Partner users lose project access.",
  onCancel: () => undefined,
  onConfirm: () => undefined,
};

describe("ConfirmDialog default state, disabled reasons and abuse cases", () => {
  it("supports plain confirmation, cancel and Escape, and restores focus to the trigger", async () => {
    const user = userEvent.setup();
    const onConfirm = vi.fn();

    function Harness() {
      const [open, setOpen] = useState(false);
      return (
        <>
          <button type="button" onClick={() => setOpen(true)}>
            Revoke access
          </button>
          <ConfirmDialog
            open={open}
            title="Revoke access?"
            consequence="All delegated roles end immediately."
            verb="Revoke"
            onConfirm={() => {
              onConfirm();
              setOpen(false);
            }}
            onCancel={() => setOpen(false)}
          />
        </>
      );
    }

    render(<Harness />);
    const trigger = screen.getByRole("button", { name: "Revoke access" });

    // Cancel path restores trigger focus.
    await user.click(trigger);
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(trigger).toHaveFocus();

    // Escape path restores trigger focus.
    await user.click(trigger);
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(trigger).toHaveFocus();

    // Confirm path invokes callback and restores trigger focus.
    await user.click(trigger);
    await user.click(screen.getByRole("button", { name: "Revoke" }));
    expect(onConfirm).toHaveBeenCalledOnce();
    expect(trigger).toHaveFocus();
  });

  it("explains why the confirm button is disabled across typed, loading and error states", () => {
    const view = render(<ConfirmDialog {...base} typeToConfirm="Acme" />);
    const confirm = screen.getByRole("button", { name: "Revoke" });
    expect(confirm).toBeDisabled();
    expect(confirm).toHaveAttribute("title", "Type Acme exactly to continue.");
    expect(confirm).toHaveAccessibleDescription("Type Acme exactly to continue.");

    view.rerender(<ConfirmDialog {...base} consequenceLoading />);
    expect(confirm).toBeDisabled();
    expect(confirm).toHaveAttribute("title", "Wait for the current consequences to load.");
    expect(confirm).toHaveAccessibleDescription("Wait for the current consequences to load.");

    view.rerender(<ConfirmDialog {...base} consequenceError="Failed to load users." />);
    expect(confirm).toBeDisabled();
    expect(confirm).toHaveAttribute("title", "Load the consequences before continuing.");
    expect(confirm).toHaveAccessibleDescription("Load the consequences before continuing.");
    expect(screen.queryByRole("button", { name: "Retry consequences" })).not.toBeInTheDocument();
  });

  it("disables Cancel with a reason and locks typed input while busy", () => {
    render(<ConfirmDialog {...base} busy typeToConfirm="Acme" />);
    const cancel = screen.getByRole("button", { name: "Cancel" });
    expect(cancel).toBeDisabled();
    expect(cancel).toHaveAttribute("title", "Wait for the action to finish.");
    expect(screen.getByRole("textbox", { name: "Type Acme to confirm" })).toBeDisabled();
  });

  it("rejects trailing whitespace or wrong case on typed confirmation", async () => {
    const user = userEvent.setup();
    render(<ConfirmDialog {...base} typeToConfirm="Acme" />);
    const input = screen.getByRole("textbox", { name: "Type Acme to confirm" });
    const confirm = screen.getByRole("button", { name: "Revoke" });

    await user.type(input, "Acme ");
    expect(confirm).toBeDisabled();

    await user.clear(input);
    await user.type(input, "ACME");
    expect(confirm).toBeDisabled();
  });

  it("enforces verb and consequence invariants only while open and rejects null/boolean/lowercase ok", () => {
    expect(() => render(<ConfirmDialog {...base} open={false} verb="OK" consequence="" />)).not.toThrow();

    const consoleError = vi.spyOn(console, "error").mockImplementation(() => undefined);
    try {
      expect(() => render(<ConfirmDialog {...base} verb="ok" />)).toThrow(/action verb/);
      expect(() =>
        render(<ConfirmDialog {...base} consequence={null as unknown as string} />),
      ).toThrow(/consequence/);
      expect(() =>
        render(<ConfirmDialog {...base} consequence={false as unknown as string} />),
      ).toThrow(/consequence/);
    } finally {
      consoleError.mockRestore();
    }
  });
});
