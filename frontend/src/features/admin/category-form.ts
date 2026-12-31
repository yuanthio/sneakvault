import type { CategoryValues } from "./schemas";
import type { AdminCategory, UpsertCategoryPayload } from "./types";

export const EMPTY_CATEGORY_FORM: CategoryValues = {
  name: "",
  slug: "",
  description: "",
  is_storefront: true,
};

/** Anything other than an explicit true is treated as hidden. */
export function isCategoryHidden(category: { is_storefront?: unknown }): boolean {
  return category.is_storefront !== true;
}

export function categoryFormValues(category: AdminCategory): CategoryValues {
  return {
    name: category.name,
    slug: category.slug,
    description: category.description ?? "",
    is_storefront: !isCategoryHidden(category),
  };
}

/**
 * Builds the request body. On update the flag is sent only when the admin changed
 * it, so saving other fields from a stale form cannot undo a visibility change
 * made elsewhere.
 */
export function categoryPayload(values: CategoryValues, original?: AdminCategory | null): UpsertCategoryPayload {
  const payload: UpsertCategoryPayload = {
    name: values.name.trim(),
    slug: values.slug.trim(),
    description: values.description.trim(),
  };
  if (!original || values.is_storefront !== !isCategoryHidden(original)) {
    payload.is_storefront = values.is_storefront;
  }
  return payload;
}

export function categorySavedMessage(saved: AdminCategory, original?: AdminCategory | null): string {
  const hidden = isCategoryHidden(saved);
  if (!original) {
    return hidden ? "Category created and hidden from the storefront" : "Category created";
  }
  if (hidden === isCategoryHidden(original)) {
    return "Category updated";
  }
  return hidden ? "Category hidden from the storefront" : "Category is now visible on the storefront";
}

/** Maps a save failure by error code to a field error, or null to use a toast. */
export function categoryFieldError(code: string | undefined): { field: "slug"; message: string } | null {
  // The slug is the only unique column on categories.
  return code === "conflict" ? { field: "slug", message: "Another category already uses this slug" } : null;
}

export function categoryDeleteErrorMessage(code: string | undefined): string | null {
  if (code === "conflict") {
    return "This category still has products. Move them first, or hide the category from the storefront.";
  }
  return null;
}

export function storefrontHint(visible: boolean): string {
  return visible
    ? "Shoppers can find this category and buy its active products."
    : "This category and all of its products are hidden and cannot be bought. Past orders stay intact.";
}
