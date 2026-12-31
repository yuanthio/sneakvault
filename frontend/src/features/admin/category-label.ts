import { isCategoryHidden } from "./category-form";

type LabeledCategory = { id: string; name: string; is_storefront?: boolean };

export function adminCategoryLabel(category: LabeledCategory): string {
  return isCategoryHidden(category) ? `${category.name} (hidden)` : category.name;
}

export function selectedCategoryLabel(
  categoryId: string,
  categories: LabeledCategory[] | undefined,
): string | null {
  const id = categoryId.trim();
  if (!id) {
    return null;
  }
  const category = categories?.find((item) => item.id === id);
  return category ? adminCategoryLabel(category) : null;
}

export function hiddenCategoryIDs(categories: LabeledCategory[] | undefined): Set<string> {
  return new Set((categories ?? []).filter(isCategoryHidden).map((category) => category.id));
}
