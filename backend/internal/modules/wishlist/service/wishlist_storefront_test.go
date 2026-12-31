package service

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/dto"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type hiddenDuringAddRepo struct{ *memoryWishlistRepo }

func (hiddenDuringAddRepo) Add(context.Context, uuid.UUID, uuid.UUID) error {
	return apperrors.NotFound("product not found")
}

func assertNotFound(t *testing.T, err error) {
	t.Helper()
	if appErr, ok := apperrors.AsAppError(err); !ok || appErr.Kind != apperrors.KindNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestWishlistHiddenProduct(t *testing.T) {
	ctx := context.Background()
	repo := newMemoryWishlistRepo()
	svc := NewWishlistService(repo)
	userID, productID := uuid.New(), uuid.New()
	req := dto.AddWishlistRequest{ProductID: productID.String()}
	repo.products[productID] = true

	if err := svc.Add(ctx, userID, req); err != nil {
		t.Fatal(err)
	}
	repo.products[productID] = false

	assertNotFound(t, svc.Add(ctx, uuid.New(), req))
	if err := svc.Remove(ctx, userID, productID); err != nil {
		t.Fatalf("member should still remove a hidden item: %v", err)
	}

	repo.products[productID] = true
	assertNotFound(t, NewWishlistService(hiddenDuringAddRepo{repo}).Add(ctx, userID, req))
}
