import type { ReactNode } from "react";

import { ErrorState } from "../components/states";
import { useAuth } from "../lib/auth/AuthProvider";
import { SignInPage } from "../pages/SignInPage";
import type { ManagerRole } from "./permissions";
import { useManagerRoles } from "./useManagerRoles";

/**
 * A route that needs a session, and optionally a role (P1-21).
 *
 * **This is a user-experience feature, not a control.** `docs/UI-UX/08`
 * § Cross-Screen Requirements asks that a route the user's roles do not
 * permit be genuinely unreachable rather than merely hidden — which this
 * does — and `docs/PLAN/08` is equally clear that the API enforces every
 * permission independently. Somebody who edits their token, or the guard, or
 * simply calls the API directly gets refused by the server. What they do not
 * get is a console screen that renders half a page and then fails.
 */
export function RequireAuth({
  children,
  requiredRoles,
}: {
  children: ReactNode;
  /** Any one of these API manager roles is enough. */
  requiredRoles?: readonly ManagerRole[];
}) {
  const { status, error, claims } = useAuth();

  if (status === "restoring") {
    // The token lives only in memory (ADR-019), so a reload always passes
    // through here. Saying so beats a blank screen (docs/UI-UX/14).
    return (
      <main className="card" aria-busy="true">
        <h1>Loading</h1>
        <p>Checking your session.</p>
      </main>
    );
  }

  if (status === "failed") {
    return (
      <main className="card">
        <h1>Sign-in is unavailable</h1>
        <p>
          The console could not establish a session. This is a configuration or service problem
          rather than something you did.
        </p>
        {error !== null ? <p className="err">{error.code}</p> : null}
      </main>
    );
  }

  if (status === "anonymous" || claims === null) {
    return <SignInPage />;
  }

  if (!requiredRoles?.length) return <>{children}</>;
  return <RequireRole requiredRoles={requiredRoles}>{children}</RequireRole>;
}

function RequireRole({ children, requiredRoles }: { children: ReactNode; requiredRoles: readonly ManagerRole[] }) {
  const { organizations, hasRole } = useManagerRoles();
  if (organizations.isPending) {
    return (
      <div className="card" role="status" aria-busy="true">
        <h1>Loading</h1>
        <p>Checking your permissions.</p>
      </div>
    );
  }
  if (organizations.isLoadingError) {
    return (
      <ErrorState
        kind={organizations.error instanceof TypeError ? "network" : "server"}
        detail="We couldn't check your permissions."
        onRetry={() => void organizations.refetch()}
      />
    );
  }
  if (!hasRole(...requiredRoles)) {
    return (
      <div className="card">
        <h1>You do not have access to this</h1>
        <p>Your role does not allow access to this screen.</p>
      </div>
    );
  }

  return <>{children}</>;
}
