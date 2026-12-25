export type ReviewableOrderItem = {
  product_id: string;
  product_slug: string;
  product_name: string;
};

export function uniqueOrderProducts(items: ReviewableOrderItem[]): ReviewableOrderItem[] {
  const seen = new Map<string, ReviewableOrderItem>();
  for (const item of items) {
    const productId = item.product_id?.trim() ?? "";
    if (!productId || seen.has(productId)) {
      continue;
    }
    seen.set(productId, {
      product_id: productId,
      product_slug: item.product_slug,
      product_name: item.product_name,
    });
  }
  return [...seen.values()];
}

export function findMemberReviewForProduct<T extends { product_id: string }>(
  reviews: T[],
  productId: string,
): T | undefined {
  return reviews.find((review) => review.product_id === productId);
}

// Prefer the cached review once it arrives, and ignore a review the member just deleted
// until that cache update lands.
export function resolveDisplayedReview<T extends { id: string }>(
  cached: T | undefined,
  saved: T | undefined,
  removedId: string | null,
): T | undefined {
  if (cached && cached.id !== removedId) {
    return cached;
  }
  if (saved && saved.id !== removedId) {
    return saved;
  }
  return undefined;
}
