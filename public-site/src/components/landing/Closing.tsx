import Link from "@docusaurus/Link";
import { useCopy } from "./copy";
import styles from "./Closing.module.css";

type Copy = { heading: string; body: string; primary: string; secondary: string };
const copy: { en: Copy; id: Copy } = {
  en: { heading: "Run identity on your own servers.", body: "Start with what it takes to run the service. Then connect your first application.", primary: "Self-host guide", secondary: "Quickstart" },
  id: { heading: "Jalankan layanan identitas di server Anda sendiri.", body: "Mulai dengan memahami kebutuhan operasional layanan. Lalu hubungkan aplikasi pertama Anda.", primary: "Panduan self-hosting", secondary: "Panduan cepat" },
};

export default function Closing() {
  const text = useCopy(copy);
  return (
    <section id="get-started" aria-labelledby="closing-heading" className={"landing-section landing-section--dark " + styles.content}>
      <h2 id="closing-heading">{text.heading}</h2>
      <p>{text.body}</p>
      <div className={styles.actions}>
        <Link className={styles.primary} to="/docs/self-hosting">{text.primary}</Link>
        <Link className={styles.secondary} to="/docs/quickstart">{text.secondary}</Link>
      </div>
    </section>
  );
}
