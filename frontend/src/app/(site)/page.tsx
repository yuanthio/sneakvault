import type { Metadata } from "next";

import {
  CatalogExplorer,
  fetchCategories,
  fetchProducts,
  parseCatalogFilters,
} from "@/features/catalog";

export const metadata: Metadata = {
  title: "SneakVault · Footwear catalog",
  description: "Browse SneakVault sneakers by category, size, price, and live stock.",
};

type HomePageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>;
};

export default async function HomePage({ searchParams }: HomePageProps) {
  const params = await searchParams;
  const filters = parseCatalogFilters(params);

  const [categories, products] = await Promise.all([
    fetchCategories(),
    fetchProducts(filters),
  ]);

  return (
    <CatalogExplorer
      title="All footwear"
      subtitle="Filter by size, category, and price with live stock from the vault."
      categories={categories}
      initialProducts={products}
      initialFilters={filters}
      showBrandHero
    />
  );
}
