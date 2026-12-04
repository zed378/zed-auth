import { useCopy } from "./copy";
import styles from "./StatusRoadmap.module.css";

export default function StatusRoadmap() {
  const heading = useCopy({ en: "Status and roadmap", id: "Status dan rencana pengembangan" });
  return (
    <section className={"landing-section landing-section--dark " + styles.content}>
      <h2>{heading}</h2>
    </section>
  );
}
