import { useCopy } from "./copy";
import styles from "./SelfHostFaq.module.css";

export default function SelfHostFaq() {
  const heading = useCopy({ en: "Self-host FAQ", id: "Tanya jawab self-hosting" });
  return (
    <section className={"landing-section " + styles.content}>
      <h2>{heading}</h2>
    </section>
  );
}
