"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import {
  createReview,
  deleteReview,
  listAdminReviews,
  listAllMyReviews,
  listProductReviews,
  setAdminReviewVisibility,
  updateReview,
} from "./api";
import type { CreateReviewPayload, MemberReview, ProductReviewsPage, UpdateReviewPayload } from "./types";

export const reviewKeys = {
  all: ["reviews"] as const,
  product: (slug: string, page: number) => [...reviewKeys.all, "product", slug, page] as const,
  mine: () => [...reviewKeys.all, "mine"] as const,
  admin: (page: number) => [...reviewKeys.all, "admin", page] as const,
};

export function useProductReviewsQuery(slug: string, page: number, initialData?: ProductReviewsPage) {
  return useQuery({
    queryKey: reviewKeys.product(slug, page),
    queryFn: () => listProductReviews(slug, page),
    initialData: page === 1 ? initialData : undefined,
    // Hidden and republished reviews must reach an open product tab without a 15s stale window.
    staleTime: 0,
    refetchOnMount: "always",
    refetchOnWindowFocus: true,
    refetchInterval: 15_000,
    enabled: Boolean(slug),
  });
}

export function useMyReviewsQuery(enabled: boolean) {
  return useQuery({
    queryKey: reviewKeys.mine(),
    queryFn: listAllMyReviews,
    enabled,
    staleTime: 15_000,
  });
}

export function useAdminReviewsQuery(page: number, enabled: boolean) {
  return useQuery({
    queryKey: reviewKeys.admin(page),
    queryFn: () => listAdminReviews(page),
    enabled,
  });
}

function invalidateReviews(queryClient: ReturnType<typeof useQueryClient>) {
  return queryClient.invalidateQueries({ queryKey: reviewKeys.all });
}

function replaceMineReview(queryClient: ReturnType<typeof useQueryClient>, review: MemberReview) {
  queryClient.setQueryData<MemberReview[]>(reviewKeys.mine(), (current) => {
    const list = current ?? [];
    const rest = list.filter((item) => item.id !== review.id && item.product_id !== review.product_id);
    return [review, ...rest];
  });
}

function dropMineReview(queryClient: ReturnType<typeof useQueryClient>, reviewId: string) {
  queryClient.setQueryData<MemberReview[]>(reviewKeys.mine(), (current) =>
    (current ?? []).filter((item) => item.id !== reviewId),
  );
}

export function useCreateReviewMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateReviewPayload) => createReview(payload),
    onSuccess: async (created) => {
      replaceMineReview(queryClient, created);
      await invalidateReviews(queryClient);
    },
  });
}

export function useUpdateReviewMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ reviewId, payload }: { reviewId: string; payload: UpdateReviewPayload }) =>
      updateReview(reviewId, payload),
    onSuccess: async (updated) => {
      replaceMineReview(queryClient, updated);
      await invalidateReviews(queryClient);
    },
  });
}

export function useDeleteReviewMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: deleteReview,
    onSuccess: async (_result, reviewId) => {
      dropMineReview(queryClient, reviewId);
      await invalidateReviews(queryClient);
    },
  });
}

export function useAdminReviewVisibilityMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ reviewId, isHidden }: { reviewId: string; isHidden: boolean }) =>
      setAdminReviewVisibility(reviewId, isHidden),
    onSuccess: async () => {
      await invalidateReviews(queryClient);
    },
  });
}
