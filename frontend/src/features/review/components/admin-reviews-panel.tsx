"use client";

import Link from "next/link";
import { useState } from "react";
import { toast } from "sonner";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { PageControls } from "@/components/ui/page-controls";
import { AdminListSkeleton } from "@/features/admin/components/admin-list-skeleton";
import { ConfirmActionDialog } from "@/features/admin/components/confirm-action-dialog";
import { hideReviewConfirm } from "@/features/admin/confirm";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";

import { useAdminReviewVisibilityMutation, useAdminReviewsQuery } from "../hooks";
import { RatingStars } from "./rating-stars";

export function AdminReviewsPanel() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const user = useAuthStore((state) => state.user);
  const [page, setPage] = useState(1);
  const [pendingHide, setPendingHide] = useState<{ id: string; productName: string } | null>(null);
  const reviewsQuery = useAdminReviewsQuery(page, Boolean(accessToken) && user?.role === "admin");
  const visibilityMutation = useAdminReviewVisibilityMutation();

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <h1 className="font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">Reviews</h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Hidden reviews stay off the product page and out of the public average.
        </p>
      </FadeIn>

      {reviewsQuery.isLoading ? <AdminListSkeleton /> : null}
      {reviewsQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(reviewsQuery.error, "Unable to load reviews")}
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
              onClick={() => {
                if (review.is_hidden) {
                  visibilityMutation.mutate(
                    { reviewId: review.id, isHidden: false },
                    {
                      onSuccess: () => toast.success("Review is visible again"),
                      onError: (error) => toast.error(getErrorMessage(error, "Unable to show review")),
                    },
                  );
                  return;
                }
                setPendingHide({ id: review.id, productName: review.product_name });
              }}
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

      <ConfirmActionDialog
        open={pendingHide !== null}
        copy={pendingHide ? hideReviewConfirm(pendingHide.productName) : null}
        pending={visibilityMutation.isPending}
        onOpenChange={(open) => {
          if (!open) {
            setPendingHide(null);
          }
        }}
        onConfirm={() => {
          if (!pendingHide) {
            return;
          }
          visibilityMutation.mutate(
            { reviewId: pendingHide.id, isHidden: true },
            {
              onSuccess: () => {
                toast.success("Review hidden");
                setPendingHide(null);
              },
              onError: (error) => toast.error(getErrorMessage(error, "Unable to hide review")),
            },
          );
        }}
      />
    </div>
  );
}
