import Link from "@docusaurus/Link";
import { useCopy } from "./copy";
import styles from "./Hero.module.css";
import DeploymentDiagram from "./DeploymentDiagram";

type HeroCopy = {
  heading: string;
  subheading: string;
  primaryAction: string;
  secondaryAction: string;
  statusLead: string;
  statusBody: string;
};

const COPY: { en: HeroCopy; id: HeroCopy } = {
  en: {
    heading: "One login. Every app. Full control over who can do what.",
    subheading: "Zed Auth runs on servers you manage yourself.",
    primaryAction: "Self-host guide",
    secondaryAction: "Quickstart",
    statusLead: "Status: Phases 1 to 3 are built and running.",
    statusBody: "There is no hosted signup: run it yourself, from source.",
  },
  id: {
    heading: "Satu login. Semua aplikasi. Kendali penuh atas siapa yang dapat melakukan apa.",
    subheading: "Zed Auth berjalan di server yang Anda kelola sendiri.",
    primaryAction: "Panduan self-host",
    secondaryAction: "Quickstart",
    statusLead: "Status: Fase 1 hingga 3 sudah dibuat dan berjalan.",
    statusBody: "Belum tersedia pendaftaran hosted. Anda dapat menjalankannya sendiri dari kode sumber.",
  },
};

export default function Hero() {
  const copy = useCopy(COPY);

  return (
    <section className={`landing-section ${styles.content}`} aria-labelledby="landing-title">
      <div className={styles.inner}>
        <div className={styles.intro}>
          <h1 id="landing-title" className={styles.title}>{copy.heading}</h1>
          <p className={styles.subheading}>{copy.subheading}</p>
          <div className={styles.actions}>
            <Link className={`${styles.action} ${styles.primaryAction}`} to="/docs/self-hosting">
              {copy.primaryAction}
            </Link>
            <Link className={styles.action} to="/docs/quickstart">
              {copy.secondaryAction}
            </Link>
          </div>
          <p className={styles.status}>
            <strong>{copy.statusLead}</strong> {copy.statusBody}
          </p>
        </div>
        <DeploymentDiagram />
      </div>
    </section>
  );
}
