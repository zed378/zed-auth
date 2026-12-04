import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import {
  CollectionStateBoundary,
  ErrorState,
  FilteredEmptyState,
  InitialEmptyState,
  LoadingRegion,
  Skeleton,
} from "./states";
import { expectNoAxeViolations } from "../test/axe";

describe("shared state primitives coverage", () => {
  it("renders network and server ErrorState with actionable copy, detail and optional retry", async () => {
    const user = userEvent.setup();
    const onRetry = vi.fn();

    const view = render(
      <ErrorState kind="network" detail="Timed out after 10s." onRetry={onRetry} />,
    );
    expect(screen.getByRole("alert")).toHaveTextContent("Could not reach the service");
    expect(screen.getByRole("alert")).toHaveTextContent("Check your connection and try again.");
    expect(screen.getByText("Timed out after 10s.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Try again" }));
    expect(onRetry).toHaveBeenCalledOnce();

    view.rerender(<ErrorState kind="server" detail="Upstream 503." />);
    expect(screen.getByRole("alert")).toHaveTextContent("The request could not be completed");
    expect(screen.getByText("Upstream 503.")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Try again" })).not.toBeInTheDocument();
  });

  it("never exposes retry or detail on permission ErrorState and omits retry on validation ErrorState", () => {
    const onRetry = vi.fn();
    const view = render(
      <ErrorState kind="permission" detail="Internal policy id: p-99" onRetry={onRetry} />,
    );
    expect(screen.getByRole("alert")).toHaveTextContent("You do not have access to this");
    expect(screen.queryByText("Internal policy id: p-99")).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Try again" })).not.toBeInTheDocument();

    view.rerender(
      <ErrorState kind="validation" detail="Fix the highlighted fields." onRetry={onRetry} />,
    );
    expect(screen.getByRole("alert")).toHaveTextContent("That could not be saved");
    expect(screen.getByText("Fix the highlighted fields.")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Try again" })).not.toBeInTheDocument();
  });

  it("exposes busy live-region semantics in LoadingRegion and decorative geometry in Skeleton", async () => {
    const { container } = render(
      <LoadingRegion label="Loading audit events">
        <Skeleton className="h-6 w-full" />
      </LoadingRegion>,
    );

    const region = screen.getByText("Loading audit events").parentElement!;
    expect(region).toHaveAttribute("aria-busy", "true");
    expect(region).toHaveAttribute("aria-live", "polite");

    const skeleton = container.querySelector(".animate-pulse");
    expect(skeleton).toHaveAttribute("aria-hidden", "true");
    expect(skeleton).toHaveClass("h-6", "w-full");
    await expectNoAxeViolations(container);
  });

  it("renders InitialEmptyState and FilteredEmptyState cleanly when optional actions are omitted", () => {
    const view = render(<InitialEmptyState what="roles" />);
    expect(screen.getByRole("heading", { name: "No roles yet" })).toBeInTheDocument();
    expect(screen.queryByRole("button")).not.toBeInTheDocument();

    view.rerender(<FilteredEmptyState what="roles" />);
    expect(screen.getByRole("heading", { name: "No roles match that search" })).toBeInTheDocument();
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });

  it("hides children on empty error and gives permission denial priority over loading and failure", () => {
    const view = render(
      <CollectionStateBoundary
        loading={false}
        failed
        count={0}
        errorKind="network"
        skeleton={<span>Loading</span>}
        loadingLabel="Loading items"
        what="users"
        onRetry={vi.fn()}
      >
        <span>Mounted list</span>
      </CollectionStateBoundary>,
    );

    expect(screen.getByRole("alert")).toHaveTextContent("Could not reach the service");
    expect(screen.queryByText(/last-known data/i)).not.toBeInTheDocument();
    expect(screen.queryByText("Mounted list")).not.toBeInTheDocument();

    view.rerender(
      <CollectionStateBoundary
        loading
        failed
        count={3}
        permitted={false}
        skeleton={<span>Loading</span>}
        loadingLabel="Loading items"
        what="users"
        onRetry={vi.fn()}
      >
        <span>Secret list</span>
      </CollectionStateBoundary>,
    );

    expect(screen.getByRole("alert")).toHaveTextContent("You do not have access to this");
    expect(screen.queryByText("Secret list")).not.toBeInTheDocument();
    expect(screen.queryByText("Loading")).not.toBeInTheDocument();
  });
});
