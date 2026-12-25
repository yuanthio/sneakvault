"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";

import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { getErrorMessage } from "@/lib/errors";

import { REVIEW_COMMENT_MAX, reviewSchema, type ReviewFormValues } from "../schemas";
import { RatingStars } from "./rating-stars";

type ReviewFormProps = {
  fieldId: string;
  defaultValues?: ReviewFormValues;
  submitLabel: string;
  pending?: boolean;
  error?: unknown;
  onSubmit: (values: ReviewFormValues) => Promise<void> | void;
  onCancel?: () => void;
};

export function ReviewForm({
  fieldId,
  defaultValues,
  submitLabel,
  pending,
  error,
  onSubmit,
  onCancel,
}: ReviewFormProps) {
  const {
    register,
    handleSubmit,
    setValue,
    watch,
    formState: { errors },
  } = useForm<ReviewFormValues>({
    resolver: zodResolver(reviewSchema),
    defaultValues: defaultValues ?? { rating: 5, comment: "" },
  });
  const rating = watch("rating");
  const comment = watch("comment") ?? "";

  return (
    <form
      className="space-y-4"
      onSubmit={handleSubmit(async (values) => {
        await onSubmit(values);
      })}
    >
      <div className="space-y-2">
        <Label>Rating</Label>
        <RatingStars
          value={Number(rating) || 0}
          onChange={(next) => setValue("rating", next, { shouldValidate: true })}
          disabled={pending}
        />
        {errors.rating ? (
          <p className="text-sm text-destructive" role="alert">
            {errors.rating.message}
          </p>
        ) : null}
      </div>
      <div className="space-y-2">
        <Label htmlFor={fieldId}>Comment (optional)</Label>
        <textarea
          id={fieldId}
          rows={4}
          maxLength={REVIEW_COMMENT_MAX}
          disabled={pending}
          className="w-full rounded-lg border border-input bg-transparent px-2.5 py-2 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
          {...register("comment")}
        />
        <p className="text-xs text-muted-foreground">
          {comment.trim().length}/{REVIEW_COMMENT_MAX}
        </p>
        {errors.comment ? (
          <p className="text-sm text-destructive" role="alert">
            {errors.comment.message}
          </p>
        ) : null}
      </div>
      {error ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(error, "Unable to save this review")}
        </p>
      ) : null}
      <div className="flex flex-wrap gap-2">
        <Button type="submit" disabled={pending}>
          {pending ? "Saving…" : submitLabel}
        </Button>
        {onCancel ? (
          <Button type="button" variant="outline" disabled={pending} onClick={onCancel}>
            Cancel
          </Button>
        ) : null}
      </div>
    </form>
  );
}
