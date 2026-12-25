"use client";

import { Star } from "@phosphor-icons/react";

import { cn } from "@/lib/utils";

type RatingStarsProps = {
  value: number;
  onChange?: (rating: number) => void;
  disabled?: boolean;
  label?: string;
};

export function RatingStars({ value, onChange, disabled, label = "Rating" }: RatingStarsProps) {
  const interactive = Boolean(onChange) && !disabled;

  return (
    <div className="flex items-center gap-1" role={interactive ? "radiogroup" : "img"} aria-label={label}>
      {[1, 2, 3, 4, 5].map((rating) => {
        const filled = rating <= value;
        if (!interactive) {
          return (
            <Star
              key={rating}
              size={16}
              weight={filled ? "fill" : "regular"}
              className={filled ? "text-foreground" : "text-muted-foreground"}
              aria-hidden="true"
            />
          );
        }
        return (
          <button
            key={rating}
            type="button"
            role="radio"
            aria-checked={value === rating}
            aria-label={`${rating} star${rating === 1 ? "" : "s"}`}
            className={cn(
              "rounded-md p-0.5 text-muted-foreground transition-colors hover:text-foreground",
              filled ? "text-foreground" : null,
            )}
            onClick={() => onChange?.(rating)}
          >
            <Star size={20} weight={filled ? "fill" : "regular"} />
          </button>
        );
      })}
    </div>
  );
}
