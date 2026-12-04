import { useCopy } from "./copy";
import styles from "./SelfHostFaq.module.css";

type Copy = { heading: string; items: { question: string; answer: string }[] };
const copy: { en: Copy; id: Copy } = {
  en: {
    heading: "Before you self-host.",
    items: [
      { question: "What is the licence?", answer: "Apache-2.0. The source is available in the public repository, with the licence terms included." },
      { question: "Is there a hosted service or a signup?", answer: "No. You deploy and operate your own instance. There is no hosted service to sign up for." },
      { question: "Is paid support available?", answer: "No paid support offering is available. Use the public documentation and repository issues for project questions and bug reports. There is no promised response time." },
      { question: "Can I scale it horizontally?", answer: "Horizontal scale-out verification is still planned. The local Compose stack is a starting point for development, not evidence of production capacity. No verified capacity or high-availability guarantee is published here." },
      { question: "Can I create the first administrator myself?", answer: "The first organization and administrator currently require database access. After the initial setup, use the management API or console. Read the self-host guide before starting." },
    ],
  },
  id: {
    heading: "Sebelum Anda melakukan self-hosting.",
    items: [
      { question: "Apa lisensinya?", answer: "Apache-2.0. Kode sumber tersedia di repositori publik, beserta ketentuan lisensinya." },
      { question: "Apakah ada layanan hosted atau pendaftaran?", answer: "Tidak. Anda men-deploy dan mengoperasikan instance sendiri. Tidak ada pendaftaran untuk layanan hosted." },
      { question: "Apakah tersedia dukungan berbayar?", answer: "Belum ada layanan dukungan berbayar. Gunakan dokumentasi publik dan issue repositori untuk pertanyaan proyek serta laporan bug. Tidak ada waktu respons yang dijanjikan." },
      { question: "Bisakah saya melakukan scaling horizontal?", answer: "Verifikasi scale-out horizontal masih direncanakan. Stack Compose lokal adalah titik awal pengembangan, bukan bukti kapasitas produksi. Tidak ada kapasitas terverifikasi atau jaminan high availability yang dipublikasikan di sini." },
      { question: "Bisakah saya membuat administrator pertama sendiri?", answer: "Organisasi dan administrator pertama saat ini memerlukan akses database. Setelah penyiapan awal, gunakan management API atau console. Baca panduan self-hosting sebelum Anda mulai." },
    ],
  },
};

export default function SelfHostFaq() {
  const text = useCopy(copy);
  return (
    <section id="self-host-faq" aria-labelledby="self-host-faq-heading" className={"landing-section " + styles.content}>
      <h2 id="self-host-faq-heading">{text.heading}</h2>
      <div className={styles.questions}>
        {text.items.map((item) => <details key={item.question}><summary>{item.question}</summary><p>{item.answer}</p></details>)}
      </div>
    </section>
  );
}
