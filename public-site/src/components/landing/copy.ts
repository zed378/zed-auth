import useDocusaurusContext from "@docusaurus/useDocusaurusContext";

export function useCopy<T>(copy: { en: T; id: T }): T {
  return useDocusaurusContext().i18n.currentLocale === "id" ? copy.id : copy.en;
}
