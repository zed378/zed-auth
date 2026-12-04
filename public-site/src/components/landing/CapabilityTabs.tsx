import { useCopy } from "./copy";
import styles from "./CapabilityTabs.module.css";

export default function CapabilityTabs() {
  const heading = useCopy({ en: "Capabilities", id: "Kemampuan" });
  return (
    <section className={"landing-section landing-section--dark " + styles.content}>
      <h2>{heading}</h2>
    </section>
  );
}
