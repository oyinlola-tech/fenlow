import { PRODUCT_PAGES, productHref, type ProductPage } from "../../content/product-pages";
import { LINKS } from "../../content/site";
import { PRODUCTS } from "../../content/products";
import { DeviceStage } from "../device-stage";
import { MediaWorkspacePreview } from "../hero/media-workspace-preview";
import { TerminalWindow } from "../hero/terminal-window";
import { ProductCard } from "../products/product-card";
import { FeatureGrid, StepList } from "./feature-grid";
import { LinkCards } from "./link-cards";
import { PageHero } from "./page-hero";

function ProductVisual({ page }: { page: ProductPage }) {
  if (page.visual === "dashboard") {
    return (
      <DeviceStage width={1208} height={812} label="Fenlow workspace preview">
        <MediaWorkspacePreview />
      </DeviceStage>
    );
  }
  if (page.visual === "terminal") {
    return (
      <DeviceStage width={720} height={470} label="Fenlow upload transfer preview">
        <TerminalWindow />
      </DeviceStage>
    );
  }
  const product = PRODUCTS.find((item) => item.id === page.slug);
  return product ? <ProductCard product={product} /> : null;
}

export function ProductPageView({ page }: { page: ProductPage }) {
  const others = PRODUCT_PAGES.filter((item) => item.slug !== page.slug).slice(0, 3);
  return (
    <>
      <PageHero
        eyebrow={page.kind}
        icon={page.icon}
        title={page.title}
        subtitle={page.subtitle}
        primary={{ label: "See how it works", href: LINKS.howItWorks }}
        secondary={{ label: "Explore products", href: LINKS.products }}
      />
      <div className="page-visual shell">
        <ProductVisual page={page} />
      </div>
      <FeatureGrid title={`What ${page.name} does`} features={page.features} />
      <StepList title="How it works" steps={page.steps} mono={page.slug === "upload-requests"} />
      <LinkCards
        title="Explore the platform"
        cards={others.map((item) => ({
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
