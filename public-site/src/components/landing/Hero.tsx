import { useCopy } from "./copy";
import styles from "./Hero.module.css";
import DeploymentDiagram from "./DeploymentDiagram";

export default function Hero() {
  const heading = useCopy({ en: "One login. Every app. Full control over who can do what.", id: "Satu login. Semua aplikasi. Kendali penuh atas siapa yang dapat melakukan apa." });
  return (
    <section className={"landing-section " + styles.content}>
      <h2>{heading}</h2>
      <DeploymentDiagram />
    </section>
  );
}
