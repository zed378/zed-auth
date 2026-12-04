import { useCopy } from "./copy";
import styles from "./StatusRoadmap.module.css";

type Status = "shipped" | "unavailable" | "conditional";
type Copy = {
  heading: string;
  lede: string;
  caption: string;
  capability: string;
  status: string;
  statuses: Record<Status, string>;
  rows: Array<{ name: string; detail: string; status: Status }>;
  note: string;
};

const copy: { en: Copy; id: Copy } = {
  en: {
    heading: "What you can use today.",
    lede: "Core authentication, role-based access and selected enterprise integrations are shipped. Phase 4 is still in progress.",
    caption: "Capability availability",
    capability: "Capability and limits", status: "Status",
    statuses: { shipped: "Shipped", unavailable: "Not available yet", conditional: "Conditional" },
    rows: [
      { name: "OIDC single sign-on", detail: "Registered applications, hosted login and shared sessions.", status: "shipped" },
      { name: "REST management API and RBAC", detail: "Organizations, projects, users, roles and live authorization checks.", status: "shipped" },
      { name: "Project Grants", detail: "Delegated role management and authorization checks. Partner users cannot sign in to your applications yet.", status: "shipped" },
      { name: "SAML 2.0", detail: "Identity provider support for registered service providers. No SAML Single Logout.", status: "shipped" },
      { name: "Social login", detail: "In development; acceptance is pending.", status: "unavailable" },
      { name: "Account linking", detail: "In development; acceptance is pending.", status: "unavailable" },
      { name: "Webhooks", detail: "In development; acceptance is pending.", status: "unavailable" },
      { name: "Attribute-based policies", detail: "Phase 4b is conditional on a concrete requirement that RBAC cannot express. Not available today.", status: "conditional" },
    ],
    note: "Planned work is not a release commitment. Choose integrations based on what is shipped today.",
  },
  id: {
    heading: "Yang dapat Anda gunakan saat ini.",
    lede: "Autentikasi inti, akses berbasis peran, dan beberapa integrasi enterprise sudah tersedia. Fase 4 masih berjalan.",
    caption: "Ketersediaan kemampuan",
    capability: "Kemampuan dan batasan", status: "Status",
    statuses: { shipped: "Sudah tersedia", unavailable: "Belum tersedia", conditional: "Bersyarat" },
    rows: [
      { name: "Single sign-on OIDC", detail: "Aplikasi terdaftar, halaman login, dan sesi bersama.", status: "shipped" },
      { name: "REST management API dan RBAC", detail: "Organisasi, proyek, pengguna, peran, dan pemeriksaan otorisasi langsung.", status: "shipped" },
      { name: "Project Grants", detail: "Pengelolaan peran delegasi dan pemeriksaan otorisasi. Pengguna mitra belum dapat login ke aplikasi Anda.", status: "shipped" },
      { name: "SAML 2.0", detail: "Dukungan identity provider untuk service provider terdaftar. SAML Single Logout tidak tersedia.", status: "shipped" },
      { name: "Login sosial", detail: "Masih dikembangkan; belum lulus penerimaan.", status: "unavailable" },
      { name: "Penautan akun", detail: "Masih dikembangkan; belum lulus penerimaan.", status: "unavailable" },
      { name: "Webhook", detail: "Masih dikembangkan; belum lulus penerimaan.", status: "unavailable" },
      { name: "Kebijakan berbasis atribut", detail: "Fase 4b bergantung pada kebutuhan nyata yang tidak dapat dinyatakan dengan RBAC. Belum tersedia saat ini.", status: "conditional" },
    ],
    note: "Rencana pengembangan bukan janji rilis. Pilih integrasi berdasarkan kemampuan yang sudah tersedia saat ini.",
  },
};

export default function StatusRoadmap() {
  const text = useCopy(copy);
  return (
    <section id="status-roadmap" aria-labelledby="status-roadmap-heading" className={"landing-section landing-section--dark " + styles.content}>
      <header className={styles.intro}>
        <h2 id="status-roadmap-heading">{text.heading}</h2>
        <p>{text.lede}</p>
      </header>
      <table className={styles.table}>
        <caption>{text.caption}</caption>
        <thead><tr><th scope="col">{text.capability}</th><th scope="col">{text.status}</th></tr></thead>
        <tbody>
          {text.rows.map((row) => (
            <tr key={row.name}>
              <th scope="row"><span>{row.name}</span><p>{row.detail}</p></th>
              <td>{text.statuses[row.status]}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className={styles.note}>{text.note}</p>
    </section>
  );
}
