import Link from "@docusaurus/Link";
import Layout from "@theme/Layout";
import type { ReactNode } from "react";
import styles from "./index.module.css";

/**
 * The landing page.
 *
 * Design Read: developer-focused self-hosted identity & access landing page,
 * in an editorial-technical visual language driven by the Zed Auth tokens,
 * dial ENERGY 2 / RHYTHM 2 / MOTION 1.
 *
 * Every claim is checked on build by `scripts/check-claims.mjs` against
 * `TASKS/PROGRESS.md`: shipped cards carry `Shipped: Phase N`, conditional
 * future scope carries `Planned: Phase 4b (conditional)`, and no social-proof
 * section is fabricated (`docs/UI-UX/20`).
 */

interface Capability {
  title: string;
  body: string;
  phase: string;
  planned?: boolean;
}

/** The label a shipped capability carries instead of a phase. */
export const SHIPPED = "Shipped: Phase 1";

const CAPABILITIES: Capability[] = [
  {
    title: "Single sign-on",
    body:
      "Log in once to registered OIDC applications using OAuth 2.1, " +
      "Authorization Code with PKCE, a hosted login page, SAML 2.0 IdP, and tokens you " +
      "verify locally against the published key set.",
    phase: SHIPPED,
  },
  {
    title: "A complete REST API",
    body:
      "Manage organizations, projects, applications, users, webhooks, and the audit log " +
      "from your scripts and CI using the same REST API as the console.",
    phase: SHIPPED,
  },
  {
    title: "Roles that scale to delegation",
    body:
      "Start with per-project roles, then lend a project to a partner organization " +
      "with a fixed list of roles their administrator can assign. Authorization " +
      "checks honour those assignments; revoking the grant ends them. Partner " +
      "users cannot sign in to your applications yet, so delegated roles are not in tokens.",
    phase: "Shipped: Phase 4",
  },
  {
    title: "Policies when roles are not enough",
    body:
      "Planned, subject to a justification gate: attribute-based policies for " +
      "rules such as department, amount limits, and time of day. Not available yet.",
    phase: "Planned: Phase 4b (conditional)",
    planned: true,
  },
];

const PROTOCOL_ENDPOINTS = [
  { method: "GET", path: "/.well-known/openid-configuration", scope: "OIDC discovery" },
  { method: "GET", path: "/oauth/authorize", scope: "OAuth 2.1 + PKCE" },
  { method: "POST", path: "/oauth/token", scope: "Token & refresh rotation" },
  { method: "GET", path: "/saml/metadata", scope: "SAML 2.0 IdP metadata" },
  { method: "POST", path: "/v1/authz/check", scope: "RBAC + delegated check" },
  { method: "POST", path: "/v1/organizations/{org_id}/webhooks", scope: "Signed event webhooks" },
];

export default function Home(): ReactNode {
  const shippedCapabilities = CAPABILITIES.filter((c) => !c.planned);
  const plannedCapabilities = CAPABILITIES.filter((c) => c.planned);

  return (
    <Layout
      title="Identity and access for every app you build"
      description="Zed Auth is a self-hosted identity and access service with OIDC single sign-on, a REST management API, per-project roles and cross-organization delegation."
    >
      <header className="site-hero">
        <div className="site-container">
          <div className={styles.heroGrid}>
            <div className={styles.heroMain}>
              <h1 className="site-hero__title">
                One login. Every app. Full control over who can do what.
              </h1>
              <p className="site-hero__subtitle">
                A centralized identity and access service with single sign-on, a complete
                REST API, and role-based access control that scales from one team to
                multi-organization delegation.
              </p>
              <div className="site-cta-row">
                <Link className="button button--primary button--lg" to="/docs/quickstart">
                  Open the quickstart
                </Link>
                <Link className="button button--secondary button--lg" to="/docs">
                  Read the docs
                </Link>
              </div>
              {/* Honest status above the fold. Pinned by `check-claims.mjs`. */}
              <p className={styles.status}>
                <strong>Status: Phases 1 to 3 and core Phase 4 (delegation, SAML, webhooks) are built.</strong>{" "}
                There is no hosted signup: run it yourself, from source.
              </p>
            </div>

            <aside className={styles.protocolPanel} aria-label="Shipped protocol surface">
              <div className={styles.protocolHeader}>
                <span className={styles.protocolHeading}>Served protocol &amp; API surface</span>
                <Link className={styles.protocolLink} to="/docs/api-reference">
                  API reference
                </Link>
              </div>
              <ul className={styles.protocolList}>
                {PROTOCOL_ENDPOINTS.map((ep) => (
                  <li className={styles.protocolRow} key={ep.path}>
                    <span className={styles.protocolMethod}>{ep.method}</span>
                    <code className={styles.protocolPath}>{ep.path}</code>
                    <span className={styles.protocolScope}>{ep.scope}</span>
                  </li>
                ))}
              </ul>
            </aside>
          </div>
        </div>
      </header>

      <section className="site-section site-section--surface">
        <div className="site-container">
          <div className={styles.whyGrid}>
            <div>
              <h2>Stop rebuilding login for every service.</h2>
              <p className="site-lede">
                Every new application means another login form, another user table,
                another place permissions drift out of sync. Zed Auth centralizes
                authentication and authorization for applications you connect through
                supported protocols.
              </p>
            </div>
            <dl className={styles.guarantees}>
              <div className={styles.guaranteeItem}>
                <dt>Database-enforced tenant isolation</dt>
                <dd>
                  Every tenant table uses PostgreSQL Row-Level Security; the service
                  refuses to boot as a role that can bypass it.
                </dd>
              </div>
              <div className={styles.guaranteeItem}>
                <dt>One OpenAPI source of truth</dt>
                <dd>
                  The same OpenAPI spec generates the Go server interface, the console
                  client, and the published API reference.
                </dd>
              </div>
              <div className={styles.guaranteeItem}>
                <dt>Local cryptographic verification</dt>
                <dd>
                  Verify access tokens against published JWKS and SAML assertions
                  against published IdP metadata without round-tripping on every read.
                </dd>
              </div>
            </dl>
          </div>
        </div>
      </section>

      <section className="site-section">
        <div className="site-container">
          <h2>What it does, and what is planned</h2>
          <p className={`site-lede ${styles.capabilityIntro}`}>
            Single sign-on, the management API, delegation, SAML 2.0, and webhooks are
            shipped. Social login and account linking are in progress. Attribute-based
            policies are planned and conditional.
          </p>

          <div className={`site-grid ${styles.capabilities}`}>
            {shippedCapabilities.map((capability) => (
              <article className={`site-card ${styles.shippedCard}`} key={capability.title}>
                <p className={styles.phaseTag}>{capability.phase}</p>
                <h3 className="site-card__title">{capability.title}</h3>
                <p className="site-card__body">{capability.body}</p>
              </article>
            ))}
          </div>

          {plannedCapabilities.map((capability) => (
            <article className={`site-card ${styles.plannedCard}`} key={capability.title}>
              <div className={styles.plannedBody}>
                <p className={styles.phaseTagPlanned}>{capability.phase}</p>
                <h3 className="site-card__title">{capability.title}</h3>
                <p className="site-card__body">{capability.body}</p>
              </div>
            </article>
          ))}
        </div>
      </section>

      <section className="site-section site-section--surface">
        <div className="site-container">
          <div className={styles.closingRow}>
            <div>
              <h2>Connect your first application.</h2>
              <p className={`site-lede ${styles.closingLede}`}>
                Follow the quickstart to register an application and run a login flow.
                Read the source to inspect the implementation.
              </p>
            </div>
            <div className={`site-cta-row ${styles.finalActions}`}>
              <Link className="button button--primary button--lg" to="/docs/quickstart">
                Open the quickstart
              </Link>
              <Link
                className="button button--secondary button--lg"
                href="https://github.com/zed378/zed-auth"
              >
                Browse the source
              </Link>
            </div>
          </div>
        </div>
      </section>
    </Layout>
  );
}
