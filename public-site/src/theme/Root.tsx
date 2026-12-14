import type { ReactNode } from "react";
import { PageMetadata } from "@docusaurus/theme-common";
import { translate } from "@docusaurus/Translate";

export default function Root({ children }: { children: ReactNode }) {
  return (
    <>
      <PageMetadata description={translate({
        id: "site.description",
        message: "Documentation for self-hosting Zed Auth.",
      })} />
      {children}
    </>
  );
}
