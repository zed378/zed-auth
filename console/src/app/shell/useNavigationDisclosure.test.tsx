import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, expect, it, vi } from "vitest";
import { queryKeys } from "../../lib/api/client";
import { discloseAdvancedItems } from "./navigationDisclosure";
import { useNavigationDisclosure } from "./useNavigationDisclosure";

const org = vi.hoisted(() => ({ orgId: "a" }));
vi.mock("../../lib/org/OrgProvider", () => ({ useOrgContext: () => org }));
vi.mock("../../lib/auth/AuthProvider", () => ({ useAuth: () => ({ claims: { subject: "caller" } }) }));

afterEach(() => vi.unstubAllGlobals());

function renderDisclosure() {
  org.orgId = "a";
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData([...queryKeys.administered, "caller"], { items: [{ id: "a", roles: ["ORG_ADMIN"] }], complete: true });
  const hook = renderHook(useNavigationDisclosure, {
    wrapper: ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    ),
  });
  return { client, ...hook };
}

it("keeps a known manager's link during refetch and after both requests fail", async () => {
  let fail!: () => void;
  const pending = new Promise<void>((resolve) => { fail = resolve; });
  vi.stubGlobal("fetch", vi.fn(async () => {
    await pending;
    return Response.json({}, { status: 500 });
  }));
  const { client, result, rerender } = renderDisclosure();
  const items = [{ feature: "project-grants" }];
  const refresh = client.refetchQueries({ queryKey: queryKeys.administered });
  await waitFor(() => expect(client.isFetching()).toBe(2));
  rerender();
  expect(discloseAdvancedItems(items, result.current)).toEqual(items);
  await act(async () => { fail(); await refresh; });
  await waitFor(() => expect(client.getQueryCache().findAll().map((q) => q.state.status)).toEqual(["error", "error"]));
  rerender();
  expect(discloseAdvancedItems(items, result.current)).toEqual(items);
});

it("drops the prior org's roles and grants and skips a forbidden probe on switch", async () => {
  const fetch = vi.fn(async () => Response.json({ grants: [{ id: "g1" }] }));
  vi.stubGlobal("fetch", fetch);
  const { result, rerender } = renderDisclosure();
  await waitFor(() => expect(result.current.existingFeatures.has("project-grants")).toBe(true));
  org.orgId = "b";
  rerender();
  expect(result.current.managerRoles.size).toBe(0);
  expect(result.current.existingFeatures.size).toBe(0);
  expect(fetch).toHaveBeenCalledTimes(1);
});
