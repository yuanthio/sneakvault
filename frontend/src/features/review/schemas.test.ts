import { describe, expect, it } from "vitest";

import { reviewSchema } from "./schemas";

describe("reviewSchema", () => {
  it("accepts a valid rating and optional comment", () => {
    const parsed = reviewSchema.safeParse({ rating: 5, comment: "  Great pair  " });
    expect(parsed.success).toBe(true);
    if (parsed.success) {
      expect(parsed.data.comment).toBe("Great pair");
    }
  });

  it("accepts an empty comment", () => {
    const parsed = reviewSchema.safeParse({ rating: 4, comment: "   " });
    expect(parsed.success).toBe(true);
  });

  it("rejects ratings outside 1-5 and comments longer than 500 characters", () => {
    expect(reviewSchema.safeParse({ rating: 0, comment: "" }).success).toBe(false);
    expect(reviewSchema.safeParse({ rating: 6, comment: "" }).success).toBe(false);
    expect(reviewSchema.safeParse({ rating: 4.5, comment: "" }).success).toBe(false);
    expect(reviewSchema.safeParse({ rating: 3, comment: "x".repeat(501) }).success).toBe(false);
  });
});
