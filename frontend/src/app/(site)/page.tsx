import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { Suspense } from "react";

import { PageSkeleton } from "@/components/ui/page-skeleton";

import {
  DEFAULT_CATALOG_FILTERS,
  LANDING_FETCH_SIZE,
  LandingPage,
  fetchCategories,
  fetchProducts,
  landingCatalogRedirectPath,
} from "@/features/catalog";

export const metadata: Metadata = {
  title: "SneakVault · Footwear vault",
  description: "Shop SneakVault sneakers with live size stock, newest pairs, and in-stock sizes.",
};

type HomePageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>;
};

export default async function HomePage({ searchParams }: HomePageProps) {
  const params = await searchParams;
  const catalogRedirect = landingCatalogRedirectPath(params);
  if (catalogRedirect) {
    redirect(catalogRedirect);
  }

  return (
    <Suspense fallback={<PageSkeleton />}>
      <HomeContent />
    </Suspense>
  );
}

async function HomeContent() {
  const [categories, newest, inStock] = await Promise.all([
    fetchCategories(),
    fetchProducts({ ...DEFAULT_CATALOG_FILTERS, pageSize: LANDING_FETCH_SIZE, sort: "newest" }),
    fetchProducts({
      ...DEFAULT_CATALOG_FILTERS,
      pageSize: LANDING_FETCH_SIZE,
      inStock: true,
      sort: "newest",
    }),
  ]);

  return (
    <LandingPage
      categories={categories}
      newest={newest.items}
      inStock={inStock.items}
    />
  );
}
