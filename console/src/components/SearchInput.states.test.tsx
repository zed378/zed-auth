import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter, useLocation } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";

import { ScopedSearchInput, SearchInput } from "./SearchInput";

function SearchUrl() {
  return <output aria-label="Search URL">{useLocation().search}</output>;
}

describe("SearchInput shortcut guards and scoped URL params", () => {
  it("ignores modified or IME-composing Ctrl+K and selects existing text on global shortcut", () => {
    render(
      <SearchInput
        label="Search console"
        variant="global"
        query="Acme"
        onQueryChange={vi.fn()}
        onSearch={vi.fn()}
      />,
    );

    const input = screen.getByRole("searchbox", { name: "Search console" }) as HTMLInputElement;

    fireEvent.keyDown(window, { key: "k", ctrlKey: true, shiftKey: true });
    expect(input).not.toHaveFocus();

    fireEvent.keyDown(window, { key: "k", ctrlKey: true, altKey: true });
    expect(input).not.toHaveFocus();

    const composingEvent = new KeyboardEvent("keydown", {
      key: "k",
      ctrlKey: true,
      isComposing: true,
      cancelable: true,
    });
    window.dispatchEvent(composingEvent);
    expect(composingEvent.defaultPrevented).toBe(false);
    expect(input).not.toHaveFocus();

    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    expect(input).toHaveFocus();
    expect(input.selectionStart).toBe(0);
    expect(input.selectionEnd).toBe("Acme".length);
  });

  it("does not bind Ctrl+K or expose shortcut metadata on the scoped variant", () => {
    render(
      <SearchInput
        label="Search projects"
        variant="scoped"
        query=""
        onQueryChange={vi.fn()}
        onSearch={vi.fn()}
      />,
    );

    const input = screen.getByRole("searchbox", { name: "Search projects" });
    expect(input).not.toHaveAttribute("aria-keyshortcuts");
    expect(screen.queryByText(/Ctrl/)).not.toBeInTheDocument();

    const event = new KeyboardEvent("keydown", { key: "k", ctrlKey: true, cancelable: true });
    window.dispatchEvent(event);
    expect(event.defaultPrevented).toBe(false);
    expect(input).not.toHaveFocus();
  });

  it("supports a custom queryParam in ScopedSearchInput without disturbing other parameters", () => {
    render(
      <MemoryRouter initialEntries={["/?search=billing&status=active"]}>
        <ScopedSearchInput label="Filter projects" queryParam="search" onSearch={vi.fn()} />
        <SearchUrl />
      </MemoryRouter>,
    );

    const input = screen.getByRole("searchbox", { name: "Filter projects" });
    expect(input).toHaveValue("billing");

    fireEvent.change(input, { target: { value: "auth" } });
    expect(screen.getByLabelText("Search URL")).toHaveTextContent("?search=auth&status=active");
  });
});
