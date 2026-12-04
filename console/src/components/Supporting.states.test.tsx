import { act, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, useLocation } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";

import {
  CopyButton,
  InlineErrorBanner,
  InlineSuccess,
  KpiCard,
  PaginationFooter,
  StepIndicator,
  Tabs,
  Toast,
} from "./Supporting";

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

function UrlSearch() {
  return <output aria-label="Search params">{useLocation().search}</output>;
}

describe("Supporting components uncovered states", () => {
  it("handles pointer selection, disabled tab refusal, invalid URL fallback and independent tab parameters", async () => {
    const user = userEvent.setup();
    render(
      <MemoryRouter initialEntries={["/?tab=unavailable&section=second"]}>
        <Tabs
          label="Primary tabs"
          items={[
            { key: "first", label: "First", content: "First body" },
            { key: "unavailable", label: "Unavailable", content: "Blocked", disabled: true },
            { key: "third", label: "Third", content: "Third body" },
          ]}
        />
        <Tabs
          label="Secondary tabs"
          parameter="section"
          items={[
            { key: "one", label: "Sec One", content: "Section one" },
            { key: "second", label: "Sec Two", content: "Section two" },
          ]}
        />
        <UrlSearch />
      </MemoryRouter>,
    );

    // Disabled URL value falls back to first enabled tab.
    expect(screen.getByRole("tab", { name: "First" })).toHaveAttribute("aria-selected", "true");
    expect(screen.getByRole("tab", { name: "First" })).toHaveAttribute("tabIndex", "0");
    expect(screen.getByRole("tab", { name: "Third" })).toHaveAttribute("tabIndex", "-1");
    expect(screen.getByRole("tab", { name: "Sec Two" })).toHaveAttribute("aria-selected", "true");

    // Disabled tab cannot be activated by click.
    await user.click(screen.getByRole("tab", { name: "Unavailable" }));
    expect(screen.getByRole("tab", { name: "First" })).toHaveAttribute("aria-selected", "true");

    // Pointer click updates only its own parameter.
    await user.click(screen.getByRole("tab", { name: "Third" }));
    expect(screen.getByLabelText("Search params")).toHaveTextContent("?tab=third&section=second");
  });

  it("renders StepIndicator without back buttons when onBack is omitted or on step 0", () => {
    const view = render(<StepIndicator steps={["Details", "Review"]} current={1} />);
    expect(screen.queryByRole("button")).not.toBeInTheDocument();

    view.rerender(<StepIndicator steps={["Details", "Review"]} current={0} onBack={() => undefined} />);
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });

  it("supports Toast manual dismiss, duration=0 opt-out, motion class and internal focus retention", () => {
    vi.useFakeTimers();
    const onDismiss = vi.fn();
    const view = render(
      <Toast onDismiss={onDismiss} duration={0}>
        Persistent notice
      </Toast>,
    );

    const toast = screen.getByRole("status").parentElement!;
    expect(toast).toHaveClass("motion-toast-enter");

    act(() => {
      vi.advanceTimersByTime(30000);
    });
    expect(onDismiss).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: "Dismiss notification" }));
    expect(onDismiss).toHaveBeenCalledOnce();

    onDismiss.mockClear();
    view.rerender(
      <Toast onDismiss={onDismiss} duration={5000}>
        Auto notice
      </Toast>,
    );
    const dismissButton = screen.getByRole("button", { name: "Dismiss notification" });
    fireEvent.focus(toast);
    // Moving focus inside the toast must not cancel the focus pause.
    fireEvent.blur(toast, { relatedTarget: dismissButton });
    act(() => {
      vi.advanceTimersByTime(10000);
    });
    expect(onDismiss).not.toHaveBeenCalled();
  });

  it("tracks CopyButton loading, unmount safety, custom label and reset on value change", async () => {
    let resolveCopy!: () => void;
    const writeText = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          resolveCopy = resolve;
        }),
    );
    Object.defineProperty(navigator, "clipboard", { configurable: true, value: { writeText } });

    const view = render(<CopyButton value="client-1" label="Copy client ID" />);
    const button = screen.getByRole("button", { name: "Copy client ID" });
    fireEvent.click(button);
    expect(button).toBeDisabled();
    expect(button).toHaveAttribute("aria-busy", "true");

    await act(async () => {
      resolveCopy();
    });
    expect(screen.getByRole("button", { name: "✓ Copied" })).toBeInTheDocument();

    // Changing value resets copied state back to idle custom label.
    view.rerender(<CopyButton value="client-2" label="Copy client ID" />);
    expect(screen.getByRole("button", { name: "Copy client ID" })).toBeInTheDocument();

    // Unmounting while a write is pending does not throw on resolution.
    fireEvent.click(screen.getByRole("button", { name: "Copy client ID" }));
    view.unmount();
    await act(async () => {
      resolveCopy();
    });
  });

  it("renders KpiCard description and linked drill-down affordance", () => {
    render(
      <MemoryRouter>
        <KpiCard label="Applications" value={7} description="Active OIDC clients" to="/projects" />
      </MemoryRouter>,
    );

    const link = screen.getByRole("link", { name: /Applications/ });
    expect(link).toHaveAttribute("href", "/projects");
    expect(link).toHaveClass("hover:bg-bg-base");
    expect(link).toHaveTextContent("Active OIDC clients");
    expect(link).toHaveTextContent("View applications →");
  });

  it("renders PaginationFooter disabled reasons, singular count and loading status", () => {
    const view = render(
      <PaginationFooter previousCursor={null} nextCursor={null} onPage={vi.fn()} count={1} />,
    );

    expect(screen.getByRole("status")).toHaveTextContent("1 result on this page");
    const prev = screen.getByRole("button", { name: "Previous" });
    const next = screen.getByRole("button", { name: "Next" });
    expect(prev).toBeDisabled();
    expect(prev).toHaveAttribute("title", "No previous page.");
    expect(next).toBeDisabled();
    expect(next).toHaveAttribute("title", "No next page.");

    view.rerender(
      <PaginationFooter previousCursor="p" nextCursor="n" onPage={vi.fn()} loading count={20} />,
    );
    expect(screen.getByRole("status")).toHaveTextContent("Loading page…");
    expect(prev).toHaveAttribute("title", "A page is loading.");
    expect(next).toHaveAttribute("title", "A page is loading.");
  });

  it("exposes alert semantics on InlineErrorBanner and status semantics on InlineSuccess", () => {
    render(
      <>
        <InlineErrorBanner message="Failed to refresh roles." onRetry={vi.fn()} retrying />
        <InlineSuccess>Saved policy.</InlineSuccess>
      </>,
    );

    expect(screen.getByRole("alert")).toHaveTextContent("Failed to refresh roles.");
    expect(screen.getByRole("button", { name: "Try again" })).toHaveAttribute("aria-busy", "true");
    const status = screen.getByRole("status");
    expect(status).toHaveTextContent("Saved policy.");
    expect(status.querySelector('[aria-hidden="true"]')).toHaveTextContent("✓");
  });
});
