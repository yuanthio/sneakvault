package service

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/entity"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type memoryWishlistRepo struct {
	items    map[uuid.UUID]map[uuid.UUID]entity.ListItem
	products map[uuid.UUID]bool
}

func newMemoryWishlistRepo() *memoryWishlistRepo {
	return &memoryWishlistRepo{
		items:    make(map[uuid.UUID]map[uuid.UUID]entity.ListItem),
		products: make(map[uuid.UUID]bool),
	}
}

func (r *memoryWishlistRepo) ListByUserID(_ context.Context, userID uuid.UUID) ([]entity.ListItem, error) {
	out := make([]entity.ListItem, 0)
	for _, item := range r.items[userID] {
		out = append(out, item)
	}
	return out, nil
}

func (r *memoryWishlistRepo) Add(_ context.Context, userID, productID uuid.UUID) error {
	if r.items[userID] == nil {
		r.items[userID] = make(map[uuid.UUID]entity.ListItem)
	}
	if _, exists := r.items[userID][productID]; exists {
		return apperrors.Conflict("product already in wishlist")
	}
	r.items[userID][productID] = entity.ListItem{ProductID: productID, Name: "Vault Runner Pro", Slug: "vault-runner-pro"}
	return nil
}

func (r *memoryWishlistRepo) Remove(_ context.Context, userID, productID uuid.UUID) error {
	if _, ok := r.items[userID][productID]; !ok {
		return apperrors.NotFound("wishlist item not found")
	}
	delete(r.items[userID], productID)
	return nil
}

func (r *memoryWishlistRepo) ProductExistsActive(_ context.Context, productID uuid.UUID) (bool, error) {
	return r.products[productID], nil
}

func TestWishlistAddListRemove(t *testing.T) {
	repo := newMemoryWishlistRepo()
	svc := NewWishlistService(repo)
	userID := uuid.New()
	productID := uuid.New()
	repo.products[productID] = true

	if err := svc.Add(context.Background(), userID, dto.AddWishlistRequest{ProductID: productID.String()}); err != nil {
		t.Fatalf("add: %v", err)
	}
	items, err := svc.List(context.Background(), userID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 1 || items[0].ProductID != productID.String() {
		t.Fatalf("unexpected list: %+v", items)
	}
	if err := svc.Remove(context.Background(), userID, productID); err != nil {
		t.Fatalf("remove: %v", err)
	}
}

func TestWishlistRejectsMissingProduct(t *testing.T) {
	svc := NewWishlistService(newMemoryWishlistRepo())
	err := svc.Add(context.Background(), uuid.New(), dto.AddWishlistRequest{ProductID: uuid.NewString()})
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindNotFound {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestWishlistRejectsInvalidProductIDAndDuplicate(t *testing.T) {
	repo := newMemoryWishlistRepo()
	svc := NewWishlistService(repo)
	userID := uuid.New()
	productID := uuid.New()
	repo.products[productID] = true

	err := svc.Add(context.Background(), userID, dto.AddWishlistRequest{ProductID: "not-a-uuid"})
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected validation, got %v", err)
	}

	if err := svc.Add(context.Background(), userID, dto.AddWishlistRequest{ProductID: productID.String()}); err != nil {
		t.Fatalf("first add: %v", err)
	}
	err = svc.Add(context.Background(), userID, dto.AddWishlistRequest{ProductID: productID.String()})
	appErr, ok = apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindConflict {
		t.Fatalf("expected conflict, got %v", err)
	}
}

func TestWishlistRemoveMissingItem(t *testing.T) {
	svc := NewWishlistService(newMemoryWishlistRepo())
	err := svc.Remove(context.Background(), uuid.New(), uuid.New())
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
}
