import Link from "@docusaurus/Link";
import { useCopy } from "./copy";
import styles from "./Operations.module.css";

type Copy = { heading: string; intro: string; steps: { title: string; body: string }[]; guide: string };
const copy: { en: Copy; id: Copy } = {
  en: {
    heading: "Running it is an ongoing job.",
    intro: "You operate the service and its data. Plan recovery and updates alongside installation.",
    steps: [
      { title: "Back up", body: "Keep database backups and protect the signing and encryption keys needed to use the data. Treat key material as secrets, separately from the application image." },
      { title: "Restore", body: "Recovery needs the database and the matching keys. Test your restore procedure before relying on a backup, then verify that sign-in works." },
      { title: "Upgrade", body: "Review the change and take a backup. Apply database migrations as a separate, reviewable step before rolling out the application. Migrations do not run implicitly at startup." },
    ],
    guide: "Read the operations guidance",
  },
  id: {
    heading: "Mengoperasikan layanan adalah pekerjaan berkelanjutan.",
    intro: "Anda mengelola layanan beserta datanya. Rencanakan pemulihan dan pembaruan sejak instalasi.",
    steps: [
      { title: "Cadangkan", body: "Simpan cadangan database dan lindungi kunci penandatanganan serta enkripsi yang diperlukan untuk menggunakan data. Perlakukan kunci sebagai rahasia, terpisah dari image aplikasi." },
      { title: "Pulihkan", body: "Pemulihan memerlukan database dan kunci yang sesuai. Uji prosedur pemulihan Anda sebelum mengandalkan cadangan, lalu pastikan proses masuk berfungsi." },
      { title: "Perbarui", body: "Tinjau perubahan dan buat cadangan. Terapkan migrasi database sebagai langkah terpisah yang dapat ditinjau sebelum merilis aplikasi. Migrasi tidak berjalan otomatis saat layanan dimulai." },
    ],
    guide: "Baca panduan operasional",
  },
};

export default function Operations() {
  const text = useCopy(copy);
  return (
    <section id="operations" aria-labelledby="operations-heading" className={"landing-section landing-section--dark " + styles.content}>
      <header><h2 id="operations-heading">{text.heading}</h2><p>{text.intro}</p></header>
      <ol className={styles.steps}>
        {text.steps.map((step) => <li key={step.title}><h3>{step.title}</h3><p>{step.body}</p></li>)}
      </ol>
      <Link className={styles.link} to="/docs/self-hosting">{text.guide}</Link>
    </section>
  );
}
