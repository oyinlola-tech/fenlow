import type { Metadata } from "next";
import { LinkCards } from "../../components/pages/link-cards";
import { DeviceStage } from "../../components/device-stage";
import { MediaWorkspacePreview } from "../../components/hero/media-workspace-preview";
import { PageHero } from "../../components/pages/page-hero";
import { PRODUCT_PAGES, productHref } from "../../content/product-pages";
import { LINKS } from "../../content/site";

export const metadata: Metadata = { title: "Product — Fenlow" };

export default function ProductIndexPage() {
  return (
    <>
      <PageHero
        eyebrow="Product"
        icon="layers"
        title="Tools for creative media exchange"
        subtitle="Explore the workspace, media library, private deliveries, upload requests and billing tools."
        primary={{ label: "Explore the dashboard", href: LINKS.dashboard }}
        secondary={{ label: "Explore upload requests", href: LINKS.cli }}
      />
      <div className="page-visual shell">
        <DeviceStage width={1208} height={812} label="Fenlow workspace preview">
          <MediaWorkspacePreview />
        </DeviceStage>
      </div>
      <LinkCards
        title="Product tools"
        cards={PRODUCT_PAGES.map((item) => ({
          href: productHref(item.slug),
          icon: item.icon,
          eyebrow: item.kind,
          title: item.name,
          body: item.title,
        }))}
      />
    </>
  );
}
