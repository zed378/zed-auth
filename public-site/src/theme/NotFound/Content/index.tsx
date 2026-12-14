import Head from "@docusaurus/Head";
import Content from "@theme-original/NotFound/Content";
import type { Props } from "@theme/NotFound/Content";

export default function NotFoundContent(props: Props) {
  return <>
    <Head><meta name="robots" content="noindex" /></Head>
    <Content {...props} />
  </>;
}
