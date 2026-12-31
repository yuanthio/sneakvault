import type { Category } from "./types";

function hasText(value: unknown): value is string {
  return typeof value === "string" && value.trim() !== "";
}

// The backend decides which categories are on the storefront. This only drops
// malformed or repeated rows, so any category an admin shows stays visible.
export function storeCategories(categories: Category[] | null | undefined): Category[] {
  if (!Array.isArray(categories)) {
    return [];
  }
  const seen = new Set<string>();
  return categories.filter((category) => {
    if (!hasText(category?.id) || !hasText(category.slug) || !hasText(category.name)) {
      return false;
    }
    if (seen.has(category.id)) {
      return false;
    }
    seen.add(category.id);
    return true;
  });
}

/** Finds the category for a /categories/[slug] page. Only an exact slug matches. */
export function findCategoryBySlug(categories: Category[] | null | undefined, slug: string): Category | null {
  return storeCategories(categories).find((category) => category.slug === slug) ?? null;
}

/** Resolves a ?category= filter the same way the backend does: slug or ID. */
export function findCategoryByFilter(categories: Category[], filter: string): Category | null {
  const value = filter.trim().toLowerCase();
  if (!value) {
    return null;
  }
  return (
    categories.find((category) => category.id.toLowerCase() === value) ??
    categories.find((category) => category.slug === value) ??
    null
  );
}

export function catalogHeading(categories: Category[], filter: string): string {
  if (!filter) {
    return "All footwear";
  }
  // Hidden and unknown categories look identical, and raw URL text is never echoed.
  return findCategoryByFilter(categories, filter)?.name ?? "Category unavailable";
}
