"use client";

import { useState } from "react";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { getErrorMessage } from "@/lib/errors";

import {
  useCreateReviewMutation,
  useDeleteReviewMutation,
  useMyReviewsQuery,
  useUpdateReviewMutation,
} from "../hooks";
import {
  findMemberReviewForProduct,
  resolveDisplayedReview,
  uniqueOrderProducts,
  type ReviewableOrderItem,
} from "../order-products";
import type { ReviewFormValues } from "../schemas";
import type { MemberReview } from "../types";
import { RatingStars } from "./rating-stars";
import { ReviewForm } from "./review-form";

type OrderReviewSectionProps = {
  orderNumber: string;
  items: ReviewableOrderItem[];
};

export function OrderReviewSection({ orderNumber, items }: OrderReviewSectionProps) {
  const products = uniqueOrderProducts(items);
  const reviewsQuery = useMyReviewsQuery(true);

  if (items.length > 0 && products.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        Reviews are unavailable for this order until product details finish loading.
      </p>
    );
  }

  if (products.length === 0) {
    return null;
  }

  return (
    <section className="space-y-4">
      <div>
        <h2 className="font-[family-name:var(--font-display)] text-xl font-bold">Reviews</h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Share a rating for each pair after this order is delivered.
        </p>
      </div>
      {reviewsQuery.isLoading ? <p className="text-sm text-muted-foreground">Loading your reviews…</p> : null}
      {reviewsQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(reviewsQuery.error, "Unable to load your reviews")}
        </p>
      ) : null}
      {reviewsQuery.data
        ? products.map((product) => (
            <OrderProductReviewCard
              key={product.product_id}
              orderNumber={orderNumber}
              product={product}
              review={findMemberReviewForProduct(reviewsQuery.data, product.product_id)}
            />
          ))
        : null}
    </section>
  );
}

type OrderProductReviewCardProps = {
  orderNumber: string;
  product: ReviewableOrderItem;
  review?: MemberReview;
};

function OrderProductReviewCard({ orderNumber, product, review }: OrderProductReviewCardProps) {
  const createMutation = useCreateReviewMutation();
  const updateMutation = useUpdateReviewMutation();
  const deleteMutation = useDeleteReviewMutation();
  const [editing, setEditing] = useState(false);
  const [savedReview, setSavedReview] = useState<MemberReview | undefined>();
  const [removedReviewId, setRemovedReviewId] = useState<string | null>(null);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const displayedReview = resolveDisplayedReview(review, savedReview, removedReviewId);
  const pending = createMutation.isPending || updateMutation.isPending || deleteMutation.isPending;
  const mutationError = createMutation.error ?? updateMutation.error ?? deleteMutation.error;

  const onCreate = async (values: ReviewFormValues) => {
    const created = await createMutation.mutateAsync({
      product_id: product.product_id,
      order_number: orderNumber,
      rating: values.rating,
      comment: values.comment,
    });
    setSavedReview(created);
    setRemovedReviewId(null);
    setEditing(false);
  };

  const onUpdate = async (values: ReviewFormValues) => {
    if (!displayedReview) {
      return;
    }
    const updated = await updateMutation.mutateAsync({
      reviewId: displayedReview.id,
      payload: { rating: values.rating, comment: values.comment },
    });
    setSavedReview(updated);
    setEditing(false);
  };

  const onDelete = async () => {
    if (!displayedReview || displayedReview.is_hidden) {
      return;
    }
    const reviewId = displayedReview.id;
    await deleteMutation.mutateAsync(reviewId);
    setRemovedReviewId(reviewId);
    setSavedReview(undefined);
    setConfirmDelete(false);
    setEditing(false);
  };

  return (
    <article className="space-y-4 rounded-xl border border-border/80 px-4 py-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="font-medium">{product.product_name}</h3>
        {displayedReview?.is_hidden ? <Badge variant="outline">Hidden by store</Badge> : null}
      </div>

      {displayedReview && !editing ? (
        <div className="space-y-3">
          <RatingStars value={displayedReview.rating} label={`Your rating for ${product.product_name}`} />
          <p className="whitespace-pre-wrap text-sm text-muted-foreground">
            {displayedReview.comment || "No comment."}
          </p>
          {displayedReview.is_hidden ? (
            <p className="text-sm text-muted-foreground">
              This review is hidden from the product page. You can edit it, but deleting is locked while it stays hidden.
            </p>
          ) : null}
          <div className="flex flex-wrap gap-2">
            <Button type="button" variant="outline" disabled={pending} onClick={() => setEditing(true)}>
              Edit review
            </Button>
            {!displayedReview.is_hidden ? (
              <Button
                type="button"
                variant="destructive"
                disabled={pending}
                onClick={() => setConfirmDelete(true)}
              >
                Delete review
              </Button>
            ) : null}
          </div>
        </div>
      ) : (
        <ReviewForm
          key={displayedReview?.id ?? `new-${product.product_id}`}
          fieldId={`review-comment-${product.product_id}`}
          defaultValues={
            displayedReview
              ? { rating: displayedReview.rating, comment: displayedReview.comment }
              : { rating: 5, comment: "" }
          }
          submitLabel={displayedReview ? "Save review" : "Submit review"}
          pending={pending}
          error={mutationError}
          onSubmit={displayedReview ? onUpdate : onCreate}
          onCancel={displayedReview ? () => setEditing(false) : undefined}
        />
      )}

      {confirmDelete ? (
        <div className="space-y-3 rounded-lg border border-border/80 px-3 py-3" role="alertdialog">
          <p className="text-sm font-medium">Delete this review?</p>
          <div className="flex flex-wrap gap-2">
            <Button type="button" variant="destructive" disabled={pending} onClick={() => void onDelete()}>
              {deleteMutation.isPending ? "Deleting…" : "Yes, delete"}
            </Button>
            <Button type="button" variant="outline" disabled={pending} onClick={() => setConfirmDelete(false)}>
              Keep review
            </Button>
          </div>
        </div>
      ) : null}

      {mutationError && displayedReview && !editing ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(mutationError, "Unable to update this review")}
        </p>
      ) : null}
    </article>
  );
}
