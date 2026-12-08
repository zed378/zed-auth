import Link from "@docusaurus/Link";
import { useCopy } from "./copy";
import styles from "./SecurityModel.module.css";

type Copy = {
  heading: string;
  lede: string;
  link: string;
  controls: Array<{ title: string; body: string }>;
};

const copy: { en: Copy; id: Copy } = {
  en: {
    heading: "Security starts with the boundaries.",
    lede: "A shared identity service needs clear separation, protected sign-in flows and a record of what changed.",
    link: "Read about sessions and tokens",
    controls: [
      { title: "Tenant isolation", body: "Organization data is separated at the database level. Tenant boundaries do not rely only on application checks." },
      { title: "PKCE", body: "Authorization Code sign-in requires PKCE for every client, including applications that can keep a client secret." },
      { title: "Asymmetric signing", body: "Tokens use asymmetric signatures. Your applications can verify them with published public keys." },
      { title: "Audit log", body: "Authentication events and administrative changes are recorded in an audit log, so you can review activity in your organization." },
    ],
  },
  id: {
    heading: "Keamanan dimulai dari batas yang jelas.",
    lede: "Layanan identitas bersama memerlukan pemisahan yang jelas, alur login yang terlindungi, dan catatan perubahan.",
    link: "Baca tentang sesi dan token",
    controls: [
      { title: "Isolasi tenant", body: "Data organisasi dipisahkan di tingkat basis data. Batas antar tenant tidak hanya bergantung pada pemeriksaan aplikasi." },
      { title: "PKCE", body: "Login Authorization Code mewajibkan PKCE untuk setiap client, termasuk aplikasi yang dapat menyimpan client secret." },
      { title: "Penandatanganan asimetris", body: "Token memakai tanda tangan asimetris. Aplikasi Anda dapat memverifikasinya dengan kunci publik yang diterbitkan." },
      { title: "Log audit", body: "Peristiwa autentikasi dan perubahan administratif dicatat dalam log audit agar Anda dapat meninjau aktivitas di organisasi Anda." },
    ],
  },
};

export default function SecurityModel() {
  const text = useCopy(copy);
  return (
    <section id="security-model" aria-labelledby="security-model-heading" className={"landing-section " + styles.content}>
      <header className={styles.intro}>
        <h2 id="security-model-heading">{text.heading}</h2>
        <p>{text.lede}</p>
        <Link className={styles.link} to="/docs/concepts/sessions">{text.link}</Link>
      </header>
      <dl className={styles.controls}>
        {text.controls.map((control) => (
          <div key={control.title} className={styles.control}>
            <dt>{control.title}</dt>
            <dd>{control.body}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}
