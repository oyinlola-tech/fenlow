import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { SolutionPageView } from "../../../components/pages/solution-page-view";
import { SOLUTION_PAGES } from "../../../content/solution-pages";

type Props = { params: Promise<{ slug: string }> };

export const dynamicParams = false;

export function generateStaticParams() {
  return SOLUTION_PAGES.map((page) => ({ slug: page.slug }));
}

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug } = await params;
  const page = SOLUTION_PAGES.find((item) => item.slug === slug);
  return { title: `${page?.name ?? "Solutions"} — Fenlow`, description: page?.subtitle };
}

export default async function SolutionPage({ params }: Props) {
  const { slug } = await params;
  const page = SOLUTION_PAGES.find((item) => item.slug === slug);
  if (!page) notFound();
  return <SolutionPageView page={page} />;
}
