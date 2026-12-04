import { useCopy } from "./copy";
import styles from "./DeploymentDiagram.module.css";

export default function DeploymentDiagram() {
  const heading = useCopy({ en: "Deployment diagram", id: "Diagram deployment" });
  return (
    <div className={styles.content}>
      <h2>{heading}</h2>
    </div>
  );
}
