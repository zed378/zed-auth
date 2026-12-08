import Link from "@docusaurus/Link";
import { useCopy } from "./copy";
import styles from "./ProjectNote.module.css";

type Copy = { heading: string; purpose: string; state: string; about: string; source: string };
const copy: { en: Copy; id: Copy } = {
  en: {
    heading: "A project you can inspect.",
    purpose: "This project brings sign-in and access control into one service you can run yourself. Applications share an identity system, while you keep responsibility for the instance and its data.",
    state: "It is still in development. Single sign-on, the management API, roles, MFA, Project Grants and SAML are built. Social sign-in and webhooks remain in development; attribute-based policies are planned and conditional.",
    about: "About the project", source: "Browse the source on GitHub",
  },
  id: {
    heading: "Proyek yang dapat Anda pelajari.",
    purpose: "Proyek ini menyatukan proses masuk dan kontrol akses dalam satu layanan yang dapat Anda jalankan sendiri. Aplikasi berbagi sistem identitas, sementara Anda tetap bertanggung jawab atas instance dan datanya.",
    state: "Proyek ini masih dalam pengembangan. Single sign-on, management API, role, MFA, Project Grants, dan SAML sudah dibangun. Social sign-in dan webhook masih dikembangkan; kebijakan berbasis atribut masih berupa rencana bersyarat.",
    about: "Tentang proyek", source: "Lihat kode sumber di GitHub",
  },
};

export default function ProjectNote() {
  const text = useCopy(copy);
  return (
    <section id="project-note" aria-labelledby="project-note-heading" className={"landing-section " + styles.content}>
      <div className={styles.note}>
        <h2 id="project-note-heading">{text.heading}</h2>
        <p className={styles.purpose}>{text.purpose}</p>
        <p>{text.state}</p>
        <div className={styles.links}><Link to="/about">{text.about}</Link><a href="https://github.com/zed378/zed-auth">{text.source}</a></div>
      </div>
    </section>
  );
}
