import { describe, expect, it } from "vitest";

import { formatAverageRating, isReviewRating, reviewCountLabel } from "./rating";

describe("formatAverageRating", () => {
  it("formats a rounded one-decimal average", () => {
    expect(formatAverageRating(4.26)).toBe("4.3");
    expect(formatAverageRating(5)).toBe("5.0");
  });

  it("returns 0.0 for empty or invalid averages", () => {
    expect(formatAverageRating(0)).toBe("0.0");
    expect(formatAverageRating(Number.NaN)).toBe("0.0");
  });
});

describe("reviewCountLabel", () => {
  it("labels empty, singular, and plural counts", () => {
    expect(reviewCountLabel(0)).toBe("No reviews yet");
    expect(reviewCountLabel(1)).toBe("1 review");
    expect(reviewCountLabel(4)).toBe("4 reviews");
  });
});

describe("isReviewRating", () => {
  it("accepts only integers from 1 to 5", () => {
    expect(isReviewRating(1)).toBe(true);
    expect(isReviewRating(5)).toBe(true);
    expect(isReviewRating(0)).toBe(false);
    expect(isReviewRating(4.5)).toBe(false);
  });
});
