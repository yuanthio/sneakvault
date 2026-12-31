import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Suspense } from "react";

import { PageSkeleton } from "@/components/ui/page-skeleton";
import {
  CatalogExplorer,
  categoryMetadata,
  fetchBrands,
  fetchCategories,
  fetchProducts,
  findCategoryBySlug,
  missingCategoryMetadata,
  parseCatalogFilters,
  resolveBrandFilter,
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
    return missingCategoryMetadata();
  }
  return categoryMetadata(category);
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
  const brands = await fetchBrands();
  const resolved = { ...filters, brand: resolveBrandFilter(filters.brand, brands) };
  const products = await fetchProducts(resolved);

  return (
    <CatalogExplorer
      title={category.name}
      subtitle={category.description || `Browse ${category.name} pairs with size-level stock.`}
      categories={categories}
      brands={brands}
      initialProducts={products}
      initialFilters={resolved}
      lockedCategory={category.slug}
    />
  );
}
