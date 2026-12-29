import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { MemoryRouter, Route, Routes, useLocation } from "react-router-dom";
import { AuthProvider, useAuth } from "../lib/auth/AuthProvider";
import { beginLogin, completeLogin, type Config } from "../lib/auth/oidc";
import { clearToken, storeToken } from "../lib/auth/tokens";
import { OrgProvider } from "../lib/org/OrgProvider";
import { CallbackPage } from "../pages/CallbackPage";
import { RequireAuth } from "./RequireAuth";

const config: Config = { issuer: location.origin, clientId: "console", redirectUri: location.origin + "/auth/callback", silentRedirectUri: location.origin + "/auth/silent", scope: "openid" };
const destination = "/projects/p-1/roles?org=other&filter=admin#assignments";
const token = "header." + btoa(JSON.stringify({ sub: "user", org_id: "home" })) + ".signature";
beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console");
  vi.stubGlobal("fetch", vi.fn(async (request: Request) => {
    if (request instanceof Request && new URL(request.url).pathname === "/v1/me/organizations") {
      return Response.json({ organizations: [{ id: "other", name: "Other", roles: ["ORG_OWNER"] }] });
    }
    return Response.json({ access_token: token, expires_in: 300 });
  }));
});
afterEach(() => {
  clearToken();
  sessionStorage.clear();
  window.history.replaceState(null, "", "/");
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
});
async function answerRenewal(error?: string) {
  await waitFor(() => expect(document.querySelector("iframe")).not.toBeNull());
  const state = new URL(document.querySelector("iframe")!.src).searchParams.get("state");
  await act(async () => {
    window.dispatchEvent(new MessageEvent("message", { origin: location.origin,
      data: { type: "zedauth:silent-renewal", state, ...(error ? { error } : { code: "renewed" }) } }));
  });
}
function Destination() {
  const here = useLocation();
  const { renew } = useAuth();
  return <><p>{here.pathname + here.search + here.hash}</p><button onClick={() => void renew()}>Renew</button></>;
}
function App({ entry = destination }: { entry?: string }) {
  return <QueryClientProvider client={new QueryClient()}><MemoryRouter initialEntries={[entry]}><AuthProvider><OrgProvider><Routes>
    <Route path="/auth/callback" element={<CallbackPage />} />
    <Route path="*" element={<RequireAuth requiredRoles={["ORG_OWNER"]}><Destination /></RequireAuth>} />
  </Routes></OrgProvider></AuthProvider></MemoryRouter></QueryClientProvider>;
}
it("keeps the full deep link across startup renewal, mid-session renewal and refresh", async () => {
  window.history.replaceState(null, "", destination);
  const view = render(<App />);
  expect(screen.getByText("Checking your session.")).toBeInTheDocument();
  await answerRenewal();
  expect(await screen.findByText(destination)).toBeInTheDocument();
  await act(async () => { screen.getByRole("button", { name: "Renew" }).click(); });
  await answerRenewal();
  expect(screen.getByText(destination)).toBeInTheDocument();
  view.unmount();
  clearToken();
  render(<App />);
  await answerRenewal();
  expect(await screen.findByText(destination)).toBeInTheDocument();
});
it("restores the destination after failed renewal and an interactive callback page load", async () => {
  storeToken(token, 300);
  const view = render(<App />);
  await screen.findByText(destination);
  await act(async () => { screen.getByRole("button", { name: "Renew" }).click(); });
  await answerRenewal("login_required");
  expect(await screen.findByRole("heading", { name: "Sign in" })).toBeInTheDocument();
  const url = new URL(await beginLogin(config, destination));
  view.unmount();
  clearToken();
  const callback = "/auth/callback?code=interactive&state=" + url.searchParams.get("state");
  window.history.replaceState(null, "", callback);
  render(<App entry={callback} />);
  expect(await screen.findByText(destination)).toBeInTheDocument();
  expect(document.querySelector("iframe")).toBeNull();
  expect(sessionStorage.getItem("zedauth.console.pending")).toBeNull();
});
it.each(["https://evil.example/steal", "//evil.example", "/\\evil.example", "javascript:alert(1)", "/auth/callback", "/projects/../auth/silent", "/%61uth/callback", "/%2f%2fevil.example", "/users\n/../../auth/callback"])("rejects unsafe persisted destination %s", async (returnTo) => {
  const url = new URL(await beginLogin(config, "/users"));
  const pending = JSON.parse(sessionStorage.getItem("zedauth.console.pending")!);
  sessionStorage.setItem("zedauth.console.pending", JSON.stringify({ ...pending, returnTo }));
  await expect(completeLogin(config, "?code=ok&state=" + url.searchParams.get("state"))).resolves.toEqual({ returnTo: "/" });
});
it.each(["/users?search=jane%20doe", "/audit-log?actor=a%2Fb#row%202"])("keeps an ordinary encoded query in %s", async (returnTo) => {
  const url = new URL(await beginLogin(config, returnTo));
  await expect(completeLogin(config, "?code=ok&state=" + url.searchParams.get("state"))).resolves.toEqual({ returnTo });
});
function Status() {
  return <p>status {useAuth().status}</p>;
}
it("leaves the loading state when the callback exchange is refused", async () => {
  const callback = "/auth/callback?code=stolen&state=wrong";
  window.history.replaceState(null, "", callback);
  render(<MemoryRouter initialEntries={[callback]}><AuthProvider><CallbackPage /><Status /></AuthProvider></MemoryRouter>);
  expect(await screen.findByText("status anonymous")).toBeInTheDocument();
});
it("refuses a mismatched callback state before exchanging a code", async () => {
  await beginLogin(config, destination);
  await expect(completeLogin(config, "?code=stolen&state=wrong")).rejects.toMatchObject({ code: "invalid_state" });
  expect(fetch).not.toHaveBeenCalled();
});
