import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { expect, it } from "vitest";

import { NotFoundPage } from "./NotFoundPage";

it("returns a visitor at an unknown address to the overview", async () => {
  render(<MemoryRouter initialEntries={["/missing/page"]}>
    <Routes>
      <Route path="/" element={<h1>Overview</h1>} />
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  </MemoryRouter>);
  expect(screen.getByRole("heading", { name: "Page not found" })).toBeInTheDocument();
  await userEvent.click(screen.getByRole("link", { name: "Back to the overview" }));
  expect(screen.getByRole("heading", { name: "Overview" })).toBeInTheDocument();
});
