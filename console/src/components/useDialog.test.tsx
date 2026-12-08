import { useState } from "react";
import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { Button } from "./Button";
import { Modal } from "./Modal";
import { SidePanel } from "./SidePanel";
import { expectNoAxeViolations } from "../test/axe";

function TriggeredDialog({
  variant,
  footerAction = false,
}: {
  variant: "modal" | "side-panel";
  footerAction?: boolean;
}) {
  const [open, setOpen] = useState(false);
  const Component = variant === "modal" ? Modal : SidePanel;
  return (
    <>
      <button type="button" onClick={() => setOpen(true)}>
        Open {variant}
      </button>
      <Component
        open={open}
        title="Dialog title"
        onClose={() => setOpen(false)}
        footer={
          footerAction ? (
            <Button onClick={() => setOpen(false)}>Done</Button>
          ) : undefined
        }
      >
        <label>
          Name
          <input type="text" />
        </label>
      </Component>
    </>
  );
}

describe("useDialog focus restore and documented dialog states", () => {
  it.each(["modal", "side-panel"] as const)(
    "restores focus to the triggering element when %s closes via the close button",
    async (variant) => {
      const user = userEvent.setup();
      render(<TriggeredDialog variant={variant} />);

      const trigger = screen.getByRole("button", { name: `Open ${variant}` });
      await user.click(trigger);
      expect(screen.getByRole("dialog", { name: "Dialog title" })).toHaveFocus();

      await user.click(
        screen.getByRole("button", {
          name: variant === "modal" ? "Close dialog" : "Close panel",
        }),
      );
      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
      expect(trigger).toHaveFocus();
    },
  );

  it.each(["modal", "side-panel"] as const)(
    "restores focus to the triggering element when %s closes via a footer action",
    async (variant) => {
      const user = userEvent.setup();
      render(<TriggeredDialog variant={variant} footerAction />);

      const trigger = screen.getByRole("button", { name: `Open ${variant}` });
      await user.click(trigger);
      await user.click(screen.getByRole("button", { name: "Done" }));

      expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
      expect(trigger).toHaveFocus();
    },
  );

  it("restores focus to the trigger and releases scroll lock when an open dialog unmounts", () => {
    const previousOverflow = document.body.style.overflow;
    function Harness({ mounted }: { mounted: boolean }) {
      return (
        <>
          <button type="button">Launcher</button>
          {mounted ? (
            <Modal open title="Mounted dialog" onClose={() => undefined}>
              Body
            </Modal>
          ) : null}
        </>
      );
    }

    const view = render(<Harness mounted={false} />);
    const launcher = screen.getByRole("button", { name: "Launcher" });
    launcher.focus();

    view.rerender(<Harness mounted />);
    expect(screen.getByRole("dialog", { name: "Mounted dialog" })).toHaveFocus();
    expect(document.body.style.overflow).toBe("hidden");

    view.rerender(<Harness mounted={false} />);
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(launcher).toHaveFocus();
    expect(document.body.style.overflow).toBe(previousOverflow);
  });

  it("restores focus through nested dialogs in stack order and keeps scroll locked until the last closes", async () => {
    const user = userEvent.setup();
    const previousOverflow = document.body.style.overflow;

    function Nested() {
      const [outerOpen, setOuterOpen] = useState(false);
      const [innerOpen, setInnerOpen] = useState(false);

      return (
        <>
          <button type="button" onClick={() => setOuterOpen(true)}>
            Open outer
          </button>
          <SidePanel open={outerOpen} title="Outer panel" onClose={() => setOuterOpen(false)}>
            <button type="button" onClick={() => setInnerOpen(true)}>
              Open inner
            </button>
            <Modal open={innerOpen} title="Inner modal" onClose={() => setInnerOpen(false)}>
              Inner content
            </Modal>
          </SidePanel>
        </>
      );
    }

    render(<Nested />);
    const openOuter = screen.getByRole("button", { name: "Open outer" });
    await user.click(openOuter);
    expect(document.body.style.overflow).toBe("hidden");

    const openInner = screen.getByRole("button", { name: "Open inner" });
    await user.click(openInner);
    expect(screen.getByRole("dialog", { name: "Inner modal" })).toHaveFocus();

    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog", { name: "Inner modal" })).not.toBeInTheDocument();
    expect(openInner).toHaveFocus();
    expect(document.body.style.overflow).toBe("hidden");

    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog", { name: "Outer panel" })).not.toBeInTheDocument();
    expect(openOuter).toHaveFocus();
    expect(document.body.style.overflow).toBe(previousOverflow);
  });

  it("does not throw or focus a detached trigger when the trigger is removed before close", () => {
    function EphemeralTrigger({ showTrigger, open }: { showTrigger: boolean; open: boolean }) {
      return (
        <>
          {showTrigger ? <button type="button">Ephemeral</button> : null}
          <Modal open={open} title="Detached test" onClose={() => undefined}>
            Content
          </Modal>
        </>
      );
    }

    const view = render(<EphemeralTrigger showTrigger open={false} />);
    const trigger = screen.getByRole("button", { name: "Ephemeral" });
    trigger.focus();

    view.rerender(<EphemeralTrigger showTrigger open />);
    view.rerender(<EphemeralTrigger showTrigger={false} open={false} />);

    expect(trigger.isConnected).toBe(false);
    expect(document.activeElement).not.toBe(trigger);
  });

  it("pulls focus back inside the open dialog when an outside control receives focus", () => {
    render(
      <>
        <button type="button">Outside</button>
        <Modal open title="Containment" onClose={() => undefined}>
          <button type="button">Inside</button>
        </Modal>
      </>,
    );

    const dialog = screen.getByRole("dialog", { name: "Containment" });
    const outside = screen.getByRole("button", { name: "Outside" });
    fireEvent.focusIn(outside);
    expect(dialog).toHaveFocus();
  });

  it("renders Modal motion variants and SidePanel detail, progress, footer and tablet takeover states", async () => {
    const onClose = vi.fn();
    const view = render(
      <Modal open title="Standard modal" onClose={onClose} footer={<Button>Save</Button>}>
        Body
      </Modal>,
    );
    const modal = screen.getByRole("dialog", { name: "Standard modal" });
    expect(modal).toHaveClass("motion-modal");
    expect(modal).not.toHaveAttribute("data-confirm-dialog");
    expect(screen.getByRole("button", { name: "Save" })).toBeInTheDocument();

    view.rerender(
      <Modal open title="Instant modal" motion="none" onClose={onClose}>
        Body
      </Modal>,
    );
    const instant = screen.getByRole("dialog", { name: "Instant modal" });
    expect(instant).not.toHaveClass("motion-modal");
    expect(instant).toHaveAttribute("data-confirm-dialog", "true");

    view.rerender(
      <SidePanel
        open
        title="Invite user"
        purpose="detail"
        progress="Step 1 of 2"
        onClose={onClose}
        footer={<Button>Next</Button>}
      >
        Panel content
      </SidePanel>,
    );
    const panel = screen.getByRole("dialog", { name: "Invite user" });
    expect(panel).toHaveClass("motion-panel", "w-full", "lg:max-w-md");
    expect(screen.getByText("Step 1 of 2")).toHaveAttribute("aria-live", "polite");
    expect(screen.getByRole("button", { name: "Next" })).toBeInTheDocument();
    await expectNoAxeViolations(view.container);
  });
});
