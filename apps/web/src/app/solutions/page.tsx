import type { Metadata } from "next";
import { LinkCards } from "../../components/pages/link-cards";
import { PageHero } from "../../components/pages/page-hero";
import { SOLUTION_PAGES, solutionHref } from "../../content/solution-pages";
import { LINKS } from "../../content/site";

export const metadata: Metadata = { title: "Solutions — Fenlow" };

export default function SolutionsIndexPage() {
  return (
    <>
      <PageHero
        eyebrow="Solutions"
        icon="shield"
        title="Built for creative professionals"
        subtitle="Photographers, video editors and studios can exchange original media with clients through private links."
        primary={{ label: "See how it works", href: LINKS.howItWorks }}
        secondary={{ label: "Explore the demo", href: "/console" }}
      />
      <LinkCards
        cards={SOLUTION_PAGES.map((item) => ({
          href: solutionHref(item.slug),
          icon: item.icon,
          eyebrow: item.name,
          title: item.title,
          body: item.subtitle,
        }))}
      />
    </>
  );
}
