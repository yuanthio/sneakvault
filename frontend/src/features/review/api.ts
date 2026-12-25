import { api } from "@/lib/api";

import type { ApiSuccess } from "@/features/catalog";
import type {
  AdminReview,
  CreateReviewPayload,
  MemberReview,
  ProductReviews,
  ProductReviewsPage,
  ReviewMeta,
  UpdateReviewPayload,
} from "./types";

const emptyMeta = (page: number, pageSize: number, total: number): ReviewMeta => ({
  page,
  page_size: pageSize,
  total_items: total,
  total_pages: total === 0 ? 0 : 1,
});

export async function listProductReviews(
  slug: string,
  page = 1,
  pageSize = 20,
): Promise<ProductReviewsPage> {
  const { data } = await api.get<ApiSuccess<ProductReviews> & { meta?: ReviewMeta }>(
    `/products/${encodeURIComponent(slug)}/reviews`,
    { params: { page, page_size: pageSize } },
  );
  return {
    ...data.data,
    meta: data.meta ?? emptyMeta(page, pageSize, data.data.review_count),
  };
}

export async function listMyReviews(page = 1, pageSize = 100): Promise<{ items: MemberReview[]; meta: ReviewMeta }> {
  const { data } = await api.get<ApiSuccess<MemberReview[]> & { meta?: ReviewMeta }>("/reviews", {
    params: { page, page_size: pageSize },
  });
  return {
    items: data.data,
    meta: data.meta ?? emptyMeta(page, pageSize, data.data.length),
  };
}

export async function listAllMyReviews(): Promise<MemberReview[]> {
  const first = await listMyReviews(1, 100);
  const items = [...first.items];
  for (let page = 2; page <= first.meta.total_pages; page += 1) {
    const next = await listMyReviews(page, 100);
    items.push(...next.items);
  }
  return items;
}

export async function createReview(payload: CreateReviewPayload): Promise<MemberReview> {
  const { data } = await api.post<ApiSuccess<MemberReview>>("/reviews", payload);
  return data.data;
}

export async function updateReview(reviewId: string, payload: UpdateReviewPayload): Promise<MemberReview> {
  const { data } = await api.put<ApiSuccess<MemberReview>>(`/reviews/${reviewId}`, payload);
  return data.data;
}

export async function deleteReview(reviewId: string): Promise<void> {
  await api.delete(`/reviews/${reviewId}`);
}

export async function listAdminReviews(
  page = 1,
  pageSize = 20,
): Promise<{ items: AdminReview[]; meta: ReviewMeta }> {
  const { data } = await api.get<ApiSuccess<AdminReview[]> & { meta?: ReviewMeta }>("/admin/reviews", {
    params: { page, page_size: pageSize },
  });
  return {
    items: data.data,
    meta: data.meta ?? emptyMeta(page, pageSize, data.data.length),
  };
}

export async function setAdminReviewVisibility(reviewId: string, isHidden: boolean): Promise<AdminReview> {
  const { data } = await api.put<ApiSuccess<AdminReview>>(`/admin/reviews/${reviewId}/visibility`, {
    is_hidden: isHidden,
  });
  return data.data;
}
