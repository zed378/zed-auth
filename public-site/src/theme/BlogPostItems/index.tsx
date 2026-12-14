import BlogPostItems from "@theme-original/BlogPostItems";
import type { Props } from "@theme/BlogPostItems";
import { useLocation } from "@docusaurus/router";
import useBaseUrl from "@docusaurus/useBaseUrl";
import { translate } from "@docusaurus/Translate";

export default function ReleaseNotes(props: Props) {
  const { pathname } = useLocation();
  const changelog = useBaseUrl("/changelog");
  return <>
    {pathname.replace(/\/$/, "") === changelog && (
      <h1>{translate({ id: "site.changelog", message: "Changelog" })}</h1>
    )}
    <BlogPostItems {...props} />
  </>;
}
