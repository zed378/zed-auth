import { render } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { SilentCallbackPage } from "./SilentCallbackPage";

afterEach(() => {
  history.replaceState(null, "", "/");
  vi.restoreAllMocks();
});

it.each([
  { query: "code=sample", code: "sample", error: undefined },
  { query: "error=login_required", code: undefined, error: "login_required" },
])("relays $query only to the same origin and renders nothing", ({ query, code, error }) => {
  const post = vi.spyOn(window.parent, "postMessage").mockImplementation(() => {});
  history.replaceState(null, "", `/auth/silent?state=s1&${query}&access_token=sentinel#id_token=hidden`);
  const { container } = render(<SilentCallbackPage />);
  expect(post).toHaveBeenCalledExactlyOnceWith(
    { type: "zedauth:silent-renewal", state: "s1", code, error }, window.location.origin,
  );
  expect(container).toBeEmptyDOMElement();
});
