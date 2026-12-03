import { useEffect } from "react";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useLocation } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  LinkedIdentitiesSection,
  resolveTrustedIssuerRedirect,
} from "./LinkedIdentitiesSection";
import { AuthError } from "../lib/auth/oidc";
import { clearToken } from "../lib/auth/tokens";
import { expectNoAxeViolations } from "../test/axe";
import { renderScreen, signIn, stubApi } from "../test/harness";

vi.mock("../lib/auth/oidc", async () => {
  const actual = await vi.importActual<typeof import("../lib/auth/oidc")>("../lib/auth/oidc");
  return {
    ...actual,
    renewSilently: () => Promise.reject(new AuthError("login_required", null)),
  };
});

const googleIdentity = {
  id: "11111111-1111-1111-1111-111111111111",
  provider: "google" as const,
  linked_at: "2026-09-14T10:15:00Z",
};

const githubIdentity = {
  id: "22222222-2222-2222-2222-222222222222",
  provider: "github" as const,
  linked_at: "2026-09-15T12:30:00Z",
};

function LocationProbe({ onLocation }: { onLocation: (value: string) => void }) {
  const location = useLocation();
  useEffect(() => {
    onLocation(`${location.pathname}${location.search}`);
  }, [location, onLocation]);
  return null;
}

beforeEach(() => {
  clearToken();
  sessionStorage.clear();
  vi.stubEnv("VITE_AUTH_CLIENT_ID", "console-test-client");
  vi.stubEnv("VITE_AUTH_ISSUER", "https://auth.example.test");
  signIn();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("resolveTrustedIssuerRedirect", () => {
  const issuer = "https://auth.example.test";

  it("accepts same-origin absolute URLs and safe relative paths", () => {
    expect(
      resolveTrustedIssuerRedirect("https://auth.example.test/login/social/google/link?request=abc", issuer),
    ).toBe("https://auth.example.test/login/social/google/link?request=abc");

    expect(
      resolveTrustedIssuerRedirect("/login/social/google/link?request=abc", issuer),
    ).toBe("https://auth.example.test/login/social/google/link?request=abc");
  });

  it("refuses off-origin, protocol-relative, non-http, and malformed URLs", () => {
    for (const candidate of [
      "https://evil.example/login/social/google/link?request=abc",
      "http://auth.example.test/login/social/google/link?request=abc",
      "https://auth.example.test:8443/login/social/google/link?request=abc",
      "//evil.example/login/social/google/link",
      "/\\evil.example/login/social/google/link",
      "javascript:alert(1)",
      "data:text/html,hi",
      "https://user:pass@auth.example.test/login/social/google/link",
      "",
      "   ",
    ]) {
      expect(resolveTrustedIssuerRedirect(candidate, issuer)).toBeNull();
    }
  });
});

describe("LinkedIdentitiesSection", () => {
  it("shows a loading region while identities are loading", () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(() => new Promise<Response>(() => undefined)),
    );

    renderScreen(<LinkedIdentitiesSection orgId="org-1" />);

    expect(screen.getByText("Loading linked sign-ins")).toBeInTheDocument();
  });

  it("shows retryable network and server error states, and a non-retryable permission state", async () => {
    let attempt = 0;
    stubApi(() => {
      attempt++;
      if (attempt === 1) throw new TypeError("offline");
      if (attempt === 2) {
        return { status: 500, body: { error: { code: "INTERNAL", message: "boom" } } };
      }
      return {
        status: 200,
        body: { identities: [], available_providers: ["google"], has_password: true },
      };
    });

    const { unmount } = renderScreen(<LinkedIdentitiesSection orgId="org-1" />);
    expect(await screen.findByText("Could not reach the service")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));

    expect(await screen.findByText("The request could not be completed")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByRole("button", { name: "Link Google" })).toBeInTheDocument();
    unmount();

    stubApi(() => ({
      status: 403,
      body: { error: { code: "PERMISSION_DENIED", message: "no" } },
    }));
    renderScreen(<LinkedIdentitiesSection orgId="org-1" />);
    expect(await screen.findByText("You do not have access to this")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Try again" })).not.toBeInTheDocument();
  });

  it("renders honest empty states with and without available providers", async () => {
    stubApi(() => ({
      status: 200,
      body: { identities: [], available_providers: [], has_password: true },
    }));
    const { container, unmount } = renderScreen(<LinkedIdentitiesSection orgId="org-1" />);

    expect(await screen.findByText("No linked sign-ins yet")).toBeInTheDocument();
    expect(
      screen.getByText("No external sign-in providers are configured or enabled for your organization."),
    ).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^Link / })).not.toBeInTheDocument();
    await expectNoAxeViolations(container);
    unmount();

    stubApi(() => ({
      status: 200,
      body: { identities: [], available_providers: ["google", "github"], has_password: true },
    }));
    renderScreen(<LinkedIdentitiesSection orgId="org-1" />);

    expect(await screen.findByText("No linked sign-ins yet")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Link Google" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Link GitHub" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Link Microsoft" })).not.toBeInTheDocument();
  });

  it("lists linked providers with link time and offers link actions only for unlinked available providers", async () => {
    stubApi(() => ({
      status: 200,
      body: {
        identities: [googleIdentity],
        available_providers: ["google", "microsoft"],
        has_password: true,
      },
    }));

    const { container } = renderScreen(<LinkedIdentitiesSection orgId="org-1" />);

    const list = await screen.findByRole("list", { name: "Linked external sign-ins" });
    expect(within(list).getByText("Google")).toBeInTheDocument();
    const time = list.querySelector("time");
    expect(time).toHaveAttribute("dateTime", googleIdentity.linked_at);
    expect(within(list).getByRole("button", { name: "Unlink Google" })).toBeInTheDocument();

    // Only Microsoft is unlinked and in available_providers.
    expect(screen.getByRole("button", { name: "Link Microsoft" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Link Google" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Link GitHub" })).not.toBeInTheDocument();

    // Single-column stacking classes at phone width.
    const item = within(list).getByRole("listitem");
    expect(item.className).toContain("flex-col");

    await expectNoAxeViolations(container);
  });

  it("calls POST to start linking and navigates only to the configured auth issuer origin", async () => {
    const assign = vi.fn();
    vi.stubGlobal("location", {
      origin: window.location.origin,
      pathname: window.location.pathname,
      search: window.location.search,
      href: window.location.href,
      assign,
    });

    stubApi((url, init) => {
      if (url.endsWith("/v1/me/identities/microsoft/link") && init.method === "POST") {
        return {
          status: 200,
          body: { redirect_url: "https://auth.example.test/login/social/microsoft/link?request=req-1" },
        };
      }
      return {
        status: 200,
        body: {
          identities: [googleIdentity],
          available_providers: ["microsoft"],
          has_password: true,
        },
      };
    });

    renderScreen(<LinkedIdentitiesSection orgId="org-1" />);
    await userEvent.click(await screen.findByRole("button", { name: "Link Microsoft" }));

    await waitFor(() =>
      expect(assign).toHaveBeenCalledWith(
        "https://auth.example.test/login/social/microsoft/link?request=req-1",
      ),
    );
  });

  it("refuses to navigate when redirect_url is not on the configured auth issuer origin", async () => {
    const assign = vi.fn();
    vi.stubGlobal("location", {
      origin: window.location.origin,
      pathname: window.location.pathname,
      search: window.location.search,
      href: window.location.href,
      assign,
    });

    stubApi((url, init) => {
      if (url.endsWith("/v1/me/identities/github/link") && init.method === "POST") {
        return {
          status: 200,
          body: { redirect_url: "https://evil.example/login/social/github/link?request=steal" },
        };
      }
      return {
        status: 200,
        body: {
          identities: [],
          available_providers: ["github"],
          has_password: true,
        },
      };
    });

    renderScreen(<LinkedIdentitiesSection orgId="org-1" />);
    await userEvent.click(await screen.findByRole("button", { name: "Link GitHub" }));

    expect(await screen.findByRole("alert")).toHaveTextContent(
      /redirect address did not match your sign-in service/i,
    );
    expect(assign).not.toHaveBeenCalled();
  });

  it("shows an accessible alert when starting link fails on the server", async () => {
    stubApi((url, init) => {
      if (url.endsWith("/v1/me/identities/google/link") && init.method === "POST") {
        return {
          status: 503,
          body: { error: { code: "UNAVAILABLE", message: "Google linking is not configured." } },
        };
      }
      return {
        status: 200,
        body: {
          identities: [],
          available_providers: ["google"],
          has_password: true,
        },
      };
    });

    renderScreen(<LinkedIdentitiesSection orgId="org-1" />);
    await userEvent.click(await screen.findByRole("button", { name: "Link Google" }));

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Could not start linking Google. Google linking is not configured.",
    );
  });

  it.each([
    ["success", "status", "Sign-in method linked"],
    ["cancelled", "status", "Linking cancelled"],
    ["conflict", "alert", "External account already linked"],
    ["failed", "alert", "Could not link sign-in method"],
  ] as const)(
    "maps ?social_link=%s to an accessible banner and strips it from the URL",
    async (value, role, title) => {
      stubApi(() => ({
        status: 200,
        body: { identities: [googleIdentity], available_providers: [], has_password: true },
      }));

      let latestLocation = "";
      const { container } = renderScreen(
        <>
          <LocationProbe onLocation={(loc) => { latestLocation = loc; }} />
          <LinkedIdentitiesSection orgId="org-1" />
        </>,
        `/account?org=org-1&social_link=${value}`,
        "/account",
      );

      const banner = await screen.findByRole(role);
      expect(banner).toHaveTextContent(title);
      await waitFor(() => expect(latestLocation).toBe("/account?org=org-1"));
      // Banner stays visible after the URL parameter is removed.
      expect(screen.getByText(title)).toBeInTheDocument();
      await expectNoAxeViolations(container);

      await userEvent.click(within(banner).getByRole("button", { name: "Dismiss" }));
      expect(screen.queryByText(title)).not.toBeInTheDocument();
    },
  );

  it("ignores untrusted social_link query values without echoing them and strips them from the URL", async () => {
    stubApi(() => ({
      status: 200,
      body: { identities: [], available_providers: [], has_password: true },
    }));

    let latestLocation = "";
    const { container } = renderScreen(
      <>
        <LocationProbe onLocation={(loc) => { latestLocation = loc; }} />
        <LinkedIdentitiesSection orgId="org-1" />
      </>,
      "/account?social_link=untrusted_payload_xyz",
      "/account",
    );

    expect(await screen.findByText("No linked sign-ins yet")).toBeInTheDocument();
    await waitFor(() => expect(latestLocation).toBe("/account"));
    expect(container.textContent).not.toContain("untrusted_payload_xyz");
    expect(document.body.textContent).not.toContain("untrusted_payload_xyz");
    expect(screen.queryByRole("button", { name: "Dismiss" })).not.toBeInTheDocument();
  });

  it("confirms unlink naming remaining sign-in methods and uses danger styling only in the confirmation", async () => {
    let deleted = false;
    stubApi((url, init) => {
      if (url.endsWith("/v1/me/identities/google") && init.method === "DELETE") {
        deleted = true;
        return { status: 204, body: null };
      }
      return {
        status: 200,
        body: {
          identities: deleted ? [githubIdentity] : [googleIdentity, githubIdentity],
          available_providers: ["google", "github"],
          has_password: true,
        },
      };
    });

    const { container } = renderScreen(<LinkedIdentitiesSection orgId="org-1" />);

    const unlinkButton = await screen.findByRole("button", { name: "Unlink Google" });
    expect(unlinkButton).not.toHaveClass("bg-danger");
    expect(unlinkButton).not.toHaveClass("text-danger");

    await userEvent.click(unlinkButton);

    const dialog = screen.getByRole("dialog", { name: "Unlink Google?" });
    expect(dialog).toHaveTextContent("your password and GitHub");
    const confirmButton = within(dialog).getByRole("button", { name: "Unlink" });
    expect(confirmButton).toHaveClass("bg-danger");

    await expectNoAxeViolations(container);

    await userEvent.click(confirmButton);
    expect(await screen.findByRole("status")).toHaveTextContent("Google was unlinked from your account.");
    await waitFor(() =>
      expect(screen.queryByRole("button", { name: "Unlink Google" })).not.toBeInTheDocument(),
    );
  });

  it("allows unlinking without a local password when another linked provider remains", async () => {
    stubApi(() => ({
      status: 200,
      body: {
        identities: [googleIdentity, githubIdentity],
        available_providers: [],
        has_password: false,
      },
    }));

    renderScreen(<LinkedIdentitiesSection orgId="org-1" />);

    const unlinkButton = await screen.findByRole("button", { name: "Unlink Google" });
    expect(unlinkButton).toBeEnabled();
    await userEvent.click(unlinkButton);

    const dialog = screen.getByRole("dialog", { name: "Unlink Google?" });
    expect(dialog).toHaveTextContent("You will still be able to sign in using GitHub.");
    expect(dialog).not.toHaveTextContent("your password");
  });

  it("explains the last primary sign-in method when no password or other provider remains", async () => {
    stubApi(() => ({
      status: 200,
      body: {
        identities: [googleIdentity],
        available_providers: ["microsoft"],
        has_password: false,
      },
    }));

    const { container } = renderScreen(<LinkedIdentitiesSection orgId="org-1" />);

    const unlinkButton = await screen.findByRole("button", { name: "Unlink Google" });
    expect(unlinkButton).toBeDisabled();
    expect(unlinkButton).toHaveAttribute("aria-describedby");
    expect(screen.getByText(/Passkeys are second factors and do not count as a primary sign-in method/)).toBeInTheDocument();
    await expectNoAxeViolations(container);
  });

  it("handles 409 last-method conflict on unlink with recovery guidance and refreshes identities", async () => {
    let deleteAttempted = false;
    stubApi((url, init) => {
      if (url.endsWith("/v1/me/identities/google") && init.method === "DELETE") {
        deleteAttempted = true;
        return {
          status: 409,
          body: { error: { code: "CONFLICT", message: "Cannot remove the last primary sign-in method." } },
        };
      }
      return {
        status: 200,
        body: {
          identities: [googleIdentity],
          available_providers: ["microsoft"],
          has_password: !deleteAttempted,
        },
      };
    });

    const { container } = renderScreen(<LinkedIdentitiesSection orgId="org-1" />);

    await userEvent.click(await screen.findByRole("button", { name: "Unlink Google" }));
    const dialog = screen.getByRole("dialog", { name: "Unlink Google?" });
    expect(dialog).toHaveTextContent("your password");

    await userEvent.click(within(dialog).getByRole("button", { name: "Unlink" }));

    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("Google is your last sign-in method");
    expect(alert).toHaveTextContent("Passkeys are second factors and do not count as a primary sign-in method.");
    expect(alert).toHaveTextContent("Link another provider below before unlinking this one.");
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    await waitFor(() =>
      expect(screen.getByRole("button", { name: "Unlink Google" })).toBeDisabled(),
    );
    await expectNoAxeViolations(container);
  });
});
