import { useCopy } from "./copy";
import styles from "./Closing.module.css";

export default function Closing() {
  const heading = useCopy({ en: "Self-host guide", id: "Panduan self-hosting" });
  return (
    <section className={"landing-section landing-section--dark " + styles.content}>
      <h2>{heading}</h2>
    </section>
  );
}
