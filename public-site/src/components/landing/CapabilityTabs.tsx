import { useId, useRef, useState, type KeyboardEvent } from "react";
import Link from "@docusaurus/Link";
import useBaseUrl from "@docusaurus/useBaseUrl";
import { useCopy } from "./copy";
import styles from "./CapabilityTabs.module.css";

const capabilities = ["sso", "api", "delegation", "saml"] as const;
type Capability = (typeof capabilities)[number];
type Copy = {
  heading: string;
  lede: string;
  tabsLabel: string;
  limitLabel: string;
  panels: Record<Capability, { label: string; title: string; body: string; limit: string; alt: string; link: string }>;
};

const copy: { en: Copy; id: Copy } = {
  en: {
    heading: "Stop rebuilding login for every service.",
    lede: "Every new app means another login form, another user table, another place permissions can drift out of sync. Zed Auth brings authentication and authorization into one identity layer.",
    tabsLabel: "Explore capabilities",
    limitLabel: "Know the boundary",
    panels: {
      sso: {
        label: "Single sign-on", title: "One session across your registered apps.",
        body: "Connect your applications with OIDC and OAuth 2.1. A shared sign-in session lets users move between registered applications without entering their password again.",
        limit: "Applications must be registered and integrated. Cross-organization sign-in for delegated partner users is not available yet.",
        alt: "Zed Auth hosted sign-in page with email and password fields.", link: "Follow the quickstart",
      },
      api: {
        label: "REST API", title: "Bring administration into your own workflows.",
        body: "Manage organizations, projects, applications, users and roles through the REST API. The console uses the same public API, and the reference is generated from OpenAPI.",
        limit: "Requests require the appropriate scopes and administrative permissions. Social login, account linking and webhooks are not available yet.",
        alt: "Generated Zed Auth API reference showing an operation and its request documentation.", link: "Read the API reference",
      },
      delegation: {
        label: "Delegation", title: "Share selected roles with a partner organization.",
        body: "A Project Grant lets a partner assign only the roles you share to its own members. Live authorization checks evaluate those delegated roles against the current grant.",
        limit: "Delegated partner users cannot sign in to your applications yet. Delegated roles are available through authorization checks, but do not appear in issued access tokens.",
        alt: "Zed Auth console Project Grants view for sharing a project's roles with another organization.", link: "Understand delegation",
      },
      saml: {
        label: "SAML", title: "Connect applications that speak SAML 2.0.",
        body: "Zed Auth acts as an identity provider for registered SAML service providers. Configure the application through metadata or enter its registration details in the console or API.",
        limit: "SAML Single Logout is not supported. Identity-provider-initiated sign-in is off by default and requires an explicit opt-in for each registration.",
        alt: "Zed Auth console SAML application settings with service provider registration fields.", link: "Read the SAML guide",
      },
    },
  },
  id: {
    heading: "Tak perlu membangun ulang login untuk setiap layanan.",
    lede: "Setiap aplikasi baru berarti formulir login baru, tabel pengguna baru, dan tempat lain yang bisa membuat izin tidak sinkron. Zed Auth menyatukan autentikasi dan otorisasi dalam satu lapisan identitas.",
    tabsLabel: "Jelajahi kemampuan",
    limitLabel: "Ketahui batasannya",
    panels: {
      sso: {
        label: "Single sign-on", title: "Satu sesi untuk aplikasi yang Anda daftarkan.",
        body: "Hubungkan aplikasi Anda melalui OIDC dan OAuth 2.1. Sesi login bersama memungkinkan pengguna berpindah antar aplikasi terdaftar tanpa memasukkan kata sandi lagi.",
        limit: "Aplikasi harus didaftarkan dan diintegrasikan. Login lintas organisasi untuk pengguna mitra dengan peran delegasi belum tersedia.",
        alt: "Halaman login Zed Auth dengan kolom email dan kata sandi.", link: "Ikuti panduan awal",
      },
      api: {
        label: "REST API", title: "Kelola administrasi melalui alur kerja Anda.",
        body: "Kelola organisasi, proyek, aplikasi, pengguna, dan peran melalui REST API. Konsol memakai API publik yang sama, dan referensinya dibuat dari OpenAPI.",
        limit: "Permintaan memerlukan scope dan izin administrasi yang sesuai. Login sosial, penautan akun, dan webhook belum tersedia.",
        alt: "Referensi API Zed Auth yang dihasilkan dari spesifikasi, menampilkan operasi dan dokumentasi permintaannya.", link: "Baca referensi API",
      },
      delegation: {
        label: "Delegasi", title: "Bagikan peran tertentu kepada organisasi mitra.",
        body: "Dengan Project Grant, mitra hanya dapat menetapkan peran yang Anda bagikan kepada anggotanya sendiri. Pemeriksaan otorisasi langsung mengevaluasi peran delegasi berdasarkan grant yang berlaku saat itu.",
        limit: "Pengguna mitra dengan peran delegasi belum dapat login ke aplikasi Anda. Peran delegasi tersedia melalui pemeriksaan otorisasi, tetapi tidak tercantum dalam access token yang diterbitkan.",
        alt: "Tampilan Project Grants di konsol Zed Auth untuk membagikan peran proyek kepada organisasi lain.", link: "Pahami delegasi",
      },
      saml: {
        label: "SAML", title: "Hubungkan aplikasi yang memakai SAML 2.0.",
        body: "Zed Auth menjadi identity provider untuk service provider SAML yang terdaftar. Konfigurasikan aplikasi melalui metadata atau masukkan detail pendaftarannya di konsol atau API.",
        limit: "SAML Single Logout tidak didukung. Login yang dimulai dari identity provider dinonaktifkan secara default dan harus diaktifkan secara eksplisit untuk setiap pendaftaran.",
        alt: "Pengaturan aplikasi SAML di konsol Zed Auth dengan kolom pendaftaran service provider.", link: "Baca panduan SAML",
      },
    },
  },
};

const guides: Record<Capability, string> = {
  sso: "/docs/quickstart", api: "/docs/api-reference",
  delegation: "/docs/concepts/delegation", saml: "/docs/guides/setup-saml",
};

export default function CapabilityTabs() {
  const text = useCopy(copy);
  const id = useId();
  const [active, setActive] = useState(0);
  const tabs = useRef<Array<HTMLButtonElement | null>>([]);
  const images: Record<Capability, string> = {
    sso: useBaseUrl("/img/shots/sso-login.png"),
    api: useBaseUrl("/img/shots/api-reference.png"),
    delegation: useBaseUrl("/img/shots/delegation.png"),
    saml: useBaseUrl("/img/shots/saml.png"),
  };

  function navigate(event: KeyboardEvent<HTMLButtonElement>, index: number) {
    let next: number;
    switch (event.key) {
      case "ArrowRight": next = (index + 1) % capabilities.length; break;
      case "ArrowLeft": next = (index + capabilities.length - 1) % capabilities.length; break;
      case "Home": next = 0; break;
      case "End": next = capabilities.length - 1; break;
      default: return;
    }
    event.preventDefault();
    setActive(next);
    tabs.current[next]?.focus();
  }

  return (
    <section id="capabilities" aria-labelledby={`${id}-heading`} className={"landing-section landing-section--dark " + styles.content}>
      <header className={styles.intro}>
        <h2 id={`${id}-heading`}>{text.heading}</h2>
        <p>{text.lede}</p>
      </header>
      <div role="tablist" aria-label={text.tabsLabel} className={styles.tabs}>
        {capabilities.map((key, index) => (
          <button key={key} type="button" role="tab" id={`${id}-tab-${key}`}
            aria-controls={`${id}-panel-${key}`} aria-selected={active === index}
            tabIndex={active === index ? 0 : -1}
            ref={(element) => { tabs.current[index] = element; }}
            onClick={() => setActive(index)} onKeyDown={(event) => navigate(event, index)}>
            {text.panels[key].label}
          </button>
        ))}
      </div>
      {capabilities.map((key, index) => {
        const panel = text.panels[key];
        return (
          <div key={key} role="tabpanel" id={`${id}-panel-${key}`}
            aria-labelledby={`${id}-tab-${key}`} hidden={active !== index}
            tabIndex={0} className={styles.panel}>
            <div className={styles.description}>
              <h3>{panel.title}</h3>
              <p>{panel.body}</p>
              <p className={styles.limit}><strong>{text.limitLabel}</strong>{panel.limit}</p>
              <Link className={styles.link} to={guides[key]}>{panel.link}</Link>
            </div>
            <img className={styles.shot} src={images[key]} width={1280} height={800}
              alt={panel.alt} loading="lazy" decoding="async" />
          </div>
        );
      })}
    </section>
  );
}
