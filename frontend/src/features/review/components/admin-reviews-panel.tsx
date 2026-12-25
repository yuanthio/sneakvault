"use client";

import Link from "next/link";
import { useState } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { PageControls } from "@/components/ui/page-controls";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";

import { useAdminReviewVisibilityMutation, useAdminReviewsQuery } from "../hooks";
import { RatingStars } from "./rating-stars";

export function AdminReviewsPanel() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const user = useAuthStore((state) => state.user);
  const [page, setPage] = useState(1);
  const reviewsQuery = useAdminReviewsQuery(page, Boolean(accessToken) && user?.role === "admin");
  const visibilityMutation = useAdminReviewVisibilityMutation();

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <h1 className="font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">Reviews</h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Hidden reviews stay off the product page and out of the public average.
        </p>
      </FadeIn>

      {reviewsQuery.isLoading ? <p className="text-sm text-muted-foreground">Loading reviews…</p> : null}
      {reviewsQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(reviewsQuery.error, "Unable to load reviews")}
        </p>
      ) : null}
      {visibilityMutation.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(visibilityMutation.error, "Unable to update review visibility")}
        </p>
      ) : null}

      <div className="space-y-3">
        {reviewsQuery.data?.items.map((review) => (
          <article key={review.id} className="space-y-3 border border-border bg-white p-4">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div className="space-y-1">
                <p className="font-medium">{review.product_name}</p>
                <p className="text-sm text-muted-foreground">
                  {review.member_name} · {new Date(review.created_at).toLocaleString("id-ID")}
                </p>
                <Link
                  href={`/products/${encodeURIComponent(review.product_slug)}`}
                  className="text-sm text-muted-foreground hover:text-foreground hover:underline underline-offset-4"
                >
                  View product
                </Link>
              </div>
              <div className="flex items-center gap-2">
                {review.is_hidden ? <Badge variant="outline">Hidden</Badge> : <Badge variant="secondary">Visible</Badge>}
                <RatingStars value={review.rating} label={`${review.rating} out of 5`} />
              </div>
            </div>
            <p className="whitespace-pre-wrap text-sm text-muted-foreground">{review.comment || "No comment."}</p>
            <Button
              type="button"
              variant="outline"
              disabled={visibilityMutation.isPending}
              onClick={() =>
                visibilityMutation.mutate({ reviewId: review.id, isHidden: !review.is_hidden })
              }
            >
              {review.is_hidden ? "Show on product page" : "Hide from product page"}
            </Button>
          </article>
        ))}
      </div>

      {reviewsQuery.data && reviewsQuery.data.items.length === 0 ? (
        <p className="text-sm text-muted-foreground">No reviews yet.</p>
      ) : null}

      <PageControls
        page={reviewsQuery.data?.meta.page ?? page}
        totalPages={reviewsQuery.data?.meta.total_pages ?? 1}
        disabled={reviewsQuery.isFetching}
        onPageChange={setPage}
      />
    </div>
  );
}
