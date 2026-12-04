import { useState } from "react";
import Link from "@docusaurus/Link";
import { useCopy } from "./copy";
import styles from "./Requirements.module.css";

type Copy = {
  heading: string; intro: string; runs: string; runtime: string;
  needs: string; tools: string; setup: string; commands: string;
  copy: string; copied: string; failed: string; guide: string;
};

const copy: { en: Copy; id: Copy } = {
  en: {
    heading: "Know what you will run.",
    intro: "Start with the repository's local stack before planning your deployment.",
    runs: "What runs", runtime: "The auth service, PostgreSQL and Redis. Mailpit captures email in local development.",
    needs: "What you need", tools: "Docker with Compose, Make, and the Go toolchain specified in backend/go.mod for migrations.",
    setup: "From the repository root, start the dependencies, apply migrations, then build and start the service. Configure the migration database connection first using the self-host guide. These commands start a local development stack, not a production deployment. Then follow the guide to create the first administrator with bootstrap-admin on an empty database using the schema-owner credential.",
    commands: "Local stack commands", copy: "Copy commands", copied: "Commands copied.",
    failed: "Could not copy. Select and copy the commands below.", guide: "Read the self-host guide",
  },
  id: {
    heading: "Ketahui apa yang akan Anda jalankan.",
    intro: "Mulai dari stack lokal di repositori sebelum merencanakan deployment Anda.",
    runs: "Yang dijalankan", runtime: "Auth service, PostgreSQL, dan Redis. Mailpit menampung email saat pengembangan lokal.",
    needs: "Yang Anda perlukan", tools: "Docker dengan Compose, Make, serta toolchain Go yang ditentukan di backend/go.mod untuk migrasi.",
    setup: "Dari direktori utama repositori, jalankan dependensi, terapkan migrasi, lalu build dan jalankan layanan. Atur koneksi database untuk migrasi terlebih dahulu sesuai panduan self-hosting. Perintah ini menjalankan stack pengembangan lokal, bukan deployment produksi. Lalu ikuti panduan untuk membuat administrator pertama dengan bootstrap-admin pada database kosong menggunakan kredensial pemilik skema.",
    commands: "Perintah stack lokal", copy: "Salin perintah", copied: "Perintah telah disalin.",
    failed: "Tidak dapat menyalin. Pilih dan salin perintah di bawah ini.", guide: "Baca panduan self-hosting",
  },
};

const commands = "make up\nmake migrate-up\nmake up-all";

export default function Requirements() {
  const text = useCopy(copy);
  const [status, setStatus] = useState<"copied" | "failed" | null>(null);

  async function copyCommands() {
    setStatus(null);
    try {
      await navigator.clipboard.writeText(commands);
      setStatus("copied");
    } catch {
      setStatus("failed");
    }
  }

  return (
    <section id="requirements" aria-labelledby="requirements-heading" className={"landing-section " + styles.content}>
      <h2 id="requirements-heading">{text.heading}</h2>
      <p className={styles.intro}>{text.intro}</p>
      <div className={styles.layout}>
        <dl className={styles.requirements}>
          <div><dt>{text.runs}</dt><dd>{text.runtime}</dd></div>
          <div><dt>{text.needs}</dt><dd>{text.tools}</dd></div>
        </dl>
        <div className={styles.install}>
          <p>{text.setup}</p>
          <div className={styles.commandHeader}>
            <span id="requirements-commands">{text.commands}</span>
            <button type="button" onClick={copyCommands}>{text.copy}</button>
          </div>
          <pre aria-labelledby="requirements-commands"><code>{commands}</code></pre>
          <p role="status" className={styles.status}>{status ? text[status] : ""}</p>
          <Link className={styles.link} to="/docs/self-hosting">{text.guide}</Link>
        </div>
      </div>
    </section>
  );
}
