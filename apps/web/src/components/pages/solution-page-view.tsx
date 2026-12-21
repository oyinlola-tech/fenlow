import { PRODUCT_PAGES, productHref } from "../../content/product-pages";
import type { SolutionPage } from "../../content/solution-pages";
import { LINKS } from "../../content/site";
import { Icon } from "../icon";
import { FeatureGrid } from "./feature-grid";
import { LinkCards } from "./link-cards";
import { PageHero } from "./page-hero";

export function SolutionPageView({ page }: { page: SolutionPage }) {
  const products = page.products
    .map((slug) => PRODUCT_PAGES.find((item) => item.slug === slug))
    .filter((item) => item !== undefined);
  return (
    <>
      <PageHero
        eyebrow={page.name}
        icon={page.icon}
        title={page.title}
        subtitle={page.subtitle}
        primary={{ label: "See how it works", href: LINKS.howItWorks }}
        secondary={{ label: "Read the core concepts", href: LINKS.concepts }}
      />

      <section className="page-section shell">
        <div className="pain-panel">
          <h2 className="text-h3">The problem today</h2>
          <ul className="pain-list">
            {page.pains.map((pain) => (
              <li key={pain}>
                <span className="pain-icon">
                  <Icon name="alert" size={16} />
                </span>
                {pain}
              </li>
            ))}
          </ul>
        </div>
      </section>
      <FeatureGrid title="How Fenlow helps" features={page.outcomes} />
      <LinkCards
        title="Products for this team"
        cards={products.map((item) => ({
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
