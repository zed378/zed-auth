import { useCopy } from "./copy";
import styles from "./Operations.module.css";

export default function Operations() {
  const heading = useCopy({ en: "Backup, restore and upgrade", id: "Pencadangan, pemulihan, dan peningkatan versi" });
  return (
    <section className={"landing-section landing-section--dark " + styles.content}>
      <h2>{heading}</h2>
    </section>
  );
}
