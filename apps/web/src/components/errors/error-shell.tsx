import { SitePage } from "../site-page";

export function ErrorShell({ children }: { children: React.ReactNode }) {
  return (
    <SitePage mainClassName="error-main" showCta={false}>
      {children}
    </SitePage>
  );
}
