import { z } from "zod";

export const REVIEW_COMMENT_MAX = 500;

export const reviewSchema = z.object({
  rating: z.number().int("Rating must be a whole number").min(1, "Choose a rating from 1 to 5").max(5, "Choose a rating from 1 to 5"),
  comment: z.string().trim().max(REVIEW_COMMENT_MAX, "Comment must be at most 500 characters"),
});

export type ReviewFormValues = z.infer<typeof reviewSchema>;
