import { useEffect, useId, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useSearchParams } from "react-router-dom";

import { Badge } from "../components/Badge";
import type { Tone } from "../components/Badge";
import { Button } from "../components/Button";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { CollectionStateBoundary, Skeleton } from "../components/states";
import { api } from "../lib/api/client";
import { ApiFailure, asFailure, useMyIdentities } from "../lib/api/queries";
import { invalidateQueries, mutationInvalidations } from "../lib/api/queryPolicy";
import type { components } from "../lib/api/schema.gen";
import { authConfig } from "../lib/auth/config";

type SocialProvider = components["schemas"]["SocialProvider"];
type LinkedIdentity = components["schemas"]["LinkedIdentity"];
type LinkOutcome = "success" | "cancelled" | "conflict" | "failed";

const PROVIDER_LABELS: Record<SocialProvider, string> = {
  google: "Google",
  microsoft: "Microsoft",
  github: "GitHub",
};

const OUTCOME_MESSAGES: Record<
  LinkOutcome,
  { badge: string; tone: Tone; role: "status" | "alert"; title: string; body: string }
> = {
  success: {
    badge: "Linked",
    tone: "positive",
    role: "status",
    title: "Sign-in method linked",
    body: "Your external sign-in method was linked to your account.",
  },
  cancelled: {
    badge: "Cancelled",
    tone: "neutral",
    role: "status",
    title: "Linking cancelled",
    body: "Account linking was cancelled before it finished. Your linked sign-ins were not changed.",
  },
  conflict: {
    badge: "Already linked",
    tone: "attention",
    role: "alert",
    title: "External account already linked",
    body: "That external account is already linked to an account and could not be added here. Sign in with that account or choose a different one.",
  },
  failed: {
    badge: "Not linked",
    tone: "attention",
    role: "alert",
    title: "Could not link sign-in method",
    body: "Account linking could not be completed. Your linked sign-ins were not changed. Try again.",
  },
};

/**
 * Validates that a link-start redirect stays on the configured auth issuer
 * origin so an unexpected or tampered redirect_url can never send the browser
 * elsewhere.
 */
export function resolveTrustedIssuerRedirect(redirectUrl: string, issuer: string): string | null {
  if (redirectUrl.trim() === "") return null;

  let expected: URL;
  try {
    expected = new URL(issuer);
  } catch {
    return null;
  }
  if ((expected.protocol !== "https:" && expected.protocol !== "http:") || expected.origin === "null") {
    return null;
  }

  const isRelativePath =
    redirectUrl.startsWith("/") && !redirectUrl.startsWith("//") && !redirectUrl.startsWith("/\\");

  let target: URL;
  try {
    target = isRelativePath ? new URL(redirectUrl, expected.origin) : new URL(redirectUrl);
  } catch {
    return null;
  }

  if (target.protocol !== "https:" && target.protocol !== "http:") return null;
  if (target.origin !== expected.origin) return null;
  if (target.username !== "" || target.password !== "") return null;
  return target.href;
}

function parseLinkOutcome(raw: string | null): LinkOutcome | null {
  switch (raw) {
    case "success":
    case "cancelled":
    case "conflict":
    case "failed":
      return raw;
    default:
      return null;
  }
}

class UnlinkError extends Error {
  readonly status: number;
  readonly failure: ApiFailure | null;

  constructor(status: number, failure: ApiFailure | null, message: string) {
    super(message);
    this.name = "UnlinkError";
    this.status = status;
    this.failure = failure;
  }
}

/**
 * Linked sign-ins section in Personal Account Settings (P4-11).
 *
 * Manages external social identity links via `/v1/me/identities*`. Passkeys are
 * second factors, not primary sign-in methods, so unlinking is blocked when no
 * local password or other linked social provider remains.
 */
export function LinkedIdentitiesSection({
  orgId,
  enabled = true,
}: {
  orgId: string | null;
  enabled?: boolean;
}) {
  return <ScopedLinkedIdentities key={orgId ?? "none"} orgId={orgId} enabled={enabled} />;
}

function ScopedLinkedIdentities({
  orgId,
  enabled,
}: {
  orgId: string | null;
  enabled: boolean;
}) {
  const queryClient = useQueryClient();
  const [searchParams, setSearchParams] = useSearchParams();
  const identitiesQuery = useMyIdentities(orgId, enabled);

  const urlOutcome = parseLinkOutcome(searchParams.get("social_link"));
  const [outcome, setOutcome] = useState<LinkOutcome | null>(urlOutcome);
  if (urlOutcome !== null && urlOutcome !== outcome) {
    setOutcome(urlOutcome);
  }

  // Remove the untrusted callback parameter from the URL after capturing known outcomes.
  useEffect(() => {
    if (!searchParams.has("social_link")) return;
    setSearchParams(
      (current) => {
        if (!current.has("social_link")) return current;
        const next = new URLSearchParams(current);
        next.delete("social_link");
        return next;
      },
      { replace: true },
    );
  }, [searchParams, setSearchParams]);

  const [confirmingUnlink, setConfirmingUnlink] = useState<LinkedIdentity | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [lastMethodConflict, setLastMethodConflict] = useState<{
    provider: SocialProvider;
  } | null>(null);
  const [unlinkedNotice, setUnlinkedNotice] = useState<string | null>(null);

  const lastMethodReasonId = useId();
  const availableHeadingId = useId();

  const link = useMutation({
    mutationFn: async (provider: SocialProvider) => {
      const { data, error, response } = await api.POST("/v1/me/identities/{provider}/link", {
        params: { path: { provider } },
      });
      if (error !== undefined) throw asFailure(error, response.status);
      if (data === undefined) throw new ApiFailure("SERVER_ERROR", "The request failed.");
      return data;
    },
    onSuccess: (data, provider) => {
      const trustedTarget = resolveTrustedIssuerRedirect(data.redirect_url, authConfig().issuer);
      if (trustedTarget === null) {
        setActionError(
          `Could not start linking ${providerLabel(provider)} because the redirect address did not match your sign-in service. Try again or contact your administrator.`,
        );
        return;
      }
      window.location.assign(trustedTarget);
    },
    onError: (error, provider) => {
      setActionError(formatLinkError(error, provider));
    },
  });

  const unlink = useMutation({
    mutationFn: async (identity: LinkedIdentity) => {
      const { error, response } = await api.DELETE("/v1/me/identities/{provider}", {
        params: { path: { provider: identity.provider } },
      });
      if (error !== undefined) {
        const failure = asFailure(error, response.status);
        throw new UnlinkError(response.status, failure, failure.message);
      }
      if (!response.ok) {
        throw new UnlinkError(response.status, null, "The sign-in method could not be unlinked.");
      }
    },
    onSuccess: (_data, identity) => {
      setConfirmingUnlink(null);
      setActionError(null);
      setLastMethodConflict(null);
      setUnlinkedNotice(`${providerLabel(identity.provider)} was unlinked from your account.`);
      void invalidateQueries(queryClient, mutationInvalidations.identities(orgId));
    },
    onError: (error, identity) => {
      setConfirmingUnlink(null);
      setUnlinkedNotice(null);
      if (
        error instanceof UnlinkError &&
        (error.status === 409 || error.failure?.code === "CONFLICT")
      ) {
        setActionError(null);
        setLastMethodConflict({ provider: identity.provider });
        void invalidateQueries(queryClient, mutationInvalidations.identities(orgId));
        return;
      }
      setLastMethodConflict(null);
      setActionError(formatUnlinkError(error, identity.provider));
    },
  });

  const errorKind =
    identitiesQuery.error instanceof ApiFailure
      ? identitiesQuery.error.kind
      : identitiesQuery.error instanceof TypeError
        ? "network"
        : "server";

  const linked = identitiesQuery.data?.identities ?? [];
  const available = identitiesQuery.data?.available_providers ?? [];
  const hasPassword = identitiesQuery.data?.has_password ?? false;

  const linkedProviders = new Set(linked.map((identity) => identity.provider));
  const linkableProviders: SocialProvider[] = [];
  const seenAvailable = new Set<SocialProvider>();
  for (const provider of available) {
    if (!linkedProviders.has(provider) && !seenAvailable.has(provider)) {
      seenAvailable.add(provider);
      linkableProviders.push(provider);
    }
  }

  const isOnlyPrimaryMethod = !hasPassword && linked.length === 1;
  const remainingForDialog =
    confirmingUnlink !== null ? remainingMethodsFor(confirmingUnlink, linked, hasPassword) : [];

  const outcomeBanner = outcome !== null ? OUTCOME_MESSAGES[outcome] : null;

  return (
    <div className="flex flex-col gap-4">
      {outcomeBanner !== null ? (
        <div
          role={outcomeBanner.role}
          className="flex flex-col gap-3 rounded border border-border bg-bg-surface p-4 tablet:flex-row tablet:items-start tablet:justify-between"
        >
          <div className="flex flex-col gap-1">
            <div className="flex flex-wrap items-center gap-2">
              <Badge tone={outcomeBanner.tone}>{outcomeBanner.badge}</Badge>
              <h3 className="text-heading-3 font-medium text-text-primary">{outcomeBanner.title}</h3>
            </div>
            <p className="max-w-prose text-body text-text-secondary">{outcomeBanner.body}</p>
          </div>
          <div className="flex flex-col tablet:shrink-0">
            <Button variant="secondary" onClick={() => setOutcome(null)}>
              Dismiss
            </Button>
          </div>
        </div>
      ) : null}

      <CollectionStateBoundary
        loading={identitiesQuery.isPending}
        failed={identitiesQuery.isError}
        count={identitiesQuery.data === undefined ? 0 : 1}
        permitted={!(identitiesQuery.isError && errorKind === "permission")}
        skeleton={
          <div className="flex flex-col gap-3">
            <Skeleton className="h-20 w-full" />
            <Skeleton className="h-12 w-full" />
          </div>
        }
        loadingLabel="Loading linked sign-ins"
        what="linked sign-ins"
        onRetry={() => void identitiesQuery.refetch()}
        errorKind={errorKind === "network" ? "network" : "server"}
      >
        <div className="flex flex-col gap-4">
          {unlinkedNotice !== null ? (
            <p role="status" className="text-body text-success">
              {unlinkedNotice}
            </p>
          ) : null}

          {lastMethodConflict !== null ? (
            <div role="alert" className="rounded border border-border bg-bg-surface p-4">
              <div className="flex flex-wrap items-center gap-2">
                <Badge tone="attention">Cannot unlink</Badge>
                <h3 className="text-heading-3 font-medium text-text-primary">
                  {providerLabel(lastMethodConflict.provider)} is your last sign-in method
                </h3>
              </div>
              <p className="mt-1 max-w-prose text-body text-text-secondary">
                You need at least one primary sign-in method (a local password or another linked
                provider) to keep access to your account. Passkeys are second factors and do not
                count as a primary sign-in method.
                {linkableProviders.length > 0
                  ? " Link another provider below before unlinking this one."
                  : " Keep this sign-in method linked, or contact your administrator for help."}
              </p>
            </div>
          ) : null}

          {actionError !== null ? (
            <p role="alert" className="text-body text-text-primary">
              {actionError}
            </p>
          ) : null}

          {linked.length === 0 ? (
            <div className="rounded border border-border bg-bg-surface p-4">
              <p className="text-body font-medium text-text-primary">No linked sign-ins yet</p>
              <p className="mt-1 max-w-prose text-body text-text-secondary">
                {linkableProviders.length > 0
                  ? "Link an available external provider below to sign in with it alongside your account."
                  : "No external sign-in providers are configured or enabled for your organization."}
              </p>
            </div>
          ) : (
            <div className="flex flex-col gap-2">
              <ul aria-label="Linked external sign-ins" className="flex flex-col gap-3">
                {linked.map((identity) => (
                  <li
                    key={identity.id}
                    className="flex flex-col gap-3 rounded border border-border bg-bg-surface p-4 tablet:flex-row tablet:items-center tablet:justify-between"
                  >
                    <div className="min-w-0">
                      <p className="text-body font-medium text-text-primary">
                        {providerLabel(identity.provider)}
                      </p>
                      <p className="mt-1 text-small text-text-secondary">
                        Linked <time dateTime={identity.linked_at}>{when(identity.linked_at)}</time>
                      </p>
                    </div>
                    <div className="flex flex-col tablet:shrink-0">
                      <Button
                        variant="secondary"
                        aria-label={`Unlink ${providerLabel(identity.provider)}`}
                        aria-describedby={isOnlyPrimaryMethod ? lastMethodReasonId : undefined}
                        disabled={isOnlyPrimaryMethod || link.isPending}
                        disabledReason={
                          isOnlyPrimaryMethod
                            ? "You need at least one other primary sign-in method before unlinking this one."
                            : link.isPending
                              ? "Wait for linking to start."
                              : undefined
                        }
                        loading={
                          unlink.isPending && unlink.variables?.provider === identity.provider
                        }
                        onClick={() => {
                          setActionError(null);
                          setLastMethodConflict(null);
                          setUnlinkedNotice(null);
                          setConfirmingUnlink(identity);
                        }}
                      >
                        Unlink
                      </Button>
                    </div>
                  </li>
                ))}
              </ul>
              {isOnlyPrimaryMethod ? (
                <p id={lastMethodReasonId} className="max-w-prose text-small text-text-secondary">
                  This is your only primary sign-in method, so it cannot be unlinked. Passkeys are
                  second factors and do not count as a primary sign-in method.
                  {linkableProviders.length > 0 ? " Link another provider below first." : ""}
                </p>
              ) : null}
            </div>
          )}

          {linkableProviders.length > 0 ? (
            <div aria-labelledby={availableHeadingId} className="flex flex-col gap-2">
              <h3 id={availableHeadingId} className="text-heading-3 font-medium text-text-primary">
                Available providers
              </h3>
              <div className="flex flex-col gap-2 tablet:flex-row tablet:flex-wrap">
                {linkableProviders.map((provider) => (
                  <Button
                    key={provider}
                    variant="secondary"
                    loading={link.isPending && link.variables === provider}
                    disabled={
                      (link.isPending && link.variables !== provider) || unlink.isPending
                    }
                    disabledReason={
                      link.isPending
                        ? "Wait for the current link request to finish."
                        : unlink.isPending
                          ? "Wait for the unlink request to finish."
                          : undefined
                    }
                    onClick={() => {
                      setOutcome(null);
                      setActionError(null);
                      setLastMethodConflict(null);
                      setUnlinkedNotice(null);
                      link.mutate(provider);
                    }}
                  >
                    Link {providerLabel(provider)}
                  </Button>
                ))}
              </div>
            </div>
          ) : null}
        </div>
      </CollectionStateBoundary>

      <ConfirmDialog
        open={confirmingUnlink !== null}
        title={
          confirmingUnlink !== null
            ? `Unlink ${providerLabel(confirmingUnlink.provider)}?`
            : "Unlink sign-in method?"
        }
        verb="Unlink"
        busy={unlink.isPending}
        onCancel={() => setConfirmingUnlink(null)}
        onConfirm={() => {
          if (confirmingUnlink !== null) unlink.mutate(confirmingUnlink);
        }}
        consequence={
          confirmingUnlink !== null ? (
            <>
              <p>
                You will no longer be able to sign in with {providerLabel(confirmingUnlink.provider)}.
              </p>
              <p className="mt-2">
                {remainingForDialog.length > 0
                  ? `You will still be able to sign in using ${formatList(remainingForDialog)}.`
                  : "No other primary sign-in method remains on your account."}
              </p>
            </>
          ) : (
            <p>You will no longer be able to sign in with this provider.</p>
          )
        }
      />
    </div>
  );
}

function providerLabel(provider: SocialProvider): string {
  return PROVIDER_LABELS[provider] ?? provider;
}

function remainingMethodsFor(
  target: LinkedIdentity,
  identities: LinkedIdentity[],
  hasPassword: boolean,
): string[] {
  const remaining: string[] = [];
  if (hasPassword) {
    remaining.push("your password");
  }
  for (const identity of identities) {
    if (identity.provider !== target.provider) {
      remaining.push(providerLabel(identity.provider));
    }
  }
  return remaining;
}

function formatList(items: string[]): string {
  if (items.length <= 1) return items[0] ?? "";
  if (items.length === 2) return `${items[0]} and ${items[1]}`;
  return `${items.slice(0, -1).join(", ")}, and ${items[items.length - 1]}`;
}

function when(iso: string): string {
  const at = new Date(iso);
  return Number.isNaN(at.getTime()) ? iso : at.toLocaleString();
}

function formatLinkError(error: unknown, provider: SocialProvider): string {
  const label = providerLabel(provider);
  if (error instanceof TypeError) {
    return `Could not reach the service to link ${label}. Check your connection and try again.`;
  }
  if (error instanceof ApiFailure) {
    return `Could not start linking ${label}. ${error.message}`;
  }
  return `Could not start linking ${label}. Try again.`;
}

function formatUnlinkError(error: unknown, provider: SocialProvider): string {
  const label = providerLabel(provider);
  if (error instanceof TypeError) {
    return `Could not reach the service to unlink ${label}. Check your connection and try again.`;
  }
  if (error instanceof UnlinkError || error instanceof ApiFailure) {
    return `Could not unlink ${label}. ${error.message}`;
  }
  return `Could not unlink ${label}. Try again.`;
}
