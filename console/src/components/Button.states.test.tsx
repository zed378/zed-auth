import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { Button, ButtonSection } from "./Button";
import { expectNoAxeViolations } from "../test/axe";

describe("Button documented states and design-system rules", () => {
  it("warns in development when a disabled button omits disabledReason", () => {
    const warning = vi.spyOn(console, "warn").mockImplementation(() => undefined);
    try {
      render(<Button disabled>Save changes</Button>);
      expect(warning).toHaveBeenCalledWith("Disabled Button requires a disabledReason.");
      expect(screen.getByRole("button", { name: "Save changes" })).toBeDisabled();
    } finally {
      warning.mockRestore();
    }
  });

  it("does not warn when a disabled button explains why or is in the loading state", () => {
    const warning = vi.spyOn(console, "warn").mockImplementation(() => undefined);
    try {
      const view = render(
        <Button disabled disabledReason="Select at least one role">
          Assign roles
        </Button>,
      );
      view.rerender(<Button loading>Assign roles</Button>);
      expect(warning).not.toHaveBeenCalled();
    } finally {
      warning.mockRestore();
    }
  });

  it("applies disabledReason as title only while disabled and preserves title when enabled", () => {
    const view = render(
      <Button disabled disabledReason="No changes to save" title="Save draft">
        Save
      </Button>,
    );
    const button = screen.getByRole("button", { name: "Save" });
    expect(button).toHaveAttribute("title", "No changes to save");

    view.rerender(
      <Button disabled={false} disabledReason="No changes to save" title="Save draft">
        Save
      </Button>,
    );
    expect(button).toHaveAttribute("title", "Save draft");
    expect(button).toBeEnabled();
  });

  it("prevents activation on disabled buttons without marking them aria-busy", async () => {
    const user = userEvent.setup();
    const onClick = vi.fn();
    render(
      <Button disabled disabledReason="Permission required" onClick={onClick}>
        Delete key
      </Button>,
    );

    const button = screen.getByRole("button", { name: "Delete key" });
    expect(button).toBeDisabled();
    expect(button).not.toHaveAttribute("aria-busy");
    await user.click(button);
    expect(onClick).not.toHaveBeenCalled();
  });

  it("preserves in-flow label geometry and out-of-flow spinner across idle and loading transitions", () => {
    const view = render(<Button variant="primary">Create application</Button>);
    const button = screen.getByRole("button", { name: "Create application" });
    expect(button).toHaveClass("min-w-7", "min-h-7");
    expect(button).not.toHaveAttribute("aria-busy");
    expect(button.querySelector(".animate-spin")).toBeNull();

    view.rerender(
      <Button variant="primary" loading>
        Create application
      </Button>,
    );
    expect(button).toBeDisabled();
    expect(button).toHaveAttribute("aria-busy", "true");
    expect(button).toHaveClass("min-w-7", "min-h-7");

    // Spinner and sr-only text stay out of flow (absolute) so the invisible label
    // preserves the button's exact idle width without layout shift.
    const spinner = button.querySelector(".animate-spin");
    expect(spinner).not.toBeNull();
    expect(spinner).toHaveClass("absolute");
    expect(spinner).toHaveAttribute("aria-hidden", "true");

    const invisible = button.querySelector(".invisible");
    expect(invisible).toHaveTextContent("Create application");
    expect(invisible).toHaveAttribute("aria-hidden", "true");
    expect(button.querySelector(".sr-only")).toHaveTextContent("Create application");
    expect(button).toHaveAccessibleName("Create application");

    view.rerender(<Button variant="primary">Create application</Button>);
    expect(button).toBeEnabled();
    expect(button).not.toHaveAttribute("aria-busy");
    expect(button.querySelector(".animate-spin")).toBeNull();
    expect(button.querySelector(".invisible")).toBeNull();
  });

  it("renders the danger-text variant with neutral surface weight for common-path screens", () => {
    render(<Button variant="danger-text">Deactivate user</Button>);
    const button = screen.getByRole("button", { name: "Deactivate user" });
    expect(button).toHaveClass("border-border", "bg-bg-surface", "text-danger");
    expect(button).not.toHaveClass("bg-danger");
  });

  it("tracks mounted primary buttons in ButtonSection across unmounts and variant changes", () => {
    const warning = vi.spyOn(console, "warn").mockImplementation(() => undefined);
    try {
      const view = render(
        <ButtonSection>
          <Button variant="primary">First</Button>
          <Button variant="secondary">Second</Button>
        </ButtonSection>,
      );
      expect(warning).not.toHaveBeenCalled();

      // Replacing the primary button should decrement before registering the replacement.
      view.rerender(
        <ButtonSection>
          <Button variant="secondary">First</Button>
          <Button variant="primary">Second</Button>
        </ButtonSection>,
      );
      expect(warning).not.toHaveBeenCalled();

      view.rerender(
        <ButtonSection>
          <Button variant="primary">First</Button>
          <Button variant="primary">Second</Button>
        </ButtonSection>,
      );
      expect(warning).toHaveBeenCalledWith("ButtonSection should contain at most one primary button.");
    } finally {
      warning.mockRestore();
    }
  });

  it("meets axe accessibility checks across all variants and states", async () => {
    const { container } = render(
      <div>
        <Button variant="primary">Primary</Button>
        <Button variant="secondary">Secondary</Button>
        <Button variant="destructive">Destructive</Button>
        <Button variant="danger-text">Deactivate</Button>
        <Button disabled disabledReason="Reason required">
          Disabled
        </Button>
        <Button loading>Loading</Button>
      </div>,
    );
    await expectNoAxeViolations(container);
  });
});
