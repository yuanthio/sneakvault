import { unicodeLength } from "@/lib/text-length";

import { CATALOG_BRAND_LIST_MAX, CATALOG_BRAND_MAX_LENGTH, sanitizeCatalogBrand } from "./filters";
import type { BrandOption } from "./types";

// Keep only names the catalog filter can send back to the API.
export function storeBrands(brands: unknown): BrandOption[] {
  if (!Array.isArray(brands)) {
    return [];
  }
  const seen = new Set<string>();
  const options: BrandOption[] = [];
  for (const brand of brands) {
    if (!brand || typeof brand !== "object") {
      continue;
    }
    const name = sanitizeCatalogBrand(String((brand as BrandOption).name ?? ""));
    const count = (brand as BrandOption).product_count;
    if (!name || unicodeLength(name) > CATALOG_BRAND_MAX_LENGTH || seen.has(name.toLowerCase())) {
      continue;
    }
    if (!Number.isInteger(count) || count < 1) {
      continue;
    }
    seen.add(name.toLowerCase());
    options.push({ name, product_count: count });
    if (options.length >= CATALOG_BRAND_LIST_MAX) {
      break;
    }
  }
  return options;
}

// Brand matching ignores case, so a differently cased URL still selects the stored name.
export function resolveBrandFilter(raw: string, brands: BrandOption[]): string {
  const brand = sanitizeCatalogBrand(raw);
  if (!brand) {
    return "";
  }
  return brands.find((option) => option.name.toLowerCase() === brand.toLowerCase())?.name ?? brand;
}
