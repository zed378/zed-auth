import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams, useSearchParams } from "react-router-dom";

import { Badge, statusTone } from "../components/Badge";
import { Button } from "../components/Button";
import { ConfirmDialog } from "../components/ConfirmDialog";
import { RoleList } from "../components/RoleSourceBadge";
import { ErrorState, LoadingRegion, Skeleton } from "../components/states";
import { Table } from "../components/Table";
import type { Column } from "../components/Table";
import { api, queryKeys } from "../lib/api/client";
import { invalidateQueries, mutationInvalidations } from "../lib/api/queryPolicy";
import { asFailure, useOrgId, useProjects, useUserGrants } from "../lib/api/queries";
import { useAuth } from "../lib/auth/AuthProvider";
import { MfaTab } from "./MfaTab";
import { SessionsTab } from "./SessionsTab";

/**
 * User detail (P1-23, `docs/UI-UX/08`).
 *
 * Every tab is real: Profile (P1-23), Grants (P2-12), Multi-factor (P3-10) and
 * Sessions (P3-11). Until each shipped it was rendered as **explicitly
 * unavailable** rather than as an empty tab, because `P1-23` step 3 asks for
 * exactly that: the console must never imply a capability that is not shipped.
 * The `available` flag below stays for the next tab that arrives before its API.
 *
 * An empty "Sessions" tab and a "Sessions — arriving in Phase 3" tab look
 * similar and mean opposite things. One says this user has no sessions; the
 * other says we cannot tell you.
 */
type Tab = "profile" | "grants" | "sessions" | "mfa";

export function UserDetailPage() {
  const { userId } = useParams<{ userId: string }>();
  const orgId = useOrgId();
  // `?tab=` so a return from signing in again, or from the hosted passkey page,
  // lands on the tab the user left rather than on Profile (P3-10).
  const [search, setSearch] = useSearchParams();
  const requestedTab = search.get("tab");
  const tab: Tab = requestedTab === "mfa" || requestedTab === "grants" || requestedTab === "sessions"
    ? requestedTab
    : "profile";
  function selectTab(nextTab: Tab) {
    setSearch((current) => {
      const next = new URLSearchParams(current);
      next.set("tab", nextTab);
      return next;
    }, { preventScrollReset: true });
  }

  const user = useQuery({
    queryKey: [...queryKeys.users, orgId, "detail", userId],
    enabled: orgId !== null && userId !== undefined,
    queryFn: async () => {
      const { data, error, response } = await api.GET("/v1/organizations/{org_id}/users/{user_id}", {
        params: { path: { org_id: orgId as string, user_id: userId as string } },
      });
      if (error !== undefined) throw asFailure(error, response.status);
      return data;
    },
  });

  return (
    <>
      <nav aria-label="Breadcrumb" className="text-small text-text-secondary">
        <Link to="/users" className="underline">
          Users
        </Link>{" "}
        / <span aria-current="page">{user.isError && kindOf(user.error) === "permission"
          ? "User"
          : user.data?.email ?? "…"}</span>
      </nav>

      <h1 className="mt-2 text-heading-1 font-medium text-text-primary">
        {user.isPending ? (
          <Skeleton className="h-7 w-64" />
        ) : (
          (user.isError && kindOf(user.error) === "permission"
            ? "User details"
            : user.data?.display_name?.toString() ?? user.data?.email ?? "User")
        )}
      </h1>

      {/*
        A real tablist. Arrow-key navigation and roving tabindex are what make
        tabs usable from a keyboard; a row of buttons styled as tabs is a row
        of buttons (docs/UI-UX/13).
      */}
      <div role="tablist" aria-label="User details" className="mt-4 flex gap-1 border-b border-border">
        {(
          [
            ["profile", "Profile", true],
            ["grants", "Grants", true],
            ["sessions", "Sessions", true],
            ["mfa", "Multi-factor", true],
          ] as [Tab, string, boolean][]
        ).map(([key, label, available]) => (
          <button
            key={key}
            role="tab"
            id={`tab-${key}`}
            aria-selected={tab === key}
            aria-controls={`panel-${key}`}
            tabIndex={tab === key ? 0 : -1}
            type="button"
            onClick={() => selectTab(key)}
            onKeyDown={(event) => {
              const tabs = Array.from(event.currentTarget.parentElement?.querySelectorAll<HTMLButtonElement>('[role="tab"]:not(:disabled)') ?? []);
              const index = tabs.indexOf(event.currentTarget);
              const next = event.key === "Home" ? tabs[0] : event.key === "End" ? tabs.at(-1)
                : event.key === "ArrowRight" ? tabs[(index + 1) % tabs.length]
                : event.key === "ArrowLeft" ? tabs[(index + tabs.length - 1) % tabs.length] : undefined;
              if (!next) return;
              event.preventDefault();
              next.click();
              next.focus();
            }}
            className={`border-b-2 px-3 py-2 text-body focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent ${
              tab === key
                ? "border-accent text-text-primary"
                : "border-transparent text-text-secondary"
            }`}
          >
            {label}
            {!available ? (
              // Said in the tab itself, not only after clicking it. Somebody
              // scanning the tabs learns which are real without opening each.
              <span className="ml-1 text-small text-text-secondary">(later)</span>
            ) : null}
          </button>
        ))}
      </div>

      {([
        "profile", "grants", "sessions", "mfa",
      ] as Tab[]).map((panelTab) => (
        <div
          key={panelTab}
          id={`panel-${panelTab}`}
          role="tabpanel"
          aria-labelledby={`tab-${panelTab}`}
          hidden={tab !== panelTab}
          className="mt-4"
        >
        {tab !== panelTab ? null : tab === "profile" ? (
          <ProfileTab
            key={`${orgId ?? ""}:${userId ?? ""}:${user.isError && kindOf(user.error) === "permission"}`}
            user={user}
            orgId={orgId}
            userId={userId ?? ""}
            onChanged={() => void user.refetch()}
          />
        ) : tab === "grants" ? (
          <GrantsTab orgId={orgId} userId={userId ?? null} />
        ) : tab === "mfa" ? (
          <MfaTab orgId={orgId} userId={userId ?? ""} />
        ) : (
          <SessionsTab orgId={orgId} userId={userId ?? ""} />
        )}
        </div>
      ))}
    </>
  );
}

function ProfileTab({
  user,
  orgId,
  userId,
  onChanged,
}: {
  user: { isPending: boolean; isError: boolean; error: unknown; data?: Record<string, unknown> };
  orgId: string | null;
  userId: string;
  onChanged: () => void;
}) {
  const [confirming, setConfirming] = useState(false);
  const accessDenied = user.isError && kindOf(user.error) === "permission";
  const queryClient = useQueryClient();
  const { hasRole } = useAuth();

  const deactivate = useMutation({
    mutationFn: async () => {
      const { error } = await api.POST(
        "/v1/organizations/{org_id}/users/{user_id}/deactivate",
        { params: { path: { org_id: orgId as string, user_id: userId } } },
      );
      if (error !== undefined) throw error;
    },
    onSuccess: () => {
      void invalidateQueries(queryClient, mutationInvalidations.users(orgId));
      setConfirming(false);
      onChanged();
    },
  });

  if (user.isPending && user.data === undefined) {
    return (
      <LoadingRegion label="Loading user profile">
        <Skeleton className="h-40 w-full" />
      </LoadingRegion>
    );
  }
  if (accessDenied) return <ErrorState kind="permission" />;
  if (user.data === undefined) {
    return <ErrorState kind={user.isError ? kindOf(user.error) : "server"} onRetry={onChanged} />;
  }

  const status = String(user.data?.status ?? "");
  const deactivated = status === "deactivated";

  return (
    <>
      {user.isError ? (
        <div className="mb-4">
          <ErrorState
            kind={kindOf(user.error)}
            detail="Showing last-known profile details. Try again to refresh this user."
            onRetry={onChanged}
          />
        </div>
      ) : null}
      <dl className="grid max-w-xl grid-cols-1 gap-3 tablet:grid-cols-2">
        <Field label="Email" value={String(user.data?.email ?? "")} />
        <Field label="Username" value={stringOrDash(user.data?.username)} />
        <Field label="Display name" value={stringOrDash(user.data?.display_name)} />
        <div>
          <dt className="text-small text-text-secondary">Status</dt>
          <dd className="mt-1">
            <Badge tone={statusTone(status)}>{status}</Badge>
          </dd>
        </div>
        <Field
          label="Email address"
          value={user.data?.email_verified === true ? "Verified" : "Not asserted"}
        />
        <Field label="Created" value={String(user.data?.created_at ?? "").slice(0, 10)} />
      </dl>

      {!user.isError && hasRole("ORG_ADMIN", "ORG_OWNER", "INSTANCE_OWNER") && !deactivated ? (
        <div className="mt-6 border-t border-border pt-4">
          {/*
            `danger-text`, not a full destructive button. docs/UI-UX/07's rule:
            a destructive button must not be the visually dominant action on a
            screen where a non-destructive one is the expected path. The full
            weight belongs to the confirmation, where it is the only thing on
            the screen.
          */}
          <Button variant="danger-text" onClick={() => setConfirming(true)}>
            Deactivate this user
          </Button>
        </div>
      ) : null}

      <ConfirmDialog
        open={!user.isError && confirming}
        title="Deactivate this user?"
        verb="Deactivate"
        busy={deactivate.isPending}
        onCancel={() => setConfirming(false)}
        onConfirm={() => deactivate.mutate()}
        consequence={
          <>
            <p>
              <strong>{String(user.data?.email ?? "This user")}</strong> will not be able to sign
              in.
            </p>
            {/*
              The consequence, in plain language, and specifically the part
              people do not expect: it is not just the next login. P1-19
              revokes sessions, refresh tokens and live invitation links inside
              the request.
            */}
            <p className="mt-2">
              Every session they have open ends immediately, and any application holding a refresh
              token for them stops working at once. Any invitation or password-reset link they hold
              stops working too.
            </p>
            <p className="mt-2 text-text-secondary">
              This can be undone: reactivating them restores the account, though not their
              sessions — they sign in again.
            </p>
          </>
        }
      />
    </>
  );
}

/**
 * Every project this user has access to (P2-12 step 7).
 *
 * The card asks for this to mirror the Authorizations tab "from the same
 * components", and the reason is `docs/UI-UX/08` § Cross-Screen Requirements:
 * the role-source badge is mandatory on **every** screen showing roles. Two
 * screens rendering grants two ways is how one of them ends up without it.
 *
 * This is the read side. Granting happens on the project, because a role only
 * means anything inside one — and the Authorizations tab is where the
 * project's roles and their permission keys are in front of you.
 */
function GrantsTab({ orgId, userId }: { orgId: string | null; userId: string | null }) {
  const grants = useUserGrants(orgId, userId);
  const projects = useProjects(orgId);

  type Row = { project_id: string; role_keys: string[] };
  const rows = (grants.data ?? []) as Row[];

  const nameOf = (projectId: string) =>
    (projects.data ?? []).find((project) => project.id === projectId)?.name ?? projectId;

  const columns: Column<Row>[] = [
    {
      key: "project",
      header: "Project",
      cell: (row) => (
        <Link to={`/projects/${row.project_id}/authorizations`} className="underline">
          {nameOf(row.project_id)}
        </Link>
      ),
    },
    {
      key: "roles",
      header: "Roles",
      // Named, never counted (`docs/UI-UX/18`), each with its source.
      cell: (row) => <RoleList roleKeys={row.role_keys} />,
    },
  ];

  return (
    <>
      <Table<Row>
        caption="Projects this user has access to"
        columns={columns}
        rows={rows}
        rowKey={(row) => row.project_id}
        status={grants.isPending ? "loading" : grants.isError ? "error" : "ready"}
        errorKind={kindOf(grants.error)}
        onRetry={() => void grants.refetch()}
        what="grants"
        filtered={false}
      />
      {!grants.isPending && !grants.isError && rows.length === 0 ? (
        // The empty table already says "No grants yet". This says what that
        // MEANS, which is the thing `docs/PLAN/08` § Least Privilege makes
        // load-bearing: no grant is no access, not a default.
        <p className="mt-3 max-w-prose text-small text-text-secondary">
          This is the normal state for a new account. There is no implicit or default role, so
          until they are granted one in a project, every authorization check for them is denied.
        </p>
      ) : null}
    </>
  );
}

function Field({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <dt className="text-small text-text-secondary">{label}</dt>
      <dd className="mt-1 text-body text-text-primary">{value}</dd>
    </div>
  );
}

function stringOrDash(value: unknown): string {
  return typeof value === "string" && value !== "" ? value : "—";
}

function kindOf(error: unknown): "network" | "server" | "permission" | "validation" {
  const failure = error as { kind?: "network" | "server" | "permission" | "validation" } | null;
  return failure?.kind ?? "server";
}
