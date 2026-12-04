import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { Table, type Column } from "./Table";
import { expectNoAxeViolations } from "../test/axe";

type Row = { id: string; name: string; owner: string };

const columns: Column<Row>[] = [
  { key: "name", header: "Name", cell: (row) => row.name },
  { key: "owner", header: "Owner", secondary: true, cell: (row) => row.owner },
];

describe("Table documented states and edge cases", () => {
  it("renders skeleton rows during loading without showing empty state even when rows are empty", () => {
    const { container } = render(
      <Table<Row>
        caption="Projects"
        columns={columns}
        rows={[]}
        rowKey={(row) => row.id}
        status="loading"
        what="projects"
        actions={() => <button type="button">Edit</button>}
      />,
    );

    const table = screen.getByRole("table", { name: "Projects" });
    expect(table).not.toHaveAttribute("aria-rowcount");
    expect(screen.queryByText(/no projects/i)).not.toBeInTheDocument();
    // 1 header row + 3 skeleton rows; 3 cells per row (2 columns + 1 actions column).
    expect(screen.getAllByRole("row")).toHaveLength(4);
    expect(container.querySelectorAll("tbody .animate-pulse")).toHaveLength(9);
    expect(screen.getByRole("columnheader", { name: "Owner" })).toHaveClass(
      "hidden",
      "desktop:table-cell",
    );
  });

  it("distinguishes initial empty state from filtered empty state and suppresses creation when filtered", async () => {
    const user = userEvent.setup();
    const onClearFilter = vi.fn();

    const view = render(
      <Table<Row>
        caption="Projects"
        columns={columns}
        rows={[]}
        rowKey={(row) => row.id}
        status="ready"
        filtered={false}
        what="projects"
        emptyAction={<button type="button">Create project</button>}
        onClearFilter={onClearFilter}
      />,
    );

    expect(screen.getByRole("heading", { name: "No projects yet" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Create project" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /clear/i })).not.toBeInTheDocument();

    view.rerender(
      <Table<Row>
        caption="Projects"
        columns={columns}
        rows={[]}
        rowKey={(row) => row.id}
        status="ready"
        filtered
        what="projects"
        emptyAction={<button type="button">Create project</button>}
        onClearFilter={onClearFilter}
      />,
    );

    expect(
      screen.getByRole("heading", { name: "No projects match that search" }),
    ).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Create project" })).not.toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Clear the search" }));
    expect(onClearFilter).toHaveBeenCalledOnce();
  });

  it("renders standalone error state without table when no stale rows exist", async () => {
    const user = userEvent.setup();
    const onRetry = vi.fn();
    render(
      <Table<Row>
        caption="Projects"
        columns={columns}
        rows={[]}
        rowKey={(row) => row.id}
        status="error"
        errorKind="network"
        what="projects"
        onRetry={onRetry}
      />,
    );

    expect(screen.queryByRole("table")).not.toBeInTheDocument();
    expect(screen.getByRole("alert")).toHaveTextContent("Could not reach the service");
    await user.click(screen.getByRole("button", { name: "Try again" }));
    expect(onRetry).toHaveBeenCalledOnce();
  });

  it("disables unavailable pagination bounds and blocks paging while busy", async () => {
    const user = userEvent.setup();
    const onCursorChange = vi.fn();
    const view = render(
      <Table<Row>
        caption="Projects"
        columns={columns}
        rows={[{ id: "p-1", name: "Billing", owner: "Ari" }]}
        rowKey={(row) => row.id}
        status="ready"
        what="projects"
        pagination={{
          previousCursor: undefined,
          nextCursor: undefined,
          onCursorChange,
        }}
      />,
    );

    const nav = screen.getByRole("navigation", { name: "Table pagination" });
    expect(within(nav).getByRole("button", { name: "Previous page" })).toBeDisabled();
    expect(within(nav).getByRole("button", { name: "Next page" })).toBeDisabled();

    view.rerender(
      <Table<Row>
        caption="Projects"
        columns={columns}
        rows={[{ id: "p-1", name: "Billing", owner: "Ari" }]}
        rowKey={(row) => row.id}
        status="ready"
        what="projects"
        pagination={{
          previousCursor: "prev",
          nextCursor: "next",
          busy: true,
          onCursorChange,
        }}
      />,
    );

    await user.click(within(nav).getByRole("button", { name: "Previous page" }));
    await user.click(within(nav).getByRole("button", { name: "Next page" }));
    expect(within(nav).getByRole("button", { name: "Previous page" })).toBeDisabled();
    expect(within(nav).getByRole("button", { name: "Next page" })).toBeDisabled();
    expect(onCursorChange).not.toHaveBeenCalled();
  });

  it("falls back to rowKey for row action labels when rowLabel is omitted", () => {
    render(
      <Table<Row>
        caption="Projects"
        columns={columns}
        rows={[{ id: "proj-42", name: "Billing", owner: "Ari" }]}
        rowKey={(row) => row.id}
        status="ready"
        what="projects"
        rowActions={[{ label: "Inspect", onSelect: () => undefined }]}
      />,
    );

    expect(screen.getByRole("group", { name: "Actions for proj-42" })).toBeInTheDocument();
  });

  it("meets axe accessibility checks across ready, loading, empty and stale-error states", async () => {
    const view = render(
      <Table<Row>
        caption="Projects"
        columns={columns}
        rows={[{ id: "p-1", name: "Billing", owner: "Ari" }]}
        rowKey={(row) => row.id}
        status="ready"
        what="projects"
        rowLabel={(row) => row.name}
        rowActions={[{ label: "Edit", onSelect: () => undefined }]}
      />,
    );
    await expectNoAxeViolations(view.container);

    view.rerender(
      <Table<Row>
        caption="Projects"
        columns={columns}
        rows={[]}
        rowKey={(row) => row.id}
        status="loading"
        what="projects"
      />,
    );
    await expectNoAxeViolations(view.container);

    view.rerender(
      <Table<Row>
        caption="Projects"
        columns={columns}
        rows={[{ id: "p-1", name: "Billing", owner: "Ari" }]}
        rowKey={(row) => row.id}
        status="error"
        what="projects"
        onRetry={() => undefined}
      />,
    );
    await expectNoAxeViolations(view.container);
  });
});
