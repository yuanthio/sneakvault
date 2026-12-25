export type ReviewMeta = {
  page: number;
  page_size: number;
  total_items: number;
  total_pages: number;
};

export type PublicReview = {
  id: string;
  rating: number;
  comment: string;
  member_name: string;
  created_at: string;
  updated_at: string;
};

export type ProductReviews = {
  average_rating: number;
  review_count: number;
  reviews: PublicReview[];
};

export type ProductReviewsPage = ProductReviews & {
  meta: ReviewMeta;
};

export type MemberReview = {
  id: string;
  product_id: string;
  product_slug: string;
  order_id: string;
  rating: number;
  comment: string;
  is_hidden: boolean;
  created_at: string;
  updated_at: string;
};

export type AdminReview = {
  id: string;
  user_id: string;
  member_name: string;
  product_id: string;
  product_name: string;
  product_slug: string;
  order_id: string;
  rating: number;
  comment: string;
  is_hidden: boolean;
  created_at: string;
  updated_at: string;
};

export type CreateReviewPayload = {
  product_id: string;
  order_number: string;
  rating: number;
  comment: string;
};

export type UpdateReviewPayload = {
  rating: number;
  comment: string;
};
