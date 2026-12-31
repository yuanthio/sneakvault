package service

import (
	"context"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/review/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/review/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/review/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/review/repository"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

const deliveredStatus = "DELIVERED"

// ReviewService manages product reviews and moderation visibility.
type ReviewService struct {
	repo      repository.ReviewRepository
	products  contracts.ActiveProductReader
	purchases contracts.DeliveredPurchaseReader
}

func NewReviewService(
	repo repository.ReviewRepository,
	products contracts.ActiveProductReader,
	purchases contracts.DeliveredPurchaseReader,
) *ReviewService {
	return &ReviewService{repo: repo, products: products, purchases: purchases}
}

func (s *ReviewService) Create(
	ctx context.Context,
	userID uuid.UUID,
	req dto.CreateReviewRequest,
) (*dto.MemberReviewResponse, error) {
	productID, orderNumber, rating, comment, err := parseCreateInput(req)
	if err != nil {
		return nil, err
	}

	exists, err := s.products.ProductExistsActive(ctx, productID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, apperrors.NotFound("product not found")
	}

	order, err := s.purchases.FindOwnedOrderByNumber(ctx, userID, orderNumber)
	if err != nil {
		return nil, err
	}
	if order.Status != deliveredStatus {
		return nil, apperrors.Validation("order is not delivered")
	}

	contains, err := s.purchases.OrderContainsProduct(ctx, order.ID, productID)
	if err != nil {
		return nil, err
	}
	if !contains {
		return nil, apperrors.Validation("product is not in this order")
	}

	alreadyReviewed, err := s.repo.HasReview(ctx, userID, productID)
	if err != nil {
		return nil, err
	}
	if alreadyReviewed {
		return nil, apperrors.Conflict("you already reviewed this product")
	}

	review := &entity.Review{
		UserID:    userID,
		ProductID: productID,
		OrderID:   order.ID,
		Rating:    rating,
		Comment:   comment,
	}
	if err := s.repo.Create(ctx, review); err != nil {
		return nil, err
	}
	stored, err := s.repo.FindByID(ctx, review.ID)
	if err != nil {
		return nil, err
	}
	resp := dto.ToMemberReviewResponse(*stored)
	return &resp, nil
}

func (s *ReviewService) ListMine(
	ctx context.Context,
	userID uuid.UUID,
	productIDRaw string,
	page, pageSize int,
) ([]dto.MemberReviewResponse, response.Meta, error) {
	var productID *uuid.UUID
	if trimmed := strings.TrimSpace(productIDRaw); trimmed != "" {
		parsed, err := uuid.Parse(trimmed)
		if err != nil {
			return nil, response.Meta{}, apperrors.Validation("invalid product_id")
		}
		productID = &parsed
	}

	pagination := response.NormalizePagination(page, pageSize)
	items, total, err := s.repo.ListByUserID(ctx, userID, productID, pagination.PageSize, pagination.Offset())
	if err != nil {
		return nil, response.Meta{}, err
	}
	out := make([]dto.MemberReviewResponse, 0, len(items))
	for _, item := range items {
		out = append(out, dto.ToMemberReviewResponse(item))
	}
	return out, response.BuildMeta(pagination.Page, pagination.PageSize, total), nil
}

func (s *ReviewService) GetMine(ctx context.Context, userID, reviewID uuid.UUID) (*dto.MemberReviewResponse, error) {
	review, err := s.repo.FindOwnedByID(ctx, reviewID, userID)
	if err != nil {
		return nil, err
	}
	resp := dto.ToMemberReviewResponse(*review)
	return &resp, nil
}

func (s *ReviewService) Update(
	ctx context.Context,
	userID, reviewID uuid.UUID,
	req dto.UpdateReviewRequest,
) (*dto.MemberReviewResponse, error) {
	rating, comment, err := parseRatingAndComment(req.Rating, req.Comment)
	if err != nil {
		return nil, err
	}
	if _, err := s.requireOwnedReview(ctx, userID, reviewID); err != nil {
		return nil, err
	}
	if _, err := s.repo.UpdateOwned(ctx, reviewID, userID, rating, comment); err != nil {
		return nil, err
	}
	// Reload through the joined read so product_slug stays populated after the update.
	stored, err := s.repo.FindOwnedByID(ctx, reviewID, userID)
	if err != nil {
		return nil, err
	}
	resp := dto.ToMemberReviewResponse(*stored)
	return &resp, nil
}

func (s *ReviewService) Delete(ctx context.Context, userID, reviewID uuid.UUID) error {
	review, err := s.requireOwnedReview(ctx, userID, reviewID)
	if err != nil {
		return err
	}
	// Hidden reviews stay in place so moderation cannot be bypassed by delete-and-repost.
	if review.IsHidden {
		return apperrors.Forbidden("hidden reviews cannot be deleted")
	}
	if err := s.repo.DeleteOwnedVisible(ctx, reviewID, userID); err != nil {
		if appErr, ok := apperrors.AsAppError(err); ok && appErr.Kind == apperrors.KindNotFound {
			current, findErr := s.repo.FindOwnedByID(ctx, reviewID, userID)
			if findErr == nil && current.IsHidden {
				return apperrors.Forbidden("hidden reviews cannot be deleted")
			}
		}
		return err
	}
	return nil
}

func (s *ReviewService) ListPublic(
	ctx context.Context,
	slug string,
	page, pageSize int,
) (*dto.ProductReviewsResponse, response.Meta, error) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil, response.Meta{}, apperrors.Validation("slug is required")
	}
	// PostgreSQL rejects this text, and no stored slug can contain it.
	if !utf8.ValidString(slug) || strings.ContainsRune(slug, 0) {
		return nil, response.Meta{}, apperrors.NotFound("product not found")
	}

	productID, err := s.products.FindActiveProductIDBySlug(ctx, slug)
	if err != nil {
		return nil, response.Meta{}, err
	}

	pagination := response.NormalizePagination(page, pageSize)
	items, total, average, err := s.repo.ListVisibleByProductID(ctx, productID, pagination.PageSize, pagination.Offset())
	if err != nil {
		return nil, response.Meta{}, err
	}

	reviews := make([]dto.PublicReviewResponse, 0, len(items))
	for _, item := range items {
		reviews = append(reviews, dto.ToPublicReviewResponse(item))
	}
	return &dto.ProductReviewsResponse{
		AverageRating: roundAverage(average),
		ReviewCount:   total,
		Reviews:       reviews,
	}, response.BuildMeta(pagination.Page, pagination.PageSize, total), nil
}

func (s *ReviewService) ListAdmin(
	ctx context.Context,
	page, pageSize int,
) ([]dto.AdminReviewResponse, response.Meta, error) {
	pagination := response.NormalizePagination(page, pageSize)
	items, total, err := s.repo.ListAdmin(ctx, pagination.PageSize, pagination.Offset())
	if err != nil {
		return nil, response.Meta{}, err
	}
	out := make([]dto.AdminReviewResponse, 0, len(items))
	for _, item := range items {
		out = append(out, dto.ToAdminReviewResponse(item))
	}
	return out, response.BuildMeta(pagination.Page, pagination.PageSize, total), nil
}

func (s *ReviewService) SetVisibility(
	ctx context.Context,
	reviewID uuid.UUID,
	hidden bool,
) (*dto.AdminReviewResponse, error) {
	review, err := s.repo.SetHidden(ctx, reviewID, hidden)
	if err != nil {
		return nil, err
	}
	resp := dto.ToAdminReviewResponse(*review)
	return &resp, nil
}

func (s *ReviewService) requireOwnedReview(ctx context.Context, userID, reviewID uuid.UUID) (*entity.Review, error) {
	review, err := s.repo.FindByID(ctx, reviewID)
	if err != nil {
		return nil, err
	}
	// Return the same not-found response so another member cannot probe review IDs.
	if !review.BelongsTo(userID) {
		return nil, apperrors.NotFound("review not found")
	}
	return review, nil
}

func parseCreateInput(req dto.CreateReviewRequest) (uuid.UUID, string, int, string, error) {
	productID, err := uuid.Parse(strings.TrimSpace(req.ProductID))
	if err != nil {
		return uuid.Nil, "", 0, "", apperrors.Validation("invalid product_id")
	}
	orderNumber := strings.TrimSpace(req.OrderNumber)
	if orderNumber == "" {
		return uuid.Nil, "", 0, "", apperrors.Validation("order_number is required")
	}
	rating, comment, err := parseRatingAndComment(req.Rating, req.Comment)
	if err != nil {
		return uuid.Nil, "", 0, "", err
	}
	return productID, orderNumber, rating, comment, nil
}

func parseRatingAndComment(rating int, comment string) (int, string, error) {
	if !entity.ValidRating(rating) {
		return 0, "", apperrors.Validation("rating must be an integer from 1 to 5")
	}
	if !entity.ValidComment(comment) {
		return 0, "", apperrors.Validation("comment must be at most 500 characters")
	}
	return rating, entity.NormalizeComment(comment), nil
}

func roundAverage(value float64) float64 {
	return math.Round(value*100) / 100
}
