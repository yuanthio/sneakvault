"use client";

import Link from "next/link";
import { notFound, usePathname, useRouter } from "next/navigation";
import { useCallback, useEffect, useMemo, useState, useTransition } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";

import { resolveBrandFilter } from "../brands";
import {
  catalogFiltersToSearchParams,
  catalogInitialData,
  filtersEqual,
  outOfRangePageTarget,
} from "../filters";
import { useBrandsQuery, useCategoriesQuery, useProductsQuery } from "../hooks";
import { catalogHeading, findCategoryBySlug, storeCategories } from "../store-categories";
import type { BrandOption, CatalogFilters, Category, ProductPage } from "../types";
import { FilterSidebar } from "./filter-sidebar";
import { ProductCard } from "./product-card";

type CatalogExplorerProps = {
  title: string;
  subtitle: string;
  categories: Category[];
  brands: BrandOption[];
  initialProducts: ProductPage;
  initialFilters: CatalogFilters;
  lockedCategory?: string;
  showBrandHero?: boolean;
};

export function CatalogExplorer({
  title,
  subtitle,
  categories,
  brands,
  initialProducts,
  initialFilters,
  lockedCategory,
  showBrandHero = false,
}: CatalogExplorerProps) {
  const router = useRouter();
  const pathname = usePathname();
  const [pending, startTransition] = useTransition();
  const [filters, setFilters] = useState(initialFilters);

  useEffect(() => {
    setFilters((current) => (filtersEqual(current, initialFilters) ? current : initialFilters));
  }, [initialFilters]);

  const categoriesQuery = useCategoriesQuery(categories);
  const brandsQuery = useBrandsQuery(brands);
  const productsQuery = useProductsQuery(filters, initialProducts, initialFilters);

  // Until this visit fetches its own copy, the server render is the fresher source.
  const serverProducts = productsQuery.isFetchedAfterMount
    ? undefined
    : catalogInitialData(filters, initialFilters, initialProducts);
  const productPage = serverProducts ?? productsQuery.data;
  const items = productPage?.items ?? [];
  const meta = productPage?.meta;
  const allCategories = categoriesQuery.isFetchedAfterMount ? (categoriesQuery.data ?? categories) : categories;
  const categoryList = useMemo(() => storeCategories(allCategories), [allCategories]);
  const brandList = brandsQuery.isFetchedAfterMount ? (brandsQuery.data ?? brands) : brands;
  const heading = catalogHeading(categoryList, filters.category);

  const pushFilters = useCallback(
    (next: CatalogFilters) => {
      setFilters(next);
      const params = catalogFiltersToSearchParams(next);
      const query = params.toString();
      startTransition(() => {
        router.replace(query ? `${pathname}?${query}` : pathname, { scroll: false });
      });
    },
    [pathname, router],
  );

  useEffect(() => {
    const brand = resolveBrandFilter(filters.brand, brandList);
    if (brand !== filters.brand) {
      pushFilters({ ...filters, brand });
    }
  }, [brandList, filters, pushFilters]);

  const goToPage = (page: number) => {
    pushFilters({ ...filters, page });
  };

  const fallbackPage =
    productsQuery.isPlaceholderData || productsQuery.isFetching ? null : outOfRangePageTarget(filters.page, meta);
  useEffect(() => {
    if (fallbackPage !== null) {
      pushFilters({ ...filters, page: fallbackPage });
    }
  }, [fallbackPage, filters, pushFilters]);

  // The category was hidden while this page was open.
  if (lockedCategory && !findCategoryBySlug(categoryList, lockedCategory)) {
    notFound();
  }

  return (
    <>
      {showBrandHero ? (
        <section className="border-b border-border bg-white">
          <div className="mx-auto grid w-full max-w-6xl gap-8 px-6 py-16 sm:px-10 sm:py-20 lg:grid-cols-[minmax(0,1.2fr)_minmax(0,0.8fr)] lg:items-end">
            <FadeIn>
              <p className="text-xs font-semibold uppercase tracking-[0.28em] text-muted-foreground">
                Footwear catalog
              </p>
              <h1 className="mt-4 max-w-xl font-[family-name:var(--font-display)] text-5xl font-bold leading-[0.92] tracking-tight sm:text-6xl lg:text-7xl">
                SneakVault
              </h1>
              <p className="mt-5 max-w-md text-base leading-relaxed text-muted-foreground sm:text-lg">
                Shop running, court, and everyday pairs with live size stock — filter by fit, price,
                and availability.
              </p>
            </FadeIn>
            <FadeIn delay={0.05} className="lg:justify-self-end">
              <div className="border border-border bg-[var(--sv-accent)] px-5 py-4 text-[var(--sv-ink)] sm:max-w-xs">
                <p className="font-[family-name:var(--font-display)] text-sm font-bold uppercase tracking-[0.16em]">
                  Size-true stock
                </p>
                <p className="mt-2 text-sm leading-relaxed text-[var(--sv-ink)]/80">
                  Every EU size shows remaining units from the vault — no guesswork at checkout.
                </p>
              </div>
            </FadeIn>
          </div>
        </section>
      ) : (
        <section className="border-b border-border bg-white">
          <div className="mx-auto w-full max-w-3xl px-6 py-12 sm:px-10 sm:py-14">
            <FadeIn>
              <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
                Catalog
              </p>
              <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight sm:text-5xl">
                {title}
              </h1>
              <p className="mt-3 max-w-prose text-base text-muted-foreground">{subtitle}</p>
              {lockedCategory ? (
                <Link
                  href="/catalog"
                  className="mt-5 inline-block text-sm font-medium text-foreground underline-offset-4 hover:underline"
                >
                  ← All products
                </Link>
              ) : null}
            </FadeIn>
          </div>
        </section>
      )}

      <main className="mx-auto w-full max-w-6xl px-6 py-10 sm:px-10 sm:py-12">
        <div className="grid gap-10 lg:grid-cols-[15rem_minmax(0,1fr)] lg:gap-12">
          <FilterSidebar
            categories={categoryList}
            brands={brandList}
            value={filters}
            onChange={pushFilters}
            lockedCategory={lockedCategory}
          />

          <section aria-label="Product results" className="min-w-0 space-y-6">
            <div className="flex flex-wrap items-end justify-between gap-3 border-b border-border/70 pb-4">
              <div>
                <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold tracking-tight">
                  {heading}
                </h2>
                <p className="mt-1 text-sm text-muted-foreground">
                  {meta
                    ? `${meta.total_items} product${meta.total_items === 1 ? "" : "s"}`
                    : "Loading products…"}
                  {pending || productsQuery.isFetching ? " · updating" : ""}
                </p>
              </div>
              {!lockedCategory && categoryList.length > 0 ? (
                <div className="flex flex-wrap gap-2">
                  {categoryList.slice(0, 5).map((category) => (
                    <Link
                      key={category.id}
                      href={`/categories/${encodeURIComponent(category.slug)}`}
                      className="rounded-md border border-border bg-white px-3 py-1.5 text-xs font-medium transition-colors duration-150 hover:border-foreground hover:bg-muted"
                    >
                      {category.name}
                    </Link>
                  ))}
                </div>
              ) : null}
            </div>

            {productsQuery.isError ? (
              <p
                role="alert"
                className="rounded-lg border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive"
              >
                Could not load products. Try again in a moment.
              </p>
            ) : null}

            {productsQuery.isLoading && items.length === 0 ? (
              <div className="grid gap-x-6 gap-y-10 sm:grid-cols-2 xl:grid-cols-3" aria-busy="true" aria-label="Loading products">
                {Array.from({ length: 6 }).map((_, index) => (
                  <div key={index} className="space-y-3">
                    <Skeleton className="aspect-[4/5] w-full rounded-none" />
                    <Skeleton className="h-3 w-24" />
                    <Skeleton className="h-5 w-40" />
                    <Skeleton className="h-4 w-full" />
                  </div>
                ))}
              </div>
            ) : items.length === 0 && !productsQuery.isError ? (
              <div className="border border-dashed border-border px-6 py-16 text-center">
                <p className="font-[family-name:var(--font-display)] text-xl font-bold">No matches</p>
                <p className="mt-2 text-sm text-muted-foreground">
                  Adjust filters or clear search to see more pairs.
                </p>
              </div>
            ) : (
              <div className="grid gap-x-6 gap-y-10 sm:grid-cols-2 xl:grid-cols-3">
                {items.map((product, index) => (
                  <ProductCard key={product.id} product={product} index={index} />
                ))}
              </div>
            )}

            {meta && meta.total_pages > 1 ? (
              <div className="flex items-center justify-between gap-3 border-t border-border/70 pt-6">
                <Button
                  type="button"
                  variant="outline"
                  disabled={filters.page <= 1 || productsQuery.isFetching}
                  onClick={() => goToPage(filters.page - 1)}
                >
                  Previous
                </Button>
                <p className="text-sm text-muted-foreground">
                  Page {filters.page} of {meta.total_pages}
                </p>
                <Button
                  type="button"
                  variant="outline"
                  disabled={filters.page >= meta.total_pages || productsQuery.isFetching}
                  onClick={() => goToPage(filters.page + 1)}
                >
                  Next
                </Button>
              </div>
            ) : null}
          </section>
        </div>
      </main>
    </>
  );
}
