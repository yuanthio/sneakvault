export function selectedCategoryLabel(
  categoryId: string,
  categories: { id: string; name: string }[] | undefined,
): string | null {
  const id = categoryId.trim();
  if (!id) {
    return null;
  }
  return categories?.find((category) => category.id === id)?.name ?? null;
}
