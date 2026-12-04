import { useCopy } from "./copy";
import styles from "./ProjectNote.module.css";

export default function ProjectNote() {
  const heading = useCopy({ en: "About the project", id: "Tentang proyek" });
  return (
    <section className={"landing-section " + styles.content}>
      <h2>{heading}</h2>
    </section>
  );
}
