package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	catalogcontracts "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/contracts"
	catalogentity "github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
	memberentity "github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	"github.com/yuanthio/sneakvault/backend/internal/platform/midtrans"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type memoryOrderRepo struct {
	orders         map[uuid.UUID]*entity.Order
	failSnapUpdate bool
	reportVariants map[uuid.UUID]reportVariant
}

type reportVariant struct {
	productID   uuid.UUID
	productName string
	productSlug string
	size        string
	sku         string
	stock       int
}

func newMemoryOrderRepo() *memoryOrderRepo {
	return &memoryOrderRepo{orders: make(map[uuid.UUID]*entity.Order)}
}

func (r *memoryOrderRepo) Create(_ context.Context, order *entity.Order) error {
	if order.ID == uuid.Nil {
		order.ID = uuid.New()
	}
	for i := range order.Items {
		if order.Items[i].ID == uuid.Nil {
			order.Items[i].ID = uuid.New()
		}
		order.Items[i].OrderID = order.ID
	}
	clone := *order
	clone.Items = append([]entity.OrderItem(nil), order.Items...)
	r.orders[order.ID] = &clone
	return nil
}

func (r *memoryOrderRepo) UpdateSnapDetails(_ context.Context, orderID uuid.UUID, snapToken, snapRedirectURL string) error {
	if r.failSnapUpdate {
		return apperrors.Internal("failed to update snap details", errors.New("db write failed"))
	}
	order, ok := r.orders[orderID]
	if !ok {
		return apperrors.NotFound("order not found")
	}
	order.SnapToken = snapToken
	order.SnapRedirectURL = snapRedirectURL
	return nil
}

func (r *memoryOrderRepo) UpdateStatus(_ context.Context, orderID uuid.UUID, status entity.Status) error {
	order, ok := r.orders[orderID]
	if !ok {
		return apperrors.NotFound("order not found")
	}
	order.Status = status
	return nil
}

func (r *memoryOrderRepo) GetByID(_ context.Context, orderID uuid.UUID) (*entity.Order, error) {
	order, ok := r.orders[orderID]
	if !ok {
		return nil, apperrors.NotFound("order not found")
	}
	clone := *order
	clone.Items = append([]entity.OrderItem(nil), order.Items...)
	return &clone, nil
}

func (r *memoryOrderRepo) GetByOrderNumber(_ context.Context, orderNumber string) (*entity.Order, error) {
	for _, order := range r.orders {
		if order.OrderNumber == orderNumber {
			clone := *order
			clone.Items = append([]entity.OrderItem(nil), order.Items...)
			return &clone, nil
		}
	}
	return nil, apperrors.NotFound("order not found")
}

func (r *memoryOrderRepo) GetByOrderNumberForUpdate(ctx context.Context, orderNumber string) (*entity.Order, error) {
	return r.GetByOrderNumber(ctx, orderNumber)
}

func (r *memoryOrderRepo) UpdatePaymentOutcome(_ context.Context, orderID uuid.UUID, status entity.Status, paymentType string, paidAt *time.Time) error {
	order, ok := r.orders[orderID]
	if !ok {
		return apperrors.NotFound("order not found")
	}
	order.Status = status
	order.PaymentType = paymentType
	order.PaidAt = paidAt
	return nil
}

func (r *memoryOrderRepo) UpdateFulfillment(_ context.Context, orderID uuid.UUID, status entity.Status, trackingNumber string, shippedAt, deliveredAt *time.Time) error {
	order, ok := r.orders[orderID]
	if !ok {
		return apperrors.NotFound("order not found")
	}
	order.Status = status
	order.TrackingNumber = trackingNumber
	if shippedAt != nil {
		order.ShippedAt = shippedAt
	}
	if deliveredAt != nil && order.DeliveredAt == nil {
		order.DeliveredAt = deliveredAt
	}
	return nil
}

func (r *memoryOrderRepo) ListByUserID(_ context.Context, userID uuid.UUID, limit, offset int) ([]entity.Order, int64, error) {
	matched := make([]entity.Order, 0)
	for _, order := range r.orders {
		if order.UserID == userID {
			clone := *order
			clone.Items = append([]entity.OrderItem(nil), order.Items...)
			matched = append(matched, clone)
		}
	}
	return paginateOrders(matched, limit, offset), int64(len(matched)), nil
}

func (r *memoryOrderRepo) ListPendingOrders(_ context.Context, cursor repository.PendingReconcileCursor, limit int) ([]repository.PendingOrder, error) {
	pending := make([]repository.PendingOrder, 0)
	for _, order := range r.orders {
		if order.Status != entity.StatusPending {
			continue
		}
		if cursor.Set {
			if order.CreatedAt.Before(cursor.CreatedAt) {
				continue
			}
			if order.CreatedAt.Equal(cursor.CreatedAt) && order.OrderNumber <= cursor.OrderNumber {
				continue
			}
		}
		pending = append(pending, repository.PendingOrder{OrderNumber: order.OrderNumber, CreatedAt: order.CreatedAt})
	}
	if limit > 0 && len(pending) > limit {
		return pending[:limit], nil
	}
	return pending, nil
}

func (r *memoryOrderRepo) ListRecentNotifiable(_ context.Context, userID uuid.UUID, limit int) ([]entity.Order, error) {
	matched := make([]entity.Order, 0)
	for _, order := range r.orders {
		if order.UserID != userID || order.Status == entity.StatusPending {
			continue
		}
		clone := *order
		clone.Items = append([]entity.OrderItem(nil), order.Items...)
		matched = append(matched, clone)
	}
	if limit < 1 || limit > len(matched) {
		return matched, nil
	}
	return matched[:limit], nil
}

func (r *memoryOrderRepo) ListAll(_ context.Context, filter repository.AdminOrderFilter, limit, offset int) ([]entity.Order, int64, error) {
	matched := make([]entity.Order, 0, len(r.orders))
	needle := strings.ToLower(strings.TrimSpace(filter.OrderNumber))
	for _, order := range r.orders {
		if filter.Status != "" && string(order.Status) != filter.Status {
			continue
		}
		if needle != "" && !strings.Contains(strings.ToLower(order.OrderNumber), needle) {
			continue
		}
		clone := *order
		clone.Items = append([]entity.OrderItem(nil), order.Items...)
		matched = append(matched, clone)
	}
	return paginateOrders(matched, limit, offset), int64(len(matched)), nil
}

func (r *memoryOrderRepo) CountByStatus(_ context.Context) (map[entity.Status]int64, error) {
	counts := make(map[entity.Status]int64)
	for _, order := range r.orders {
		counts[order.Status]++
	}
	return counts, nil
}

func (r *memoryOrderRepo) ReportSales(_ context.Context, from, to time.Time, statuses []string, limit int) (*repository.SalesReport, error) {
	allowed := make(map[string]struct{}, len(statuses))
	for _, status := range statuses {
		allowed[status] = struct{}{}
	}

	report := &repository.SalesReport{
		TopProducts:  make([]repository.ProductSale, 0),
		SoldOutSizes: make([]repository.SoldOutSize, 0),
	}
	productQty := map[uuid.UUID]int64{}
	productMoney := map[uuid.UUID]int64{}
	productName := map[uuid.UUID]string{}
	productSlug := map[uuid.UUID]string{}
	productPaidAt := map[uuid.UUID]time.Time{}
	sizeQty := map[uuid.UUID]int64{}
	sizeOrders := map[uuid.UUID]map[uuid.UUID]struct{}{}
	sizeName := map[uuid.UUID]string{}
	sizeValue := map[uuid.UUID]string{}
	sizeProductID := map[uuid.UUID]uuid.UUID{}
	sizeSlug := map[uuid.UUID]string{}
	sizePaidAt := map[uuid.UUID]time.Time{}

	for _, order := range r.orders {
		if _, ok := allowed[string(order.Status)]; !ok || order.PaidAt == nil {
			continue
		}
		paidAt := order.PaidAt.UTC()
		if paidAt.Before(from) || !paidAt.Before(to) {
			continue
		}
		report.Revenue += order.TotalAmount
		report.ItemsSubtotal += order.ItemsSubtotal
		report.DiscountAmount += order.DiscountAmount
		report.ShippingFee += order.ShippingFee
		report.PaidOrderCount++
		for _, item := range order.Items {
			variant, ok := r.reportVariants[item.ProductVariantID]
			productID := item.ProductID
			if productID == uuid.Nil && ok {
				productID = variant.productID
			}
			if productID == uuid.Nil {
				continue
			}
			name := item.ProductNameSnapshot
			if name == "" && ok {
				name = variant.productName
			}
			slug := item.ProductSlug
			if slug == "" && ok {
				slug = variant.productSlug
			}
			size := item.SizeSnapshot
			if size == "" && ok {
				size = variant.size
			}
			productQty[productID] += int64(item.Quantity)
			productMoney[productID] += item.Subtotal
			if _, seen := productPaidAt[productID]; !seen || !paidAt.Before(productPaidAt[productID]) {
				productName[productID] = name
				productSlug[productID] = slug
				productPaidAt[productID] = paidAt
			}
			sizeQty[item.ProductVariantID] += int64(item.Quantity)
			if sizeOrders[item.ProductVariantID] == nil {
				sizeOrders[item.ProductVariantID] = map[uuid.UUID]struct{}{}
			}
			sizeOrders[item.ProductVariantID][order.ID] = struct{}{}
			if _, seen := sizePaidAt[item.ProductVariantID]; !seen || !paidAt.Before(sizePaidAt[item.ProductVariantID]) {
				sizeName[item.ProductVariantID] = name
				sizeValue[item.ProductVariantID] = size
				sizeProductID[item.ProductVariantID] = productID
				sizeSlug[item.ProductVariantID] = slug
				sizePaidAt[item.ProductVariantID] = paidAt
			}
		}
	}

	for productID, qty := range productQty {
		report.TopProducts = append(report.TopProducts, repository.ProductSale{
			ProductID:    productID,
			ProductName:  productName[productID],
			ProductSlug:  productSlug[productID],
			SoldQuantity: qty,
			LineSubtotal: productMoney[productID],
		})
	}
	sortProductSales(report.TopProducts)
	if limit > 0 && len(report.TopProducts) > limit {
		report.TopProducts = report.TopProducts[:limit]
	}

	for variantID, qty := range sizeQty {
		variant := r.reportVariants[variantID]
		report.SoldOutSizes = append(report.SoldOutSizes, repository.SoldOutSize{
			ProductID:    sizeProductID[variantID],
			ProductName:  sizeName[variantID],
			ProductSlug:  sizeSlug[variantID],
			VariantID:    variantID,
			Size:         sizeValue[variantID],
			SKU:          variant.sku,
			SoldQuantity: qty,
			OrderCount:   int64(len(sizeOrders[variantID])),
		})
	}
	sortSoldOutSizes(report.SoldOutSizes)
	if limit > 0 && len(report.SoldOutSizes) > limit {
		report.SoldOutSizes = report.SoldOutSizes[:limit]
	}
	return report, nil
}

func sortProductSales(items []repository.ProductSale) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			left, right := items[i], items[j]
			if right.SoldQuantity > left.SoldQuantity ||
				(right.SoldQuantity == left.SoldQuantity && right.LineSubtotal > left.LineSubtotal) ||
				(right.SoldQuantity == left.SoldQuantity && right.LineSubtotal == left.LineSubtotal && right.ProductName < left.ProductName) {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}

func sortSoldOutSizes(items []repository.SoldOutSize) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			left, right := items[i], items[j]
			if right.SoldQuantity > left.SoldQuantity ||
				(right.SoldQuantity == left.SoldQuantity && right.OrderCount > left.OrderCount) ||
				(right.SoldQuantity == left.SoldQuantity && right.OrderCount == left.OrderCount && right.ProductName < left.ProductName) ||
				(right.SoldQuantity == left.SoldQuantity && right.OrderCount == left.OrderCount && right.ProductName == left.ProductName && right.Size < left.Size) {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}

func paginateOrders(orders []entity.Order, limit, offset int) []entity.Order {
	if offset > len(orders) {
		return []entity.Order{}
	}
	end := offset + limit
	if end > len(orders) {
		end = len(orders)
	}
	return orders[offset:end]
}

type stubAddressReader struct {
	address *memberentity.Address
	err     error
}

func (s stubAddressReader) GetByIDAndUserID(_ context.Context, _, _ uuid.UUID) (*memberentity.Address, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.address, nil
}

type stubUserReader struct {
	user *memberentity.User
	err  error
}

func (s stubUserReader) FindByID(_ context.Context, _ uuid.UUID) (*memberentity.User, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.user, nil
}

type memoryCatalog struct {
	variants map[uuid.UUID]*catalogcontracts.SellableVariant
	stock    map[uuid.UUID]int
}

func newMemoryCatalog() *memoryCatalog {
	return &memoryCatalog{
		variants: make(map[uuid.UUID]*catalogcontracts.SellableVariant),
		stock:    make(map[uuid.UUID]int),
	}
}

func (m *memoryCatalog) add(variantID uuid.UUID, name, size string, price int64, stock int, active bool) {
	m.variants[variantID] = &catalogcontracts.SellableVariant{
		Variant: catalogentity.ProductVariant{
			ID:        variantID,
			ProductID: uuid.New(),
			Size:      size,
			Stock:     stock,
		},
		ProductID:    uuid.New(),
		ProductName:  name,
		ProductSlug:  "slug",
		Brand:        "Brand",
		UnitPrice:    price,
		IsActive:     active,
		IsStorefront: true,
	}
	m.stock[variantID] = stock
}

func (m *memoryCatalog) GetVariantByID(_ context.Context, variantID uuid.UUID) (*catalogentity.ProductVariant, error) {
	v, ok := m.variants[variantID]
	if !ok {
		return nil, apperrors.NotFound("variant not found")
	}
	clone := v.Variant
	return &clone, nil
}

func (m *memoryCatalog) GetVariantSellable(_ context.Context, variantID uuid.UUID) (*catalogcontracts.SellableVariant, error) {
	v, ok := m.variants[variantID]
	if !ok {
		return nil, apperrors.NotFound("variant not found")
	}
	clone := *v
	clone.Variant.Stock = m.stock[variantID]
	return &clone, nil
}

func (m *memoryCatalog) ReserveStock(_ context.Context, variantID uuid.UUID, quantity int) error {
	stock, ok := m.stock[variantID]
	if !ok {
		return apperrors.NotFound("variant not found")
	}
	if stock < quantity {
		return apperrors.Conflict("insufficient stock for selected size")
	}
	m.stock[variantID] = stock - quantity
	return nil
}

func (m *memoryCatalog) ReleaseStock(_ context.Context, variantID uuid.UUID, quantity int) error {
	if _, ok := m.stock[variantID]; !ok {
		return apperrors.NotFound("variant not found")
	}
	m.stock[variantID] += quantity
	return nil
}

type passthroughTX struct{}

func (passthroughTX) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type stubSnap struct {
	result          *midtrans.SnapResult
	err             error
	calls           int
	expireErr       error
	expireCalls     int
	expiredOrderIDs []string
	reconcileErr    error
	reconcileCalls  int
	onReconcile     func(orderNumber string)
	lastReq         midtrans.SnapRequest
}

type stubShippingRates struct {
	fees       map[string]int64
	defaultFee int64
	err        error
}

func (s stubShippingRates) ResolveFee(_ context.Context, city string) (int64, error) {
	if s.err != nil {
		return 0, s.err
	}
	if fee, ok := s.fees[entity.CityKey(city)]; ok {
		return fee, nil
	}
	return s.defaultFee, nil
}

func zeroShippingRates() stubShippingRates {
	return stubShippingRates{fees: map[string]int64{}}
}

func (s *stubSnap) CreateSnapTransaction(_ context.Context, req midtrans.SnapRequest) (*midtrans.SnapResult, error) {
	s.calls++
	s.lastReq = req
	if s.err != nil {
		return nil, s.err
	}
	return s.result, nil
}

func (s *stubSnap) ExpireTransaction(_ context.Context, req midtrans.SnapRequest) error {
	s.expireCalls++
	s.expiredOrderIDs = append(s.expiredOrderIDs, req.OrderID)
	return s.expireErr
}

func (s *stubSnap) ReconcilePendingOrder(_ context.Context, orderNumber string) error {
	s.reconcileCalls++
	if s.onReconcile != nil {
		s.onReconcile(orderNumber)
	}
	return s.reconcileErr
}

func TestCheckoutCalculatesTotalFromCatalogPrices(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	addressID := uuid.New()
	variantA := uuid.New()
	variantB := uuid.New()

	catalog := newMemoryCatalog()
	catalog.add(variantA, "Air Max", "42", 1_000_000, 5, true)
	catalog.add(variantB, "Air Max", "43", 1_200_000, 3, true)

	orders := newMemoryOrderRepo()
	snap := &stubSnap{result: &midtrans.SnapResult{Token: "snap-token", RedirectURL: "https://snap.test/pay"}}

	svc := NewOrderService(
		orders,
		stubAddressReader{address: &memberentity.Address{
			ID: addressID, UserID: userID, RecipientName: "Ada", Phone: "0812",
			StreetAddress: "Jl 1", City: "Jakarta", PostalCode: "10110",
		}},
		stubUserReader{user: &memberentity.User{ID: userID, Name: "Ada", Email: "ada@example.com"}},
		catalog,
		catalog,
		nil,
		snap,
		zeroShippingRates(), passthroughTX{},
		zerolog.Nop(),
	)

	resp, err := svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items: []dto.CheckoutItemRequest{
			{ProductVariantID: variantA, Quantity: 2},
			{ProductVariantID: variantB, Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}

	wantTotal := int64(2*1_000_000 + 1_200_000)
	if resp.TotalAmount != wantTotal {
		t.Fatalf("total=%d want=%d", resp.TotalAmount, wantTotal)
	}
	if resp.SnapToken != "snap-token" {
		t.Fatalf("snap token=%q", resp.SnapToken)
	}
	if catalog.stock[variantA] != 3 || catalog.stock[variantB] != 2 {
		t.Fatalf("stock not reserved: A=%d B=%d", catalog.stock[variantA], catalog.stock[variantB])
	}
	if snap.calls != 1 {
		t.Fatalf("expected one snap call, got %d", snap.calls)
	}
}

func TestCheckoutRejectsInsufficientStock(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	addressID := uuid.New()
	variantID := uuid.New()

	catalog := newMemoryCatalog()
	catalog.add(variantID, "Air Max", "42", 500_000, 1, true)

	svc := NewOrderService(
		newMemoryOrderRepo(),
		stubAddressReader{address: &memberentity.Address{ID: addressID, UserID: userID, RecipientName: "Ada", Phone: "0812", StreetAddress: "Jl", City: "Jkt", PostalCode: "10110"}},
		stubUserReader{user: &memberentity.User{ID: userID, Name: "Ada", Email: "ada@example.com"}},
		catalog,
		catalog,
		nil,
		&stubSnap{result: &midtrans.SnapResult{Token: "t", RedirectURL: "u"}},
		zeroShippingRates(), passthroughTX{},
		zerolog.Nop(),
	)

	_, err := svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items:     []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 2}},
	})
	if err == nil {
		t.Fatal("expected insufficient stock error")
	}
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindConflict {
		t.Fatalf("expected conflict, got %#v", err)
	}
	if catalog.stock[variantID] != 1 {
		t.Fatalf("stock should remain unchanged on failure, got %d", catalog.stock[variantID])
	}
}

func TestCheckoutIgnoresClientPriceAndMergesDuplicateVariants(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	addressID := uuid.New()
	variantID := uuid.New()

	catalog := newMemoryCatalog()
	catalog.add(variantID, "Samba", "40", 900_000, 10, true)

	orders := newMemoryOrderRepo()
	svc := NewOrderService(
		orders,
		stubAddressReader{address: &memberentity.Address{ID: addressID, UserID: userID, RecipientName: "Ada", Phone: "0812", StreetAddress: "Jl", City: "Jkt", PostalCode: "10110"}},
		stubUserReader{user: &memberentity.User{ID: userID, Name: "Ada", Email: "ada@example.com"}},
		catalog,
		catalog,
		nil,
		&stubSnap{result: &midtrans.SnapResult{Token: "t", RedirectURL: "u"}},
		zeroShippingRates(), passthroughTX{},
		zerolog.Nop(),
	)

	resp, err := svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items: []dto.CheckoutItemRequest{
			{ProductVariantID: variantID, Quantity: 1},
			{ProductVariantID: variantID, Quantity: 2},
		},
	})
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if resp.TotalAmount != 2_700_000 {
		t.Fatalf("merged total=%d", resp.TotalAmount)
	}
	if len(resp.Items) != 1 || resp.Items[0].Quantity != 3 {
		t.Fatalf("expected merged qty 3, got %#v", resp.Items)
	}
	if catalog.stock[variantID] != 7 {
		t.Fatalf("stock=%d want 7", catalog.stock[variantID])
	}
}

func TestCheckoutCompensatesWhenSnapFails(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	addressID := uuid.New()
	variantID := uuid.New()

	catalog := newMemoryCatalog()
	catalog.add(variantID, "Gazelle", "41", 800_000, 4, true)
	orders := newMemoryOrderRepo()

	svc := NewOrderService(
		orders,
		stubAddressReader{address: &memberentity.Address{ID: addressID, UserID: userID, RecipientName: "Ada", Phone: "0812", StreetAddress: "Jl", City: "Jkt", PostalCode: "10110"}},
		stubUserReader{user: &memberentity.User{ID: userID, Name: "Ada", Email: "ada@example.com"}},
		catalog,
		catalog,
		nil,
		&stubSnap{err: errors.New("midtrans down")},
		zeroShippingRates(), passthroughTX{},
		zerolog.Nop(),
	)

	_, err := svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items:     []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 2}},
	})
	if err == nil {
		t.Fatal("expected snap failure")
	}
	if catalog.stock[variantID] != 4 {
		t.Fatalf("stock should be restored, got %d", catalog.stock[variantID])
	}
	for _, order := range orders.orders {
		if order.Status != entity.StatusFailed {
			t.Fatalf("expected FAILED status, got %s", order.Status)
		}
	}
}

func TestCheckoutCompensatesWhenSnapPersistFails(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	addressID := uuid.New()
	variantID := uuid.New()

	catalog := newMemoryCatalog()
	catalog.add(variantID, "Campus", "42", 700_000, 5, true)
	orders := newMemoryOrderRepo()
	orders.failSnapUpdate = true

	svc := NewOrderService(
		orders,
		stubAddressReader{address: &memberentity.Address{ID: addressID, UserID: userID, RecipientName: "Ada", Phone: "0812", StreetAddress: "Jl", City: "Jkt", PostalCode: "10110"}},
		stubUserReader{user: &memberentity.User{ID: userID, Name: "Ada", Email: "ada@example.com"}},
		catalog,
		catalog,
		nil,
		&stubSnap{result: &midtrans.SnapResult{Token: "tok", RedirectURL: "https://snap.test"}},
		zeroShippingRates(), passthroughTX{},
		zerolog.Nop(),
	)

	_, err := svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items:     []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 1}},
	})
	if err == nil {
		t.Fatal("expected snap persist failure")
	}
	if catalog.stock[variantID] != 5 {
		t.Fatalf("stock should be restored, got %d", catalog.stock[variantID])
	}
	for _, order := range orders.orders {
		if order.Status != entity.StatusFailed {
			t.Fatalf("expected FAILED status, got %s", order.Status)
		}
	}
}

func TestCheckoutRejectsInactiveProduct(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	addressID := uuid.New()
	variantID := uuid.New()
	catalog := newMemoryCatalog()
	catalog.add(variantID, "Retired", "42", 100_000, 5, false)

	svc := NewOrderService(
		newMemoryOrderRepo(),
		stubAddressReader{address: &memberentity.Address{ID: addressID, UserID: userID, RecipientName: "Ada", Phone: "0812", StreetAddress: "Jl", City: "Jkt", PostalCode: "10110"}},
		stubUserReader{user: &memberentity.User{ID: userID, Name: "Ada", Email: "ada@example.com"}},
		catalog,
		catalog,
		nil,
		&stubSnap{result: &midtrans.SnapResult{Token: "t", RedirectURL: "u"}},
		zeroShippingRates(), passthroughTX{},
		zerolog.Nop(),
	)

	_, err := svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items:     []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 1}},
	})
	if err == nil {
		t.Fatal("expected inactive product conflict")
	}
}

func TestCheckoutRejectsEmptyItemsAndForeignAddress(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	addressID := uuid.New()
	variantID := uuid.New()
	catalog := newMemoryCatalog()
	catalog.add(variantID, "Runner", "42", 100_000, 5, true)

	svc := NewOrderService(
		newMemoryOrderRepo(),
		stubAddressReader{err: apperrors.Forbidden("address does not belong to user")},
		stubUserReader{user: &memberentity.User{ID: userID, Name: "Ada", Email: "ada@example.com"}},
		catalog,
		catalog,
		nil,
		&stubSnap{result: &midtrans.SnapResult{Token: "t", RedirectURL: "u"}},
		zeroShippingRates(), passthroughTX{},
		zerolog.Nop(),
	)

	_, err := svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items:     nil,
	})
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected validation for empty items, got %#v", err)
	}

	_, err = svc.Checkout(context.Background(), userID, dto.CheckoutRequest{
		AddressID: addressID,
		Items:     []dto.CheckoutItemRequest{{ProductVariantID: variantID, Quantity: 1}},
	})
	appErr, ok = apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindForbidden {
		t.Fatalf("expected forbidden address, got %#v", err)
	}
}

func TestOrderListAndGetEnforceOwnership(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	other := uuid.New()
	orders := newMemoryOrderRepo()
	order := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: "SV-OWN-1",
		UserID:      owner,
		TotalAmount: 100_000,
		Status:      entity.StatusPending,
		SnapToken:   "tok",
		Items:       []entity.OrderItem{{ProductVariantID: uuid.New(), Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000}},
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed: %v", err)
	}

	svc := NewOrderService(
		orders,
		stubAddressReader{},
		stubUserReader{user: &memberentity.User{ID: owner}},
		newMemoryCatalog(),
		newMemoryCatalog(),
		nil,
		&stubSnap{},
		zeroShippingRates(), passthroughTX{},
		zerolog.Nop(),
	)

	list, meta, err := svc.List(context.Background(), owner, 1, 20)
	if err != nil || len(list) != 1 || !list[0].CanContinuePay || meta.TotalItems != 1 {
		t.Fatalf("list owner: %#v meta=%#v err=%v", list, meta, err)
	}
	otherList, otherMeta, err := svc.List(context.Background(), other, 1, 20)
	if err != nil || len(otherList) != 0 || otherMeta.TotalItems != 0 {
		t.Fatalf("list other should be empty: %#v meta=%#v err=%v", otherList, otherMeta, err)
	}

	detail, err := svc.Get(context.Background(), owner, "SV-OWN-1")
	if err != nil || detail.OrderNumber != "SV-OWN-1" || detail.SnapToken == "" {
		t.Fatalf("get owner: %#v err=%v", detail, err)
	}
	_, err = svc.Get(context.Background(), other, "SV-OWN-1")
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindForbidden {
		t.Fatalf("expected forbidden, got %#v", err)
	}

	all, allMeta, err := svc.ListAll(context.Background(), dto.AdminOrderListQuery{}, 1, 20)
	if err != nil || len(all) != 1 || allMeta.TotalItems != 1 {
		t.Fatalf("admin list: %#v meta=%#v err=%v", all, allMeta, err)
	}
}

func TestOrderListPaginatesMemberAndAdmin(t *testing.T) {
	owner := uuid.New()
	orders := newMemoryOrderRepo()
	for i := 1; i <= 3; i++ {
		order := &entity.Order{
			ID:          uuid.New(),
			OrderNumber: fmt.Sprintf("SV-PAGE-%d", i),
			UserID:      owner,
			TotalAmount: int64(i) * 100_000,
			Status:      entity.StatusPending,
			Items:       []entity.OrderItem{{ProductVariantID: uuid.New(), Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000}},
		}
		if err := orders.Create(context.Background(), order); err != nil {
			t.Fatalf("seed %d: %v", i, err)
		}
	}

	svc := NewOrderService(
		orders,
		stubAddressReader{},
		stubUserReader{user: &memberentity.User{ID: owner}},
		newMemoryCatalog(),
		newMemoryCatalog(),
		nil,
		&stubSnap{},
		zeroShippingRates(), passthroughTX{},
		zerolog.Nop(),
	)

	page, meta, err := svc.List(context.Background(), owner, 2, 1)
	if err != nil || len(page) != 1 || meta.Page != 2 || meta.TotalItems != 3 || meta.TotalPages != 3 {
		t.Fatalf("member page: %#v meta=%#v err=%v", page, meta, err)
	}

	adminPage, adminMeta, err := svc.ListAll(context.Background(), dto.AdminOrderListQuery{}, 3, 1)
	if err != nil || len(adminPage) != 1 || adminMeta.Page != 3 || adminMeta.TotalItems != 3 || adminMeta.TotalPages != 3 {
		t.Fatalf("admin page: %#v meta=%#v err=%v", adminPage, adminMeta, err)
	}
}

func TestAdminListOrdersFiltersByStatusAndOrderNumber(t *testing.T) {
	orders := newMemoryOrderRepo()
	owner := uuid.New()
	seed := []*entity.Order{
		{ID: uuid.New(), OrderNumber: "SV-PAID-100", UserID: owner, TotalAmount: 100_000, Status: entity.StatusPaid, Items: []entity.OrderItem{{Quantity: 1}}},
		{ID: uuid.New(), OrderNumber: "SV-PEND-200", UserID: owner, TotalAmount: 200_000, Status: entity.StatusPending, Items: []entity.OrderItem{{Quantity: 1}}},
		{ID: uuid.New(), OrderNumber: "SV-PAID-300", UserID: owner, TotalAmount: 300_000, Status: entity.StatusPaid, Items: []entity.OrderItem{{Quantity: 1}}},
	}
	for _, order := range seed {
		if err := orders.Create(context.Background(), order); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	svc := NewOrderService(orders, stubAddressReader{}, stubUserReader{}, newMemoryCatalog(), newMemoryCatalog(), nil, &stubSnap{}, zeroShippingRates(), passthroughTX{}, zerolog.Nop())

	paid, paidMeta, err := svc.ListAll(context.Background(), dto.AdminOrderListQuery{Status: "paid"}, 1, 20)
	if err != nil || len(paid) != 2 || paidMeta.TotalItems != 2 {
		t.Fatalf("status filter: %#v meta=%#v err=%v", paid, paidMeta, err)
	}

	search, searchMeta, err := svc.ListAll(context.Background(), dto.AdminOrderListQuery{OrderNumber: "paid-1"}, 1, 20)
	if err != nil || len(search) != 1 || search[0].OrderNumber != "SV-PAID-100" || searchMeta.TotalItems != 1 {
		t.Fatalf("order number search: %#v meta=%#v err=%v", search, searchMeta, err)
	}

	shipped, shippedMeta, err := svc.ListAll(context.Background(), dto.AdminOrderListQuery{Status: "SHIPPED"}, 1, 20)
	if err != nil || len(shipped) != 0 || shippedMeta.TotalItems != 0 {
		t.Fatalf("shipped filter should be valid and empty: %#v meta=%#v err=%v", shipped, shippedMeta, err)
	}

	_, _, err = svc.ListAll(context.Background(), dto.AdminOrderListQuery{Status: "REFUNDED"}, 1, 20)
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected invalid status, got %v", err)
	}
}

func TestAdminGetOrderDetailWithoutOwnership(t *testing.T) {
	orders := newMemoryOrderRepo()
	owner := uuid.New()
	order := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: "SV-ADMIN-1",
		UserID:      owner,
		TotalAmount: 150_000,
		Status:      entity.StatusPaid,
		PaymentType: "gopay",
		ShippingAddressSnapshot: entity.ShippingAddressSnapshot{
			RecipientName: "Ada", Phone: "0812", StreetAddress: "Jl 1", City: "Jakarta", PostalCode: "10110",
		},
		Items: []entity.OrderItem{{
			ProductVariantID: uuid.New(), ProductNameSnapshot: "Air Max", SizeSnapshot: "42",
			UnitPrice: 150_000, Quantity: 1, Subtotal: 150_000,
		}},
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed: %v", err)
	}

	svc := NewOrderService(orders, stubAddressReader{}, stubUserReader{}, newMemoryCatalog(), newMemoryCatalog(), nil, &stubSnap{}, zeroShippingRates(), passthroughTX{}, zerolog.Nop())
	detail, err := svc.GetAdmin(context.Background(), "SV-ADMIN-1")
	if err != nil || detail.OrderNumber != "SV-ADMIN-1" || detail.PaymentType != "gopay" || len(detail.Items) != 1 {
		t.Fatalf("admin detail: %#v err=%v", detail, err)
	}
	if detail.ShippingAddressSnapshot.City != "Jakarta" {
		t.Fatalf("missing shipping snapshot: %#v", detail.ShippingAddressSnapshot)
	}

	pending := &entity.Order{
		ID:              uuid.New(),
		OrderNumber:     "SV-ADMIN-PENDING",
		UserID:          owner,
		TotalAmount:     150_000,
		Status:          entity.StatusPending,
		SnapToken:       "secret-snap-token",
		SnapRedirectURL: "https://snap.test/pay",
		Items:           []entity.OrderItem{{ProductVariantID: uuid.New(), Quantity: 1, UnitPrice: 150_000, Subtotal: 150_000}},
	}
	if err := orders.Create(context.Background(), pending); err != nil {
		t.Fatalf("seed pending: %v", err)
	}
	pendingDetail, err := svc.GetAdmin(context.Background(), "SV-ADMIN-PENDING")
	if err != nil {
		t.Fatalf("admin pending detail: %v", err)
	}
	if pendingDetail.SnapToken != "" || pendingDetail.SnapRedirectURL != "" || pendingDetail.CanContinuePay {
		t.Fatalf("admin detail must omit Snap credentials: %#v", pendingDetail)
	}

	_, err = svc.GetAdmin(context.Background(), "SV-MISSING")
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
}

type stubInventory struct {
	productCount int64
	lowStock     []catalogcontracts.LowStockVariant
}

func (s stubInventory) CountProducts(context.Context) (int64, error) {
	return s.productCount, nil
}

func (s stubInventory) ListLowStockVariants(_ context.Context, maxStock int) ([]catalogcontracts.LowStockVariant, error) {
	out := make([]catalogcontracts.LowStockVariant, 0)
	for _, row := range s.lowStock {
		if row.Stock <= maxStock {
			out = append(out, row)
		}
	}
	return out, nil
}

func TestAdminDashboardIncludesLowStockAndStatusCounts(t *testing.T) {
	orders := newMemoryOrderRepo()
	owner := uuid.New()
	for _, status := range []entity.Status{entity.StatusPending, entity.StatusPaid, entity.StatusPaid} {
		order := &entity.Order{
			ID: uuid.New(), OrderNumber: "SV-" + string(status) + uuid.NewString()[:4], UserID: owner,
			TotalAmount: 100_000, Status: status, Items: []entity.OrderItem{{Quantity: 1}},
		}
		if err := orders.Create(context.Background(), order); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	low := catalogcontracts.LowStockVariant{
		ProductID: uuid.New(), ProductName: "Vault Runner", ProductSlug: "vault-runner",
		VariantID: uuid.New(), Size: "42", SKU: "VR-42", Stock: 2,
	}
	healthy := catalogcontracts.LowStockVariant{
		ProductID: uuid.New(), ProductName: "Vault Runner", ProductSlug: "vault-runner",
		VariantID: uuid.New(), Size: "43", SKU: "VR-43", Stock: 8,
	}
	svc := NewOrderService(
		orders, stubAddressReader{}, stubUserReader{}, newMemoryCatalog(), newMemoryCatalog(),
		stubInventory{productCount: 4, lowStock: []catalogcontracts.LowStockVariant{low, healthy}},
		&stubSnap{}, zeroShippingRates(), passthroughTX{}, zerolog.Nop(),
	)

	dashboard, err := svc.Dashboard(context.Background())
	if err != nil {
		t.Fatalf("dashboard: %v", err)
	}
	if dashboard.ProductCount != 4 {
		t.Fatalf("product_count=%d", dashboard.ProductCount)
	}
	if dashboard.OrdersByStatus["PENDING"] != 1 || dashboard.OrdersByStatus["PAID"] != 2 || dashboard.OrdersByStatus["FAILED"] != 0 {
		t.Fatalf("orders_by_status=%#v", dashboard.OrdersByStatus)
	}
	if len(dashboard.LowStock) != 1 || dashboard.LowStock[0].SKU != "VR-42" || dashboard.LowStock[0].Stock != 2 {
		t.Fatalf("low_stock=%#v", dashboard.LowStock)
	}
}

func TestOrderListReturnsPreviewImages(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	other := uuid.New()
	orders := newMemoryOrderRepo()
	productA := uuid.New()
	productB := uuid.New()
	productC := uuid.New()
	productD := uuid.New()
	order := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: "SV-PREVIEW-1",
		UserID:      owner,
		TotalAmount: 400_000,
		Status:      entity.StatusPaid,
		Items: []entity.OrderItem{
			{ProductVariantID: uuid.New(), ProductID: productA, PrimaryImage: "https://cdn.example/a.jpg", Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000},
			{ProductVariantID: uuid.New(), ProductID: productA, PrimaryImage: "https://cdn.example/a.jpg", Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000},
			{ProductVariantID: uuid.New(), ProductID: productB, PrimaryImage: "", Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000},
			{ProductVariantID: uuid.New(), ProductID: productC, PrimaryImage: "https://cdn.example/c.jpg", Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000},
			{ProductVariantID: uuid.New(), ProductID: productD, PrimaryImage: "https://cdn.example/d.jpg", Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000},
		},
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed owner order: %v", err)
	}
	otherOrder := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: "SV-PREVIEW-OTHER",
		UserID:      other,
		TotalAmount: 100_000,
		Status:      entity.StatusPaid,
		Items: []entity.OrderItem{
			{ProductVariantID: uuid.New(), ProductID: uuid.New(), PrimaryImage: "https://cdn.example/secret.jpg", Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000},
		},
	}
	if err := orders.Create(context.Background(), otherOrder); err != nil {
		t.Fatalf("seed other order: %v", err)
	}

	svc := NewOrderService(
		orders,
		stubAddressReader{},
		stubUserReader{user: &memberentity.User{ID: owner}},
		newMemoryCatalog(),
		newMemoryCatalog(),
		nil,
		&stubSnap{},
		zeroShippingRates(), passthroughTX{},
		zerolog.Nop(),
	)

	list, _, err := svc.List(context.Background(), owner, 1, 20)
	if err != nil || len(list) != 1 {
		t.Fatalf("list owner: %#v err=%v", list, err)
	}
	if list[0].PreviewImages == nil {
		t.Fatal("preview_images must be an array")
	}
	want := []string{"https://cdn.example/a.jpg", "https://cdn.example/c.jpg", "https://cdn.example/d.jpg"}
	if len(list[0].PreviewImages) != len(want) {
		t.Fatalf("preview_images=%v", list[0].PreviewImages)
	}
	for i, imageURL := range want {
		if list[0].PreviewImages[i] != imageURL {
			t.Fatalf("preview_images=%v", list[0].PreviewImages)
		}
	}

	otherList, _, err := svc.List(context.Background(), other, 1, 20)
	if err != nil || len(otherList) != 1 || otherList[0].OrderNumber != "SV-PREVIEW-OTHER" {
		t.Fatalf("list other: %#v err=%v", otherList, err)
	}
	if len(otherList[0].PreviewImages) != 1 || otherList[0].PreviewImages[0] != "https://cdn.example/secret.jpg" {
		t.Fatalf("other preview=%v", otherList[0].PreviewImages)
	}

	adminList, _, err := svc.ListAll(context.Background(), dto.AdminOrderListQuery{}, 1, 20)
	if err != nil || len(adminList) != 2 {
		t.Fatalf("admin list: %#v err=%v", adminList, err)
	}
	foundOwner := false
	for _, item := range adminList {
		if item.OrderNumber != "SV-PREVIEW-1" {
			continue
		}
		foundOwner = true
		if len(item.PreviewImages) != 3 || item.PreviewImages[0] != want[0] {
			t.Fatalf("admin preview=%v", item.PreviewImages)
		}
	}
	if !foundOwner {
		t.Fatal("admin list missing owner order")
	}

	emptyOrder := &entity.Order{
		ID:          uuid.New(),
		OrderNumber: "SV-PREVIEW-EMPTY",
		UserID:      owner,
		TotalAmount: 100_000,
		Status:      entity.StatusPaid,
		Items: []entity.OrderItem{
			{ProductVariantID: uuid.New(), ProductID: uuid.New(), PrimaryImage: "   ", Quantity: 1, UnitPrice: 100_000, Subtotal: 100_000},
		},
	}
	if err := orders.Create(context.Background(), emptyOrder); err != nil {
		t.Fatalf("seed empty preview: %v", err)
	}
	emptyList, _, err := svc.List(context.Background(), owner, 1, 20)
	if err != nil {
		t.Fatalf("list empty preview: %v", err)
	}
	var emptySummary *dto.OrderSummary
	for i := range emptyList {
		if emptyList[i].OrderNumber == "SV-PREVIEW-EMPTY" {
			emptySummary = &emptyList[i]
			break
		}
	}
	if emptySummary == nil || emptySummary.PreviewImages == nil || len(emptySummary.PreviewImages) != 0 {
		t.Fatalf("expected empty preview array, got %#v", emptySummary)
	}
}

func TestAdminDashboardRequiresInventoryReader(t *testing.T) {
	svc := NewOrderService(newMemoryOrderRepo(), stubAddressReader{}, stubUserReader{}, newMemoryCatalog(), newMemoryCatalog(), nil, &stubSnap{}, zeroShippingRates(), passthroughTX{}, zerolog.Nop())
	_, err := svc.Dashboard(context.Background())
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindInternal {
		t.Fatalf("expected internal error, got %v", err)
	}
}
