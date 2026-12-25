"use client";

import { useState } from "react";

import { PageControls } from "@/components/ui/page-controls";
import { getErrorMessage } from "@/lib/errors";

import { useProductReviewsQuery } from "../hooks";
import { formatAverageRating, reviewCountLabel } from "../rating";
import type { ProductReviewsPage } from "../types";
import { RatingStars } from "./rating-stars";

type ProductReviewsSectionProps = {
  slug: string;
  initialReviews: ProductReviewsPage;
};

export function ProductReviewsSection({ slug, initialReviews }: ProductReviewsSectionProps) {
  const [page, setPage] = useState(1);
  const reviewsQuery = useProductReviewsQuery(slug, page, initialReviews);
  const data = reviewsQuery.data ?? (page === 1 ? initialReviews : undefined);

  if (!data) {
    return (
      <section className="mt-14 space-y-6 border-t border-border/70 pt-10">
        <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold tracking-tight">Reviews</h2>
        <p className="text-sm text-muted-foreground">Loading reviews…</p>
      </section>
    );
  }

  return (
    <section className="mt-14 space-y-6 border-t border-border/70 pt-10">
      <div className="space-y-2">
        <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold tracking-tight">Reviews</h2>
        <div className="flex flex-wrap items-center gap-3">
          <p className="font-[family-name:var(--font-display)] text-3xl font-extrabold tabular-nums">
            {formatAverageRating(data.average_rating)}
          </p>
          <RatingStars value={Math.round(data.average_rating)} label="Average rating" />
          <p className="text-sm text-muted-foreground">{reviewCountLabel(data.review_count)}</p>
        </div>
      </div>

      {reviewsQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(reviewsQuery.error, "Unable to load reviews")}
        </p>
      ) : null}

      {data.reviews.length === 0 ? (
        <p className="text-sm text-muted-foreground">No public reviews for this pair yet.</p>
      ) : (
        <ul className="divide-y divide-border/70 rounded-xl border border-border/80">
          {data.reviews.map((review) => (
            <li key={review.id} className="space-y-2 px-4 py-4">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="text-sm font-medium">{review.member_name}</p>
                <p className="text-xs text-muted-foreground">
                  {new Date(review.created_at).toLocaleDateString("id-ID")}
                </p>
              </div>
              <RatingStars value={review.rating} label={`${review.rating} out of 5`} />
              {review.comment ? (
                <p className="whitespace-pre-wrap text-sm leading-relaxed text-muted-foreground">{review.comment}</p>
              ) : (
                <p className="text-sm text-muted-foreground">No comment.</p>
              )}
            </li>
          ))}
        </ul>
      )}

      <PageControls
        page={data.meta.page}
        totalPages={data.meta.total_pages}
        disabled={reviewsQuery.isFetching}
        onPageChange={setPage}
      />
    </section>
  );
}
