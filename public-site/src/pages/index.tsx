import type { ReactNode } from "react";
import Layout from "@theme/Layout";
import Hero from "../components/landing/Hero";
import CapabilityTabs from "../components/landing/CapabilityTabs";
import Requirements from "../components/landing/Requirements";
import Operations from "../components/landing/Operations";
import SecurityModel from "../components/landing/SecurityModel";
import StatusRoadmap from "../components/landing/StatusRoadmap";
import SelfHostFaq from "../components/landing/SelfHostFaq";
import ProjectNote from "../components/landing/ProjectNote";
import Closing from "../components/landing/Closing";
import { useCopy } from "../components/landing/copy";
import styles from "./index.module.css";

export default function Home(): ReactNode {
  const description = useCopy({
    en: "Documentation for self-hosting Zed Auth.",
    id: "Dokumentasi untuk menjalankan Zed Auth di server sendiri.",
  });
  return (
    <Layout title="Zed Auth" description={description}>
      <main className={styles.landing}>
        <Hero />
        <CapabilityTabs />
        <Requirements />
        <Operations />
        <SecurityModel />
        <StatusRoadmap />
        <SelfHostFaq />
        <ProjectNote />
        <Closing />
      </main>
    </Layout>
  );
}
