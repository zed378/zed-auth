import Link from "@docusaurus/Link";
import Layout from "@theme/Layout";
import type { ReactNode } from "react";
import styles from "./index.module.css";

/**
 * The landing page.
 *
 * Structure from `docs/UI-UX/20` § Detailed Spec: Landing Page. Copy adapted from
 * `docs/UI-UX/21`'s blueprint, with `[Product name]` resolved to Zed Auth.
 *
 * Two rules shape what is here and what is not.
 *
 * **Nothing claims a capability that has not shipped** (`docs/UI-UX/21` § Content
 * Governance, `CLAUDE.md`). `docs/UI-UX/21`'s capabilities blueprint has four
 * cards — SSO, REST API, RBAC, policy-based access — written in the present
 * tense. Two of them are now true: Phase 1 built single sign-on and the
 * management API, and `P1-25` executed the quickstart against a running
 * deployment. The other two are still the design, labelled with the roadmap
 * phase that delivers them.
 *
 * The rule runs in both directions, which is the part that took a second
 * attempt. A card labelled "Phase 1" after Phase 1 shipped is as inaccurate as
 * one claiming a capability that does not exist — it just fails in the
 * direction nobody notices.
 *
 * **No social proof section.** `docs/UI-UX/20` is explicit: include it "only once
 * genuinely available", because "an empty or fabricated social-proof section
 * is worse than omitting it entirely". There are no users to quote.
 *
 * One primary CTA style, used consistently (`docs/UI-UX/20` § Interaction), with
 * secondary actions visually subordinate — avoiding the homepage with five
 * equally-weighted competing calls to action.
 */

interface Capability {
  title: string;
  body: string;
  /**
   * The `docs/PLAN/16` phase that delivers it, or `SHIPPED` once every task it
   * needs is done.
   *
   * Both directions are checked on every build by `scripts/check-claims.mjs`:
   * a capability still labelled with a phase whose tasks are all complete is
   * as inaccurate as one claiming to be available while they are not. The
   * first version only checked one direction, and this label is the reason it
   * had to grow the other — Phase 1 finished and the page went on describing
   * single sign-on as planned.
   */
  phase: string;
}

/** The label a shipped capability carries instead of a phase. */
export const SHIPPED = "Shipped — Phase 1";

const CAPABILITIES: Capability[] = [
  {
    title: "Single sign-on",
    body:
      "Log in once to registered OIDC applications using OAuth 2.1, " +
      "Authorization Code with PKCE, a hosted login page and tokens you " +
      "verify locally against the published key set.",
    phase: SHIPPED,
  },
  {
    title: "A complete REST API",
    body:
      "Manage organizations, projects, applications, users and the audit log " +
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
    phase: "Shipped — Phase 4",
  },
  {
    title: "Policies when roles are not enough",
    body:
      "Planned, subject to a justification gate: attribute-based policies for " +
      "rules such as department, amount limits and time of day. Not available yet.",
    phase: "Planned — Phase 4b (conditional)",
  },
];

export default function Home(): ReactNode {
  return (
    <Layout
      title="Identity and access for every app you build"
      description="Zed Auth is a self-hosted identity and access service with OIDC single sign-on, a REST management API, per-project roles and cross-organization delegation."
    >
      <header className="site-hero">
        <div className="site-container">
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
          {/* The honest status, above the fold rather than buried. `check-claims.mjs`
              pins both sentences. */}
          <p className={styles.status}>
            <strong>Status: Phases 1 to 3 are built and running.</strong>{" "}
            There is no hosted signup: run it yourself, from source.
          </p>
        </div>
      </header>

      <section className="site-section site-section--surface">
        <div className="site-container">
          <h2>Stop rebuilding login for every service.</h2>
          <p className="site-lede">
            Every new application means another login form, another user table,
            another place permissions drift out of sync. Zed Auth centralizes
            authentication and authorization for applications you connect through
            supported protocols.
          </p>
        </div>
      </section>

      <section className="site-section">
        <div className="site-container">
          <h2>What it does, and what is planned</h2>
          <p className={`site-lede ${styles.capabilityIntro}`}>
            Single sign-on, the management API and delegation are shipped.
            Attribute-based policies are planned and conditional. Social login,
            account linking and webhooks are not available yet.
          </p>
          <div className={`site-grid ${styles.capabilities}`}>
            {CAPABILITIES.map((capability) => (
              <article className="site-card" key={capability.title}>
                <h3 className="site-card__title">{capability.title}</h3>
                <p className="site-card__body">{capability.body}</p>
                <p className={`site-card__body ${styles.phase}`}>
                  <em>{capability.phase}</em>
                </p>
              </article>
            ))}
          </div>
        </div>
      </section>

      <section className="site-section site-section--surface">
        <div className="site-container">
          <h2>Connect your first application.</h2>
          <p className="site-lede">
            Follow the quickstart to register an application and run a login flow.
            Read the source to inspect the implementation.
          </p>
          {/* Restates the primary action: same label, destination and weight as the
              hero (`docs/UI-UX/20` § Detailed Spec: Landing Page). */}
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
      </section>
    </Layout>
  );
}
