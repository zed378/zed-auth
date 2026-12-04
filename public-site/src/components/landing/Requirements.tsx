import { useCopy } from "./copy";
import styles from "./Requirements.module.css";

export default function Requirements() {
  const heading = useCopy({ en: "Requirements", id: "Persyaratan" });
  return (
    <section className={"landing-section " + styles.content}>
      <h2>{heading}</h2>
    </section>
  );
}
