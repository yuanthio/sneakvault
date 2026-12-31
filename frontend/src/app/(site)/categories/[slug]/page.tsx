import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Suspense } from "react";

import { PageSkeleton } from "@/components/ui/page-skeleton";
import {
  CatalogExplorer,
  fetchCategories,
  fetchProducts,
  findCategoryBySlug,
  parseCatalogFilters,
  type CatalogFilters,
  type Category,
} from "@/features/catalog";

type CategoryPageProps = {
  params: Promise<{ slug: string }>;
  searchParams: Promise<Record<string, string | string[] | undefined>>;
};

export async function generateMetadata({ params }: CategoryPageProps): Promise<Metadata> {
  const { slug } = await params;
  const category = findCategoryBySlug(await fetchCategories(), slug);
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
  const category = findCategoryBySlug(categories, slug);
  // Checked before the Suspense boundary starts streaming, so a hidden or
  // unknown category gets a real HTTP 404.
  if (!category) {
    notFound();
  }

  const filters = {
    ...parseCatalogFilters(query),
    category: category.slug,
  };

  return (
    <Suspense fallback={<PageSkeleton />}>
      <CategoryCatalog category={category} categories={categories} filters={filters} />
    </Suspense>
  );
}

async function CategoryCatalog({
  category,
  categories,
  filters,
}: {
  category: Category;
  categories: Category[];
  filters: CatalogFilters;
}) {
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
