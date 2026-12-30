import { formatShoeSize } from "@/lib/format";
import { resolveProductImageSrc } from "@/lib/product-image";

import { DEFAULT_CATALOG_FILTERS, SHOE_SIZES } from "./filters";
import { catalogPagePath } from "./routes";
import { hasStock } from "./stock";
import { isTestCategory, storeCategories } from "./store-categories";
import type { Category, ProductListItem } from "./types";

export const LANDING_RAIL_SIZE = 8;
// One pool feeds both rails, with headroom for products from hidden test categories.
export const LANDING_FETCH_SIZE = 32;

export type SizeShortcut = {
  size: string;
  label: string;
  href: string;
};

export type LandingHero = {
  product: ProductListItem;
  imageSrc: string;
};

export type LandingContent = {
  hero: LandingHero | null;
  categories: Category[];
  carousel: ProductListItem[];
  newest: ProductListItem[];
  inStock: ProductListItem[];
  inStockEmptyLabel: string;
};

export const IN_STOCK_CATALOG_PATH = catalogPagePath({ ...DEFAULT_CATALOG_FILTERS, inStock: true });

export function sizeShortcuts(): SizeShortcut[] {
  return SHOE_SIZES.map((size) => ({
    size,
    label: formatShoeSize(size),
    href: catalogPagePath({ ...DEFAULT_CATALOG_FILTERS, size }),
  }));
}

export function productPath(slug: string): string {
  return `/products/${encodeURIComponent(slug)}`;
}

/** Accepts only absolute http(s) image URLs; anything else is treated as no image. */
export function landingImageSrc(url: unknown): string | null {
  if (typeof url !== "string" || url.trim() === "") {
    return null;
  }
  const candidate = url.trim();
  try {
    const parsed = new URL(candidate);
    if (parsed.protocol !== "https:" && parsed.protocol !== "http:") {
      return null;
    }
    if (parsed.username || parsed.password) {
      return null;
    }
  } catch {
    return null;
  }
  return resolveProductImageSrc(candidate);
}

function uniqueStoreProducts(products: ProductListItem[] | null | undefined): ProductListItem[] {
  if (!Array.isArray(products)) {
    return [];
  }
  const seen = new Set<string>();
  return products.filter((product) => {
    if (!product?.id || !product.slug?.trim() || seen.has(product.id)) {
      return false;
    }
    if (isTestCategory(product.category_slug, product.category_name)) {
      return false;
    }
    seen.add(product.id);
    return true;
  });
}

function availablePool(newest: ProductListItem[], inStock: ProductListItem[]): ProductListItem[] {
  // The two responses are cached separately; the newest copy wins so one product
  // never shows two different stock counts on the same page.
  const newestByID = new Map(newest.map((product) => [product.id, product]));
  const merged = [...inStock.map((product) => newestByID.get(product.id) ?? product), ...newest];
  return uniqueStoreProducts(merged).filter((product) => hasStock(product.total_stock));
}

function countOutside(pool: ProductListItem[], shown: ProductListItem[]): number {
  const shownIDs = new Set(shown.map((product) => product.id));
  return pool.filter((product) => !shownIDs.has(product.id)).length;
}

// In a small catalog the newest rail would absorb every in-stock product,
// so it gives some back until the second rail has a fair share.
function newestRailSize(newest: ProductListItem[], available: ProductListItem[], limit: number): number {
  let size = Math.min(limit, newest.length);
  const reserved = Math.min(limit, Math.floor(available.length / 2));
  const minimumReserve = available.length > 0 ? Math.max(1, reserved) : 0;
  while (size > 1 && countOutside(available, newest.slice(0, size)) < minimumReserve) {
    size -= 1;
  }
  return size;
}

export function splitLandingProducts(
  newestProducts: ProductListItem[],
  inStockProducts: ProductListItem[],
  limit = LANDING_RAIL_SIZE,
): { newest: ProductListItem[]; inStock: ProductListItem[]; hasAvailable: boolean } {
  const railSize = Number.isFinite(limit) ? Math.max(0, Math.floor(limit)) : 0;
  const newestPool = uniqueStoreProducts(newestProducts);
  const available = availablePool(newestPool, uniqueStoreProducts(inStockProducts));

  const newest = railSize === 0 ? [] : newestPool.slice(0, newestRailSize(newestPool, available, railSize));
  const shownIDs = new Set(newest.map((product) => product.id));
  const inStock = available.filter((product) => !shownIDs.has(product.id)).slice(0, railSize);

  return { newest, inStock, hasAvailable: available.length > 0 };
}

export function pickLandingHero(products: ProductListItem[]): LandingHero | null {
  const withImage = uniqueStoreProducts(products).flatMap((product) => {
    const imageSrc = landingImageSrc(product.primary_image);
    return imageSrc ? [{ product, imageSrc }] : [];
  });
  return withImage.find(({ product }) => hasStock(product.total_stock)) ?? withImage[0] ?? null;
}

function carouselProducts(products: ProductListItem[], hero: LandingHero | null): ProductListItem[] {
  const withImage = uniqueStoreProducts(products).filter((product) => landingImageSrc(product.primary_image));
  const others = hero ? withImage.filter((product) => product.id !== hero.product.id) : withImage;
  // Keep the carousel on a one-photo catalog even though it repeats the hero.
  return (others.length > 0 ? others : withImage).slice(0, LANDING_RAIL_SIZE);
}

export function buildLandingContent(input: {
  categories: Category[];
  newest: ProductListItem[];
  inStock: ProductListItem[];
}): LandingContent {
  const { newest, inStock, hasAvailable } = splitLandingProducts(input.newest, input.inStock);
  const shown = [...newest, ...inStock];
  const hero = pickLandingHero(shown);

  return {
    hero,
    categories: storeCategories(input.categories),
    carousel: carouselProducts(shown, hero),
    newest,
    inStock,
    inStockEmptyLabel: hasAvailable
      ? "Every in-stock pair is already shown under Newest products."
      : "No pairs currently have size stock.",
  };
}
