import { useCopy } from "./copy";
import styles from "./SecurityModel.module.css";

export default function SecurityModel() {
  const heading = useCopy({ en: "Security model", id: "Model keamanan" });
  return (
    <section className={"landing-section " + styles.content}>
      <h2>{heading}</h2>
    </section>
  );
}
