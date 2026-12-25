import type { ApiSuccess } from "@/features/catalog";

import type { ProductReviews, ProductReviewsPage, ReviewMeta } from "./types";

function getServerApiBaseUrl(): string {
  return (
    process.env.API_INTERNAL_BASE_URL ??
    process.env.NEXT_PUBLIC_API_BASE_URL ??
    "http://localhost:8080/api/v1"
  );
}

const emptyReviews: ProductReviewsPage = {
  average_rating: 0,
  review_count: 0,
  reviews: [],
  meta: { page: 1, page_size: 20, total_items: 0, total_pages: 0 },
};

export async function fetchProductReviews(slug: string): Promise<ProductReviewsPage> {
  const response = await fetch(
    `${getServerApiBaseUrl()}/products/${encodeURIComponent(slug)}/reviews?page=1&page_size=20`,
    {
      headers: { Accept: "application/json" },
      cache: "no-store",
    },
  );
  if (response.status === 404) {
    return emptyReviews;
  }
  if (!response.ok) {
    throw new Error(`Review API /products/${slug}/reviews failed with ${response.status}`);
  }
  const body = (await response.json()) as ApiSuccess<ProductReviews> & { meta?: ReviewMeta };
  return {
    ...body.data,
    meta: body.meta ?? emptyReviews.meta,
  };
}
