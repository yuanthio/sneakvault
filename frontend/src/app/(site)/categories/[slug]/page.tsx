import type { Metadata } from "next";
import { notFound } from "next/navigation";

import {
  CatalogExplorer,
  fetchCategories,
  fetchProducts,
  parseCatalogFilters,
} from "@/features/catalog";

type CategoryPageProps = {
  params: Promise<{ slug: string }>;
  searchParams: Promise<Record<string, string | string[] | undefined>>;
};

export async function generateMetadata({ params }: CategoryPageProps): Promise<Metadata> {
  const { slug } = await params;
  const categories = await fetchCategories();
  const category = categories.find((item) => item.slug === slug);
  if (!category) {
    return { title: "Category · SneakVault" };
  }
  return {
    title: `${category.name} · SneakVault`,
    description: category.description || `Shop ${category.name} footwear at SneakVault.`,
  };
}

export default async function CategoryPage({ params, searchParams }: CategoryPageProps) {
  const { slug } = await params;
  const query = await searchParams;
  const categories = await fetchCategories();
  const category = categories.find((item) => item.slug === slug);
  if (!category) {
    notFound();
  }

  const filters = {
    ...parseCatalogFilters(query),
    category: category.slug,
  };
  const products = await fetchProducts(filters);

  return (
    <CatalogExplorer
      title={category.name}
      subtitle={category.description || `Browse ${category.name} pairs with size-level stock.`}
      categories={categories}
      initialProducts={products}
      initialFilters={filters}
      lockedCategory={category.slug}
    />
  );
}
