package dto

import (
	"time"

	"github.com/yuanthio/sneakvault/backend/internal/modules/review/entity"
)

// CreateReviewRequest creates a review for a delivered purchase.
type CreateReviewRequest struct {
	ProductID   string `json:"product_id" binding:"required"`
	OrderNumber string `json:"order_number" binding:"required"`
	Rating      int    `json:"rating" binding:"required"`
	Comment     string `json:"comment"`
}

// UpdateReviewRequest changes the rating and comment of an owned review.
type UpdateReviewRequest struct {
	Rating  int    `json:"rating" binding:"required"`
	Comment string `json:"comment"`
}

// UpdateVisibilityRequest hides or republishes a review.
type UpdateVisibilityRequest struct {
	IsHidden *bool `json:"is_hidden" binding:"required"`
}

// PublicReviewResponse is a visible review shown on the product page.
type PublicReviewResponse struct {
	ID         string    `json:"id"`
	Rating     int       `json:"rating"`
	Comment    string    `json:"comment"`
	MemberName string    `json:"member_name"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ProductReviewsResponse is the public review summary for one product.
type ProductReviewsResponse struct {
	AverageRating float64                `json:"average_rating"`
	ReviewCount   int64                  `json:"review_count"`
	Reviews       []PublicReviewResponse `json:"reviews"`
}

// MemberReviewResponse is a review owned by the authenticated member.
type MemberReviewResponse struct {
	ID          string    `json:"id"`
	ProductID   string    `json:"product_id"`
	ProductSlug string    `json:"product_slug"`
	OrderID     string    `json:"order_id"`
	Rating      int       `json:"rating"`
	Comment     string    `json:"comment"`
	IsHidden    bool      `json:"is_hidden"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AdminReviewResponse is a review row for moderation, including hidden reviews.
type AdminReviewResponse struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	MemberName  string    `json:"member_name"`
	ProductID   string    `json:"product_id"`
	ProductName string    `json:"product_name"`
	ProductSlug string    `json:"product_slug"`
	OrderID     string    `json:"order_id"`
	Rating      int       `json:"rating"`
	Comment     string    `json:"comment"`
	IsHidden    bool      `json:"is_hidden"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func ToPublicReviewResponse(review entity.Review) PublicReviewResponse {
	return PublicReviewResponse{
		ID:         review.ID.String(),
		Rating:     review.Rating,
		Comment:    review.Comment,
		MemberName: review.MemberName,
		CreatedAt:  review.CreatedAt,
		UpdatedAt:  review.UpdatedAt,
	}
}

func ToMemberReviewResponse(review entity.Review) MemberReviewResponse {
	return MemberReviewResponse{
		ID:          review.ID.String(),
		ProductID:   review.ProductID.String(),
		ProductSlug: review.ProductSlug,
		OrderID:     review.OrderID.String(),
		Rating:      review.Rating,
		Comment:     review.Comment,
		IsHidden:    review.IsHidden,
		CreatedAt:   review.CreatedAt,
		UpdatedAt:   review.UpdatedAt,
	}
}

func ToAdminReviewResponse(review entity.Review) AdminReviewResponse {
	return AdminReviewResponse{
		ID:          review.ID.String(),
		UserID:      review.UserID.String(),
		MemberName:  review.MemberName,
		ProductID:   review.ProductID.String(),
		ProductName: review.ProductName,
		ProductSlug: review.ProductSlug,
		OrderID:     review.OrderID.String(),
		Rating:      review.Rating,
		Comment:     review.Comment,
		IsHidden:    review.IsHidden,
		CreatedAt:   review.CreatedAt,
		UpdatedAt:   review.UpdatedAt,
	}
}
