package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/review/contracts"
	"github.com/yuanthio/sneakvault/backend/internal/modules/review/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/review/entity"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type memoryOrder struct {
	id          uuid.UUID
	userID      uuid.UUID
	orderNumber string
	status      string
	productIDs  map[uuid.UUID]struct{}
}

type memoryCatalog struct {
	products map[uuid.UUID]string
	active   map[string]uuid.UUID
	inactive map[uuid.UUID]struct{}
}

type memoryPurchases struct {
	orders []memoryOrder
}

type memoryReviewRepo struct {
	products map[uuid.UUID]string
	reviews  map[uuid.UUID]entity.Review
}

func newMemoryCatalog() *memoryCatalog {
	return &memoryCatalog{
		products: make(map[uuid.UUID]string),
		active:   make(map[string]uuid.UUID),
		inactive: make(map[uuid.UUID]struct{}),
	}
}

func (c *memoryCatalog) addProduct(slug string) uuid.UUID {
	id := uuid.New()
	c.products[id] = slug
	c.active[slug] = id
	return id
}

func (c *memoryCatalog) deactivate(productID uuid.UUID) {
	c.inactive[productID] = struct{}{}
	for slug, id := range c.active {
		if id == productID {
			delete(c.active, slug)
		}
	}
}

func (c *memoryCatalog) FindActiveProductIDBySlug(_ context.Context, slug string) (uuid.UUID, error) {
	productID, ok := c.active[slug]
	if !ok {
		return uuid.Nil, apperrors.NotFound("product not found")
	}
	return productID, nil
}

func (c *memoryCatalog) ProductExistsActive(_ context.Context, productID uuid.UUID) (bool, error) {
	if _, inactive := c.inactive[productID]; inactive {
		return false, nil
	}
	_, ok := c.products[productID]
	return ok, nil
}

func (p *memoryPurchases) addOrder(userID uuid.UUID, orderNumber, status string, productIDs ...uuid.UUID) uuid.UUID {
	orderID := uuid.New()
	products := make(map[uuid.UUID]struct{}, len(productIDs))
	for _, productID := range productIDs {
		products[productID] = struct{}{}
	}
	p.orders = append(p.orders, memoryOrder{
		id:          orderID,
		userID:      userID,
		orderNumber: orderNumber,
		status:      status,
		productIDs:  products,
	})
	return orderID
}

func (p *memoryPurchases) FindOwnedOrderByNumber(
	_ context.Context,
	userID uuid.UUID,
	orderNumber string,
) (*contracts.OwnedPurchase, error) {
	for _, order := range p.orders {
		if order.userID == userID && order.orderNumber == orderNumber {
			return &contracts.OwnedPurchase{ID: order.id, Status: order.status}, nil
		}
	}
	return nil, apperrors.NotFound("order not found")
}

func (p *memoryPurchases) OrderContainsProduct(_ context.Context, orderID, productID uuid.UUID) (bool, error) {
	for _, order := range p.orders {
		if order.id != orderID {
			continue
		}
		_, ok := order.productIDs[productID]
		return ok, nil
	}
	return false, nil
}

func newMemoryReviewRepo(catalog *memoryCatalog) *memoryReviewRepo {
	return &memoryReviewRepo{
		products: catalog.products,
		reviews:  make(map[uuid.UUID]entity.Review),
	}
}

func (r *memoryReviewRepo) HasReview(_ context.Context, userID, productID uuid.UUID) (bool, error) {
	for _, review := range r.reviews {
		if review.UserID == userID && review.ProductID == productID {
			return true, nil
		}
	}
	return false, nil
}

func (r *memoryReviewRepo) Create(_ context.Context, review *entity.Review) error {
	for _, existing := range r.reviews {
		if existing.UserID == review.UserID && existing.ProductID == review.ProductID {
			return apperrors.Conflict("you already reviewed this product")
		}
	}
	if review.ID == uuid.Nil {
		review.ID = uuid.New()
	}
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	review.CreatedAt = now
	review.UpdatedAt = now
	review.MemberName = "Member"
	review.ProductName = "Sneaker"
	review.ProductSlug = r.products[review.ProductID]
	r.reviews[review.ID] = *review
	return nil
}

func (r *memoryReviewRepo) FindByID(_ context.Context, reviewID uuid.UUID) (*entity.Review, error) {
	review, ok := r.reviews[reviewID]
	if !ok {
		return nil, apperrors.NotFound("review not found")
	}
	copied := review
	return &copied, nil
}

func (r *memoryReviewRepo) FindOwnedByID(_ context.Context, reviewID, userID uuid.UUID) (*entity.Review, error) {
	review, ok := r.reviews[reviewID]
	if !ok || review.UserID != userID {
		return nil, apperrors.NotFound("review not found")
	}
	copied := review
	return &copied, nil
}

func (r *memoryReviewRepo) ListByUserID(
	_ context.Context,
	userID uuid.UUID,
	productID *uuid.UUID,
	limit, offset int,
) ([]entity.Review, int64, error) {
	items := make([]entity.Review, 0)
	for _, review := range r.reviews {
		if review.UserID != userID {
			continue
		}
		if productID != nil && review.ProductID != *productID {
			continue
		}
		items = append(items, review)
	}
	total := int64(len(items))
	if offset > len(items) {
		offset = len(items)
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end], total, nil
}

func (r *memoryReviewRepo) UpdateOwned(
	_ context.Context,
	reviewID, userID uuid.UUID,
	rating int,
	comment string,
) (*entity.Review, error) {
	review, ok := r.reviews[reviewID]
	if !ok || review.UserID != userID {
		return nil, apperrors.NotFound("review not found")
	}
	review.Rating = rating
	review.Comment = comment
	review.UpdatedAt = review.UpdatedAt.Add(time.Minute)
	r.reviews[reviewID] = review
	copied := review
	return &copied, nil
}

func (r *memoryReviewRepo) DeleteOwnedVisible(_ context.Context, reviewID, userID uuid.UUID) error {
	review, ok := r.reviews[reviewID]
	if !ok || review.UserID != userID || review.IsHidden {
		return apperrors.NotFound("review not found")
	}
	delete(r.reviews, reviewID)
	return nil
}

func (r *memoryReviewRepo) ListVisibleByProductID(
	_ context.Context,
	productID uuid.UUID,
	limit, offset int,
) ([]entity.Review, int64, float64, error) {
	visible := make([]entity.Review, 0)
	var sum int
	for _, review := range r.reviews {
		if review.ProductID != productID || review.IsHidden {
			continue
		}
		visible = append(visible, review)
		sum += review.Rating
	}
	total := int64(len(visible))
	average := 0.0
	if total > 0 {
		average = float64(sum) / float64(total)
	}
	if offset > len(visible) {
		offset = len(visible)
	}
	end := offset + limit
	if end > len(visible) {
		end = len(visible)
	}
	return visible[offset:end], total, average, nil
}

func (r *memoryReviewRepo) ListAdmin(_ context.Context, limit, offset int) ([]entity.Review, int64, error) {
	items := make([]entity.Review, 0, len(r.reviews))
	for _, review := range r.reviews {
		items = append(items, review)
	}
	total := int64(len(items))
	if offset > len(items) {
		offset = len(items)
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end], total, nil
}

func (r *memoryReviewRepo) SetHidden(_ context.Context, reviewID uuid.UUID, hidden bool) (*entity.Review, error) {
	review, ok := r.reviews[reviewID]
	if !ok {
		return nil, apperrors.NotFound("review not found")
	}
	review.IsHidden = hidden
	r.reviews[reviewID] = review
	copied := review
	return &copied, nil
}

type reviewFixture struct {
	svc       *ReviewService
	repo      *memoryReviewRepo
	catalog   *memoryCatalog
	purchases *memoryPurchases
}

func newReviewFixture() *reviewFixture {
	catalog := newMemoryCatalog()
	purchases := &memoryPurchases{}
	repo := newMemoryReviewRepo(catalog)
	return &reviewFixture{
		svc:       NewReviewService(repo, catalog, purchases),
		repo:      repo,
		catalog:   catalog,
		purchases: purchases,
	}
}

func (f *reviewFixture) seedDeliveredPurchase() (uuid.UUID, uuid.UUID, string, string) {
	userID := uuid.New()
	productID := f.catalog.addProduct("air-max")
	orderNumber := "SV-1001"
	f.purchases.addOrder(userID, orderNumber, deliveredStatus, productID)
	return userID, productID, orderNumber, "air-max"
}

func assertAppError(t *testing.T, err error, kind apperrors.Kind) {
	t.Helper()
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != kind {
		t.Fatalf("expected %s, got %v", kind, err)
	}
}

func TestCreateReviewSucceedsForDeliveredPurchase(t *testing.T) {
	fx := newReviewFixture()
	userID, productID, orderNumber, _ := fx.seedDeliveredPurchase()

	created, err := fx.svc.Create(context.Background(), userID, dto.CreateReviewRequest{
		ProductID:   productID.String(),
		OrderNumber: "  " + orderNumber + "  ",
		Rating:      5,
		Comment:     "  Great pair  ",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Rating != 5 || created.Comment != "Great pair" || created.ProductID != productID.String() {
		t.Fatalf("unexpected review: %+v", created)
	}
}

func TestCreateReviewRejectsOrderThatIsNotDelivered(t *testing.T) {
	fx := newReviewFixture()
	userID := uuid.New()
	productID := fx.catalog.addProduct("air-max")
	fx.purchases.addOrder(userID, "SV-2002", "SHIPPED", productID)

	_, err := fx.svc.Create(context.Background(), userID, dto.CreateReviewRequest{
		ProductID:   productID.String(),
		OrderNumber: "SV-2002",
		Rating:      4,
		Comment:     "too early",
	})
	assertAppError(t, err, apperrors.KindValidation)
}

func TestCreateReviewRejectsProductMissingFromOrder(t *testing.T) {
	fx := newReviewFixture()
	userID := uuid.New()
	ordered := fx.catalog.addProduct("air-max")
	other := fx.catalog.addProduct("dunk")
	fx.purchases.addOrder(userID, "SV-3003", deliveredStatus, ordered)

	_, err := fx.svc.Create(context.Background(), userID, dto.CreateReviewRequest{
		ProductID:   other.String(),
		OrderNumber: "SV-3003",
		Rating:      5,
	})
	assertAppError(t, err, apperrors.KindValidation)
}

func TestCreateReviewRejectsInactiveProduct(t *testing.T) {
	fx := newReviewFixture()
	userID, productID, orderNumber, _ := fx.seedDeliveredPurchase()
	fx.catalog.deactivate(productID)

	_, err := fx.svc.Create(context.Background(), userID, dto.CreateReviewRequest{
		ProductID:   productID.String(),
		OrderNumber: orderNumber,
		Rating:      5,
	})
	assertAppError(t, err, apperrors.KindNotFound)
}

func TestCreateReviewRejectsDuplicateAndAnotherMembersOrder(t *testing.T) {
	fx := newReviewFixture()
	userID, productID, orderNumber, _ := fx.seedDeliveredPurchase()
	req := dto.CreateReviewRequest{
		ProductID:   productID.String(),
		OrderNumber: orderNumber,
		Rating:      4,
		Comment:     "solid",
	}
	if _, err := fx.svc.Create(context.Background(), userID, req); err != nil {
		t.Fatalf("first create: %v", err)
	}
	_, err := fx.svc.Create(context.Background(), userID, req)
	assertAppError(t, err, apperrors.KindConflict)

	_, err = fx.svc.Create(context.Background(), uuid.New(), req)
	assertAppError(t, err, apperrors.KindNotFound)
}

func TestUpdateAndDeleteRequireOwnership(t *testing.T) {
	fx := newReviewFixture()
	ownerID, productID, orderNumber, _ := fx.seedDeliveredPurchase()
	created, err := fx.svc.Create(context.Background(), ownerID, dto.CreateReviewRequest{
		ProductID:   productID.String(),
		OrderNumber: orderNumber,
		Rating:      3,
		Comment:     "ok",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	reviewID := uuid.MustParse(created.ID)
	strangerID := uuid.New()

	_, err = fx.svc.Update(context.Background(), strangerID, reviewID, dto.UpdateReviewRequest{Rating: 1, Comment: "hijack"})
	assertAppError(t, err, apperrors.KindNotFound)

	err = fx.svc.Delete(context.Background(), strangerID, reviewID)
	assertAppError(t, err, apperrors.KindNotFound)

	updated, err := fx.svc.Update(context.Background(), ownerID, reviewID, dto.UpdateReviewRequest{Rating: 5, Comment: "better"})
	if err != nil {
		t.Fatalf("owner update: %v", err)
	}
	if updated.Rating != 5 || updated.Comment != "better" || updated.ProductSlug != "air-max" {
		t.Fatalf("unexpected update: %+v", updated)
	}
	if err := fx.svc.Delete(context.Background(), ownerID, reviewID); err != nil {
		t.Fatalf("owner delete: %v", err)
	}
}

func TestHiddenReviewCannotBeDeletedAndReposted(t *testing.T) {
	fx := newReviewFixture()
	userID, productID, orderNumber, slug := fx.seedDeliveredPurchase()
	created, err := fx.svc.Create(context.Background(), userID, dto.CreateReviewRequest{
		ProductID:   productID.String(),
		OrderNumber: orderNumber,
		Rating:      1,
		Comment:     "spam",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	reviewID := uuid.MustParse(created.ID)
	if _, err := fx.svc.SetVisibility(context.Background(), reviewID, true); err != nil {
		t.Fatalf("hide: %v", err)
	}

	err = fx.svc.Delete(context.Background(), userID, reviewID)
	assertAppError(t, err, apperrors.KindForbidden)

	_, err = fx.svc.Create(context.Background(), userID, dto.CreateReviewRequest{
		ProductID:   productID.String(),
		OrderNumber: orderNumber,
		Rating:      5,
		Comment:     "repost",
	})
	assertAppError(t, err, apperrors.KindConflict)

	public, _, err := fx.svc.ListPublic(context.Background(), slug, 1, 20)
	if err != nil {
		t.Fatalf("public list: %v", err)
	}
	if public.ReviewCount != 0 || len(public.Reviews) != 0 {
		t.Fatalf("hidden review became public after delete attempt: %+v", public)
	}
}

func TestMemberCanReadOwnHiddenReview(t *testing.T) {
	fx := newReviewFixture()
	userID, productID, orderNumber, _ := fx.seedDeliveredPurchase()
	created, err := fx.svc.Create(context.Background(), userID, dto.CreateReviewRequest{
		ProductID:   productID.String(),
		OrderNumber: orderNumber,
		Rating:      2,
		Comment:     "mine",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	reviewID := uuid.MustParse(created.ID)
	if _, err := fx.svc.SetVisibility(context.Background(), reviewID, true); err != nil {
		t.Fatalf("hide: %v", err)
	}

	mine, err := fx.svc.GetMine(context.Background(), userID, reviewID)
	if err != nil {
		t.Fatalf("get mine: %v", err)
	}
	if !mine.IsHidden || mine.ID != created.ID {
		t.Fatalf("owner should still read hidden review: %+v", mine)
	}

	items, meta, err := fx.svc.ListMine(context.Background(), userID, productID.String(), 1, 20)
	if err != nil {
		t.Fatalf("list mine: %v", err)
	}
	if meta.TotalItems != 1 || len(items) != 1 || items[0].ID != created.ID || !items[0].IsHidden {
		t.Fatalf("unexpected member list: %+v meta=%+v", items, meta)
	}

	_, err = fx.svc.GetMine(context.Background(), uuid.New(), reviewID)
	assertAppError(t, err, apperrors.KindNotFound)
}

func TestPublicListExcludesHiddenReviewsFromAverage(t *testing.T) {
	fx := newReviewFixture()
	userA, productID, orderA, slug := fx.seedDeliveredPurchase()
	userB := uuid.New()
	fx.purchases.addOrder(userB, "SV-1002", deliveredStatus, productID)

	first, err := fx.svc.Create(context.Background(), userA, dto.CreateReviewRequest{
		ProductID:   productID.String(),
		OrderNumber: orderA,
		Rating:      5,
		Comment:     "visible",
	})
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	second, err := fx.svc.Create(context.Background(), userB, dto.CreateReviewRequest{
		ProductID:   productID.String(),
		OrderNumber: "SV-1002",
		Rating:      1,
		Comment:     "hidden later",
	})
	if err != nil {
		t.Fatalf("second create: %v", err)
	}

	if _, err := fx.svc.SetVisibility(context.Background(), uuid.MustParse(second.ID), true); err != nil {
		t.Fatalf("hide: %v", err)
	}

	public, meta, err := fx.svc.ListPublic(context.Background(), slug, 1, 20)
	if err != nil {
		t.Fatalf("public list: %v", err)
	}
	if public.ReviewCount != 1 || public.AverageRating != 5 || meta.TotalItems != 1 {
		t.Fatalf("hidden review leaked into public summary: %+v meta=%+v", public, meta)
	}
	if len(public.Reviews) != 1 || public.Reviews[0].ID != first.ID {
		t.Fatalf("unexpected public reviews: %+v", public.Reviews)
	}

	adminItems, _, err := fx.svc.ListAdmin(context.Background(), 1, 20)
	if err != nil {
		t.Fatalf("admin list: %v", err)
	}
	if len(adminItems) != 2 {
		t.Fatalf("admin list should include hidden reviews, got %d", len(adminItems))
	}
}

func TestCreateReviewRejectsInvalidRatingAndLongComment(t *testing.T) {
	fx := newReviewFixture()
	userID, productID, orderNumber, _ := fx.seedDeliveredPurchase()

	_, err := fx.svc.Create(context.Background(), userID, dto.CreateReviewRequest{
		ProductID:   productID.String(),
		OrderNumber: orderNumber,
		Rating:      6,
	})
	assertAppError(t, err, apperrors.KindValidation)

	_, err = fx.svc.Create(context.Background(), userID, dto.CreateReviewRequest{
		ProductID:   productID.String(),
		OrderNumber: orderNumber,
		Rating:      4,
		Comment:     strings.Repeat("x", 501),
	})
	assertAppError(t, err, apperrors.KindValidation)
}
