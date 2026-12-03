import { lazy, Suspense } from "react";
import { Route, Routes } from "react-router-dom";

import { RequireAuth } from "./RequireAuth";
import { routePermission } from "./permissions";
import { NotFoundPage } from "../pages/NotFoundPage";

const CallbackPage = lazy(() => import("../pages/CallbackPage").then(({ CallbackPage }) => ({ default: CallbackPage })));
const SilentCallbackPage = lazy(() => import("../pages/SilentCallbackPage").then(({ SilentCallbackPage }) => ({ default: SilentCallbackPage })));
const OverviewPage = lazy(() => import("../pages/OverviewPage").then(({ OverviewPage }) => ({ default: OverviewPage })));
const ApplicationsPage = lazy(() => import("../pages/ApplicationsPage").then(({ ApplicationsPage }) => ({ default: ApplicationsPage })));
const AuditLogPage = lazy(() => import("../pages/AuditLogPage").then(({ AuditLogPage }) => ({ default: AuditLogPage })));
const AuthorizationsPage = lazy(() => import("../pages/AuthorizationsPage").then(({ AuthorizationsPage }) => ({ default: AuthorizationsPage })));
const GrantedProjectsPage = lazy(() => import("../pages/GrantedProjectsPage").then(({ GrantedProjectsPage }) => ({ default: GrantedProjectsPage })));
const OrganizationSettingsPage = lazy(() => import("../pages/OrganizationSettingsPage").then(({ OrganizationSettingsPage }) => ({ default: OrganizationSettingsPage })));
const PoliciesPage = lazy(() => import("../pages/PoliciesPage").then(({ PoliciesPage }) => ({ default: PoliciesPage })));
const ProjectGrantsPage = lazy(() => import("../pages/ProjectGrantsPage").then(({ ProjectGrantsPage }) => ({ default: ProjectGrantsPage })));
const ProjectsPage = lazy(() => import("../pages/ProjectsPage").then(({ ProjectsPage }) => ({ default: ProjectsPage })));
const RolesPage = lazy(() => import("../pages/RolesPage").then(({ RolesPage }) => ({ default: RolesPage })));
const UserDetailPage = lazy(() => import("../pages/UserDetailPage").then(({ UserDetailPage }) => ({ default: UserDetailPage })));
const UsersPage = lazy(() => import("../pages/UsersPage").then(({ UsersPage }) => ({ default: UsersPage })));
const InstanceOrganizationsPage = lazy(() => import("../pages/InstanceOrganizationsPage").then(({ InstanceOrganizationsPage }) => ({ default: InstanceOrganizationsPage })));

function RouteLoading() {
  return (
    <main className="card" role="status" aria-live="polite">
      <h1>Loading screen</h1>
      <p>The requested screen is loading.</p>
    </main>
  );
}

/**
 * Routes, matching docs/PLAN/06-FRONTEND-ARCHITECTURE.md § Information Architecture.
 *
 * Every application route is wrapped in RequireAuth, so a route the user's
 * claims do not permit is genuinely unreachable by typing its URL rather than
 * merely absent from the navigation (docs/UI-UX/08 § Cross-Screen
 * Requirements). That is a user-experience property: the API enforces every
 * permission independently regardless (docs/PLAN/08, docs/SECURITY/02 §2-§3),
 * and a route guard is never the control.
 *
 * The two /auth routes are deliberately OUTSIDE the guard. One of them is how
 * a session is established in the first place, and guarding it would be a
 * redirect loop; the other renders nothing and exists only inside a hidden
 * iframe.
 */
export function AppRoutes() {
  return (
    <Suspense fallback={<RouteLoading />}>
      <Routes>
      <Route path="/auth/callback" element={<CallbackPage />} />
      <Route path="/auth/silent" element={<SilentCallbackPage />} />

      <Route
        path="/"
        element={
          <RequireAuth requiredRoles={routePermission("/").requiredRoles}>
            <OverviewPage />
          </RequireAuth>
        }
      />
      <Route
        path="/projects"
        element={
          <RequireAuth requiredRoles={routePermission("/projects").requiredRoles}>
            <ProjectsPage />
          </RequireAuth>
        }
      />
      <Route
        path="/projects/:projectId"
        element={
          <RequireAuth requiredRoles={routePermission("/projects/:projectId").requiredRoles}>
            <ApplicationsPage />
          </RequireAuth>
        }
      />
      <Route
        path="/projects/:projectId/roles"
        element={
          <RequireAuth requiredRoles={routePermission("/projects/:projectId/roles").requiredRoles}>
            <RolesPage />
          </RequireAuth>
        }
      />
      <Route
        path="/projects/:projectId/authorizations"
        element={
          <RequireAuth requiredRoles={routePermission("/projects/:projectId/authorizations").requiredRoles}>
            <AuthorizationsPage />
          </RequireAuth>
        }
      />
      <Route
        path="/projects/:projectId/grants"
        element={
          <RequireAuth requiredRoles={routePermission("/projects/:projectId/grants").requiredRoles}>
            <ProjectGrantsPage />
          </RequireAuth>
        }
      />
      <Route
        path="/users"
        element={
          <RequireAuth requiredRoles={routePermission("/users").requiredRoles}>
            <UsersPage />
          </RequireAuth>
        }
      />
      <Route
        path="/users/:userId"
        element={
          <RequireAuth requiredRoles={routePermission("/users/:userId").requiredRoles}>
            <UserDetailPage />
          </RequireAuth>
        }
      />
      <Route
        path="/granted-projects"
        element={
          <RequireAuth requiredRoles={routePermission("/granted-projects").requiredRoles}>
            <GrantedProjectsPage />
          </RequireAuth>
        }
      />
      <Route
        path="/policies"
        element={
          <RequireAuth requiredRoles={routePermission("/policies").requiredRoles}>
            <PoliciesPage />
          </RequireAuth>
        }
      />
      <Route
        path="/audit-log"
        element={
          <RequireAuth requiredRoles={routePermission("/audit-log").requiredRoles}>
            <AuditLogPage />
          </RequireAuth>
        }
      />
      <Route
        path="/settings"
        element={
          <RequireAuth requiredRoles={routePermission("/settings").requiredRoles}>
            <OrganizationSettingsPage />
          </RequireAuth>
        }
      />
      <Route path="/instance/organizations" element={<RequireAuth requiredRoles={routePermission("/instance/organizations").requiredRoles}><InstanceOrganizationsPage /></RequireAuth>} />
      <Route path="*" element={<NotFoundPage />} />
      </Routes>
    </Suspense>
  );
}
