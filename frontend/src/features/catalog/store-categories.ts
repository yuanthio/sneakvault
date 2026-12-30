import type { Category } from "./types";

// Categories have no storefront flag, so leftovers are matched by name. A deny list
// keeps real categories that an admin adds later visible on the storefront.
const TEST_CATEGORY_PATTERNS = [
  // Fixtures created by backend/tests/integration (8-char UUID suffix).
  /^(?:race-cat|coupon-race|preview-cat)-[0-9a-f]{8}$/,
  // Manual leftovers such as "test", "test-2", "testing-category", "kategori-tes".
  /^(?:(?:cat|category|kategori)-)?(?:test|tests|testing|tes|dummy)(?:-(?:cat|category|kategori))?(?:-?\d+)?$/,
];

function toSlug(value: unknown): string {
  if (typeof value !== "string") {
    return "";
  }
  return value
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
}

export function isTestCategory(slug: string, name: string): boolean {
  return [toSlug(slug), toSlug(name)].some(
    (value) => value !== "" && TEST_CATEGORY_PATTERNS.some((pattern) => pattern.test(value)),
  );
}

export function storeCategories(categories: Category[] | null | undefined): Category[] {
  if (!Array.isArray(categories)) {
    return [];
  }
  const seen = new Set<string>();
  return categories.filter((category) => {
    if (!category?.id || !category.slug?.trim() || !category.name?.trim()) {
      return false;
    }
    if (seen.has(category.id) || isTestCategory(category.slug, category.name)) {
      return false;
    }
    seen.add(category.id);
    return true;
  });
}
