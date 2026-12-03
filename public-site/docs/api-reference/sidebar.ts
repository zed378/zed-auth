import type { SidebarsConfig } from "@docusaurus/plugin-content-docs";

const sidebar: SidebarsConfig = {
  apisidebar: [
    {
      type: "doc",
      id: "api-reference/zed-auth-management-api",
    },
    {
      type: "category",
      label: "Discovery",
      link: {
        type: "doc",
        id: "api-reference/discovery",
      },
      items: [
        {
          type: "doc",
          id: "api-reference/social-login-start",
          label: "Start hosted social sign-in",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/social-link-start",
          label: "Start hosted authenticated social account linking",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/social-login-callback",
          label: "Complete a hosted social provider callback",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/get-open-id-configuration",
          label: "OpenID Provider configuration",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/get-jwks",
          label: "JSON Web Key Set",
          className: "api-method get",
        },
      ],
    },
    {
      type: "category",
      label: "Operations",
      link: {
        type: "doc",
        id: "api-reference/operations",
      },
      items: [
        {
          type: "doc",
          id: "api-reference/get-liveness",
          label: "Liveness probe",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/get-readiness",
          label: "Readiness probe",
          className: "api-method get",
        },
      ],
    },
    {
      type: "category",
      label: "OAuth",
      items: [
        {
          type: "doc",
          id: "api-reference/authorize",
          label: "Authorization endpoint (authorization code + PKCE)",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/token",
          label: "Token endpoint",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/logout",
          label: "End session (RP-Initiated Logout 1.0)",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/logout-confirm",
          label: "Confirm sign-out",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/introspect",
          label: "Token introspection (RFC 7662)",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/revoke",
          label: "Token revocation (RFC 7009)",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/userinfo",
          label: "UserInfo endpoint",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/userinfo-post",
          label: "UserInfo endpoint (POST)",
          className: "api-method post",
        },
      ],
    },
    {
      type: "category",
      label: "SAML",
      items: [
        {
          type: "doc",
          id: "api-reference/saml-initiate",
          label: "Identity-provider-initiated sign-on",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/saml-metadata",
          label: "SAML 2.0 Identity Provider metadata",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/saml-sso-redirect",
          label: "SAML single sign-on (HTTP-Redirect binding)",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/saml-sso-post",
          label: "SAML single sign-on (HTTP-POST binding)",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/saml-single-logout-redirect",
          label: "SAML Single Logout on HTTP-Redirect — deliberately unsupported",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/saml-single-logout",
          label: "SAML Single Logout — deliberately unsupported",
          className: "api-method post",
        },
      ],
    },
    {
      type: "category",
      label: "Organizations",
      items: [
        {
          type: "doc",
          id: "api-reference/list-administered-organizations",
          label: "List the organizations the caller administers",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/list-organizations",
          label: "List organizations",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/create-organization",
          label: "Create an organization",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/get-organization",
          label: "Read an organization",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/update-organization",
          label: "Update an organization",
          className: "api-method patch",
        },
        {
          type: "doc",
          id: "api-reference/delete-organization",
          label: "Delete an organization",
          className: "api-method delete",
        },
        {
          type: "doc",
          id: "api-reference/get-mfa-impact",
          label: "How many members would be affected by requiring two-step verification",
          className: "api-method get",
        },
      ],
    },
    {
      type: "category",
      label: "Account",
      items: [
        {
          type: "doc",
          id: "api-reference/get-me",
          label: "Read the caller's own account",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/change-my-password",
          label: "Change the caller's password",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/list-my-identities",
          label: "Read the caller's linked social identities",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/start-my-identity-link",
          label: "Start linking a social provider to the caller's account",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/unlink-my-identity",
          label: "Unlink a social provider from the caller's account",
          className: "api-method delete",
        },
      ],
    },
    {
      type: "category",
      label: "MFA",
      items: [
        {
          type: "doc",
          id: "api-reference/get-my-mfa",
          label: "Read the caller's second factors",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/begin-my-totp-enrolment",
          label: "Begin enrolling an authenticator app",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/confirm-my-totp-enrolment",
          label: "Confirm an authenticator app with a code",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/remove-my-factor",
          label: "Remove one of the caller's factors",
          className: "api-method delete",
        },
        {
          type: "doc",
          id: "api-reference/regenerate-my-recovery-codes",
          label: "Replace the caller's recovery codes",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/get-user-mfa",
          label: "Read a member's second factors",
          className: "api-method get",
        },
      ],
    },
    {
      type: "category",
      label: "Sessions",
      items: [
        {
          type: "doc",
          id: "api-reference/list-my-sessions",
          label: "List the caller's sign-in sessions",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/revoke-my-session",
          label: "End one of the caller's sessions",
          className: "api-method delete",
        },
        {
          type: "doc",
          id: "api-reference/revoke-my-other-sessions",
          label: "End every session but the current one",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/list-user-sessions",
          label: "List a member's sign-in sessions",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/revoke-user-session",
          label: "End one of a member's sessions",
          className: "api-method delete",
        },
      ],
    },
    {
      type: "category",
      label: "Authorization",
      items: [
        {
          type: "doc",
          id: "api-reference/check-authorization",
          label: "Ask whether a subject may perform an action",
          className: "api-method post",
        },
      ],
    },
    {
      type: "category",
      label: "Grants",
      items: [
        {
          type: "doc",
          id: "api-reference/list-user-grants",
          label: "List a user's roles, per project",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/grant-roles-to-user",
          label: "Grant roles in a project",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/replace-user-grant",
          label: "Replace a user's roles in a project",
          className: "api-method patch",
        },
        {
          type: "doc",
          id: "api-reference/revoke-user-grant",
          label: "Revoke a user's access to a project",
          className: "api-method delete",
        },
      ],
    },
    {
      type: "category",
      label: "Projects",
      items: [
        {
          type: "doc",
          id: "api-reference/list-projects",
          label: "List an organization's projects",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/create-project",
          label: "Create a project",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/get-project",
          label: "Read a project",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/update-project",
          label: "Rename a project",
          className: "api-method patch",
        },
        {
          type: "doc",
          id: "api-reference/delete-project",
          label: "Delete a project",
          className: "api-method delete",
        },
      ],
    },
    {
      type: "category",
      label: "Roles",
      items: [
        {
          type: "doc",
          id: "api-reference/list-roles",
          label: "List a project's roles",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/create-role",
          label: "Define a role",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/get-role",
          label: "Read a role",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/update-role",
          label: "Change a role's label or permissions",
          className: "api-method patch",
        },
        {
          type: "doc",
          id: "api-reference/delete-role",
          label: "Delete a role",
          className: "api-method delete",
        },
      ],
    },
    {
      type: "category",
      label: "Project Grants",
      items: [
        {
          type: "doc",
          id: "api-reference/list-project-grants",
          label: "List the grants that delegate this project",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/create-project-grant",
          label: "Delegate this project to another organization",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/get-project-grant",
          label: "Read a grant",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/revoke-project-grant",
          label: "Revoke a grant",
          className: "api-method delete",
        },
        {
          type: "doc",
          id: "api-reference/list-received-project-grants",
          label: "List the Project Grants made to this organization",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/list-delegated-user-grants",
          label: "List the roles assigned through a received grant",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/assign-delegated-roles",
          label: "Assign delegated roles to one of this organization's users",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/replace-delegated-roles",
          label: "Replace a user's delegated roles",
          className: "api-method patch",
        },
        {
          type: "doc",
          id: "api-reference/remove-delegated-roles",
          label: "Remove a user's delegated roles",
          className: "api-method delete",
        },
        {
          type: "doc",
          id: "api-reference/list-project-grant-owners",
          label: "List who may assign a received grant's roles",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/assign-project-grant-owner",
          label: "Make one of this organization's users an owner of a received grant",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/remove-project-grant-owner",
          label: "Remove an owner of a received grant",
          className: "api-method delete",
        },
      ],
    },
    {
      type: "category",
      label: "Applications",
      items: [
        {
          type: "doc",
          id: "api-reference/list-applications",
          label: "List a project's applications",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/create-application",
          label: "Register an application",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/get-application",
          label: "Read an application",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/update-application",
          label: "Update an application",
          className: "api-method patch",
        },
        {
          type: "doc",
          id: "api-reference/delete-application",
          label: "Delete an application",
          className: "api-method delete",
        },
        {
          type: "doc",
          id: "api-reference/rotate-application-secret",
          label: "Issue a new client secret",
          className: "api-method post",
        },
      ],
    },
    {
      type: "category",
      label: "Users",
      items: [
        {
          type: "doc",
          id: "api-reference/list-users",
          label: "List an organization's users",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/create-user",
          label: "Invite a user",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/get-user",
          label: "Read a user",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/update-user",
          label: "Update a user's profile",
          className: "api-method patch",
        },
        {
          type: "doc",
          id: "api-reference/deactivate-user",
          label: "Deactivate a user",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/reactivate-user",
          label: "Reactivate a user",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/reset-user-password",
          label: "Send a password-reset link",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/reset-user-mfa",
          label: "Clear a user's two-step verification",
          className: "api-method post",
        },
      ],
    },
    {
      type: "category",
      label: "Audit",
      items: [
        {
          type: "doc",
          id: "api-reference/list-events",
          label: "Read the audit log",
          className: "api-method get",
        },
      ],
    },
    {
      type: "category",
      label: "Webhooks",
      items: [
        {
          type: "doc",
          id: "api-reference/list-webhook-endpoints",
          label: "List webhook endpoints",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/create-webhook-endpoint",
          label: "Create a webhook endpoint",
          className: "api-method post",
        },
        {
          type: "doc",
          id: "api-reference/get-webhook-endpoint",
          label: "Get a webhook endpoint",
          className: "api-method get",
        },
        {
          type: "doc",
          id: "api-reference/update-webhook-endpoint",
          label: "Update a webhook endpoint",
          className: "api-method patch",
        },
        {
          type: "doc",
          id: "api-reference/delete-webhook-endpoint",
          label: "Delete a webhook endpoint",
          className: "api-method delete",
        },
        {
          type: "doc",
          id: "api-reference/list-webhook-deliveries",
          label: "List webhook deliveries",
          className: "api-method get",
        },
      ],
    },
  ],
};

export default sidebar.apisidebar;
