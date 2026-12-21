import { SiteHeader } from "./header/site-header";
import { PublicFooter } from "./sections/public-footer";

export function SitePage({
  children,
  mainClassName,
  showCta = true,
}: {
  children: React.ReactNode;
  mainClassName?: string;
  showCta?: boolean;
}) {
  return (
    <>
      <SiteHeader />
      <main className={mainClassName}>{children}</main>
      <PublicFooter showCta={showCta} />
    </>
  );
}
