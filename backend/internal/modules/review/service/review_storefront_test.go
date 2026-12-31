package service

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/review/dto"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

func TestReviewsOfHiddenProduct(t *testing.T) {
	ctx := context.Background()
	fx := newReviewFixture()
	userID, productID, orderNumber, slug := fx.seedDeliveredPurchase()
	req := dto.CreateReviewRequest{ProductID: productID.String(), OrderNumber: orderNumber, Rating: 5}
	created, err := fx.svc.Create(ctx, userID, req)
	if err != nil {
		t.Fatal(err)
	}

	other := uuid.New()
	fx.purchases.addOrder(other, "SV-1002", deliveredStatus, productID)
	// The catalog reader reports hidden products the same way as inactive ones.
	fx.catalog.deactivate(productID)

	_, _, err = fx.svc.ListPublic(ctx, slug, 1, 20)
	assertAppError(t, err, apperrors.KindNotFound)
	req.OrderNumber = "SV-1002"
	_, err = fx.svc.Create(ctx, other, req)
	assertAppError(t, err, apperrors.KindNotFound)

	if _, err := fx.svc.GetMine(ctx, userID, uuid.MustParse(created.ID)); err != nil {
		t.Fatalf("owner review: %v", err)
	}
	if items, _, err := fx.svc.ListAdmin(ctx, 1, 20); err != nil || len(items) != 1 {
		t.Fatalf("admin reviews=%+v err=%v", items, err)
	}
}

func TestListPublicRejectsInvalidSlugBytes(t *testing.T) {
	fx := newReviewFixture()
	for _, slug := range []string{"a\x00b", "\xff"} {
		fx.catalog.addProduct(slug)
		_, _, err := fx.svc.ListPublic(context.Background(), slug, 1, 20)
		assertAppError(t, err, apperrors.KindNotFound)
	}
}
