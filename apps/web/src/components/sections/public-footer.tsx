import { FinalCta } from "./final-cta";
import { SiteFooter } from "./site-footer";

export function PublicFooter({ showCta = true }: { showCta?: boolean }) {
  return (
    <div className="cta-footer">
      {showCta && <FinalCta />}
      <SiteFooter />
    </div>
  );
}
