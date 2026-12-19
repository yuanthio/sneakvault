package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/repository"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// WishlistService manages member saved products.
type WishlistService struct {
	repo repository.WishlistRepository
}

func NewWishlistService(repo repository.WishlistRepository) *WishlistService {
	return &WishlistService{repo: repo}
}

func (s *WishlistService) List(ctx context.Context, userID uuid.UUID) ([]dto.WishlistItemResponse, error) {
	items, err := s.repo.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.WishlistItemResponse, 0, len(items))
	for _, item := range items {
		out = append(out, dto.WishlistItemResponse{
			ProductID:    item.ProductID.String(),
			Name:         item.Name,
			Slug:         item.Slug,
			Brand:        item.Brand,
			MinPrice:     item.MinPrice,
			MaxPrice:     item.MaxPrice,
			TotalStock:   item.TotalStock,
			PrimaryImage: item.PrimaryImage,
			CreatedAt:    item.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return out, nil
}

func (s *WishlistService) Add(ctx context.Context, userID uuid.UUID, req dto.AddWishlistRequest) error {
	productID, err := uuid.Parse(strings.TrimSpace(req.ProductID))
	if err != nil {
		return apperrors.Validation("invalid product_id")
	}
	exists, err := s.repo.ProductExistsActive(ctx, productID)
	if err != nil {
		return err
	}
	if !exists {
		return apperrors.NotFound("product not found")
	}
	return s.repo.Add(ctx, userID, productID)
}

func (s *WishlistService) Remove(ctx context.Context, userID, productID uuid.UUID) error {
	return s.repo.Remove(ctx, userID, productID)
}
