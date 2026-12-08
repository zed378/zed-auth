import { useState } from "react";
import { useCopy } from "./copy";
import styles from "./DeploymentDiagram.module.css";

type ComponentId = "proxy" | "authservice" | "postgres" | "redis";

type ComponentDetail = {
  name: string;
  summary: string;
  port: string;
  storage: string;
};

type DiagramCopy = {
  heading: string;
  introduction: string;
  selectPrompt: string;
  portLabel: string;
  storesLabel: string;
  connectionsLabel: string;
  connections: string;
  developmentNote: string;
  details: Record<ComponentId, ComponentDetail>;
};

const COPY: { en: DiagramCopy; id: DiagramCopy } = {
  en: {
    heading: "A deployment you can inspect",
    introduction: "In the supplied Compose stack, the auth service connects to PostgreSQL and Redis. For public HTTPS access, you provide and configure a TLS reverse proxy.",
    selectPrompt: "Select a component to read its details",
    portLabel: "Port",
    storesLabel: "Stores",
    connectionsLabel: "Connections",
    connections: "Client requests go through your TLS reverse proxy to the auth service. The auth service connects to PostgreSQL and Redis.",
    developmentNote: "Mailpit is omitted from this core view. Compose uses it for local email testing.",
    details: {
      proxy: {
        name: "TLS reverse proxy",
        summary: "Forwards public requests to the auth service and handles TLS. The operator provides and configures this component.",
        port: "Set by the operator; no port is defined in Compose.",
        storage: "Certificate storage and proxy configuration are managed outside this Compose stack.",
      },
      authservice: {
        name: "Auth service",
        summary: "Serves HTTP requests and connects to PostgreSQL and Redis.",
        port: "8080",
        storage: "Reads signing keys from the auth_secrets volume. Uses PostgreSQL for the database and Redis for sessions and rate-limit counters.",
      },
      postgres: {
        name: "PostgreSQL",
        summary: "Database service used by the auth service.",
        port: "5432",
        storage: "Database files persist in the postgres_data volume.",
      },
      redis: {
        name: "Redis",
        summary: "Redis service used by the auth service.",
        port: "6379",
        storage: "Sessions and rate-limit counters persist in the redis_data volume with append-only persistence enabled.",
      },
    },
  },
  id: {
    heading: "Deployment yang dapat Anda periksa",
    introduction: "Pada stack Compose yang disediakan, layanan autentikasi terhubung ke PostgreSQL dan Redis. Untuk akses HTTPS publik, Anda menyediakan dan mengatur reverse proxy TLS.",
    selectPrompt: "Pilih komponen untuk membaca detailnya",
    portLabel: "Port",
    storesLabel: "Menyimpan",
    connectionsLabel: "Koneksi",
    connections: "Permintaan klien melewati reverse proxy TLS yang Anda kelola menuju layanan autentikasi. Layanan autentikasi terhubung ke PostgreSQL dan Redis.",
    developmentNote: "Mailpit tidak ditampilkan di sini. Compose menggunakannya untuk pengujian email lokal.",
    details: {
      proxy: {
        name: "Reverse proxy TLS",
        summary: "Meneruskan permintaan publik ke layanan autentikasi dan menangani TLS. Anda menyediakan dan mengatur komponen ini.",
        port: "Ditentukan oleh operator; Compose tidak menetapkan port.",
        storage: "Penyimpanan sertifikat dan konfigurasi proxy dikelola di luar stack Compose ini.",
      },
      authservice: {
        name: "Layanan autentikasi",
        summary: "Melayani permintaan HTTP dan terhubung ke PostgreSQL serta Redis.",
        port: "8080",
        storage: "Membaca signing key dari volume auth_secrets. Menggunakan PostgreSQL sebagai database dan Redis untuk sesi serta penghitung rate limit.",
      },
      postgres: {
        name: "PostgreSQL",
        summary: "Layanan database yang digunakan oleh layanan autentikasi.",
        port: "5432",
        storage: "File database tersimpan di volume postgres_data.",
      },
      redis: {
        name: "Redis",
        summary: "Layanan Redis yang digunakan oleh layanan autentikasi.",
        port: "6379",
        storage: "Sesi dan penghitung rate limit tersimpan di volume redis_data dengan persistensi append-only yang diaktifkan.",
      },
    },
  },
};

export default function DeploymentDiagram() {
  const copy = useCopy(COPY);
  const [selected, setSelected] = useState<ComponentId>("authservice");
  const components: ComponentId[] = ["proxy", "authservice", "postgres", "redis"];
  const selectedDetail = copy.details[selected];

  return (
    <section className={styles.content} aria-labelledby="deployment-heading">
      <div className={styles.header}>
        <h2 id="deployment-heading" className={styles.heading}>{copy.heading}</h2>
        <p className={styles.introduction}>{copy.introduction}</p>
      </div>

      <div className={styles.topology} role="group" aria-label={copy.selectPrompt}>
        {components.map((id) => {
          const detail = copy.details[id];
          const detailId = `deployment-detail-${id}`;

          return (
            <button
              key={id}
              type="button"
              className={`${styles.component} ${styles[id]}`}
              aria-pressed={selected === id}
              aria-label={detail.name}
              aria-describedby={detailId}
              onClick={() => setSelected(id)}
            >
              <span className={styles.componentName}>{detail.name}</span>
              <span className={styles.portValue}>{detail.port}</span>
              <span className={styles.srOnly} id={detailId}>
                {detail.summary} {copy.portLabel}: {detail.port}. {copy.storesLabel}: {detail.storage}
              </span>
            </button>
          );
        })}
        <span className={`${styles.connector} ${styles.proxyConnector}`} aria-hidden="true" />
        <span className={`${styles.connector} ${styles.authConnector}`} aria-hidden="true" />
        <span className={styles.dataAnchor} aria-hidden="true" />
      </div>

      <div className={styles.detailPanel} aria-live="polite" aria-atomic="true">
        <h3 className={styles.detailHeading}>{selectedDetail.name}</h3>
        <p className={styles.detailSummary}>{selectedDetail.summary}</p>
        <dl className={styles.detailList}>
          <div>
            <dt>{copy.portLabel}</dt>
            <dd>{selectedDetail.port}</dd>
          </div>
          <div>
            <dt>{copy.storesLabel}</dt>
            <dd>{selectedDetail.storage}</dd>
          </div>
        </dl>
      </div>

      <p className={styles.connections}>
        <strong>{copy.connectionsLabel}:</strong> {copy.connections}
      </p>
      <p className={styles.developmentNote}>{copy.developmentNote}</p>
    </section>
  );
}
