import {
  CatalogExplorer,
  catalogMetadata,
  fetchBrands,
  fetchCategories,
  fetchProducts,
  parseCatalogFilters,
  resolveBrandFilter,
} from "@/features/catalog";

export const metadata = catalogMetadata();

type CatalogPageProps = {
  searchParams: Promise<Record<string, string | string[] | undefined>>;
};

export default async function CatalogPage({ searchParams }: CatalogPageProps) {
  const params = await searchParams;
  const parsed = parseCatalogFilters(params);
  const [categories, brands] = await Promise.all([fetchCategories(), fetchBrands()]);
  const filters = { ...parsed, brand: resolveBrandFilter(parsed.brand, brands) };
  const products = await fetchProducts(filters);

  return (
    <CatalogExplorer
      title="All footwear"
      subtitle="Filter by brand, size, category, and price with live stock from the vault."
      categories={categories}
      brands={brands}
      initialProducts={products}
      initialFilters={filters}
    />
  );
}
