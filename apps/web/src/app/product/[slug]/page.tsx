import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { ProductPageView } from "../../../components/pages/product-page-view";
import { PRODUCT_PAGES } from "../../../content/product-pages";

type Props = { params: Promise<{ slug: string }> };

export const dynamicParams = false;

export function generateStaticParams() {
  return PRODUCT_PAGES.map((page) => ({ slug: page.slug }));
}

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug } = await params;
  const page = PRODUCT_PAGES.find((item) => item.slug === slug);
  return { title: `${page?.name ?? "Product"} — Fenlow`, description: page?.subtitle };
}

export default async function ProductPage({ params }: Props) {
  const { slug } = await params;
  const page = PRODUCT_PAGES.find((item) => item.slug === slug);
  if (!page) notFound();
  return <ProductPageView page={page} />;
}
