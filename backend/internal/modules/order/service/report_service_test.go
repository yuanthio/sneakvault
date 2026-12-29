package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

func TestReportRejectsInvalidDateRange(t *testing.T) {
	svc := NewOrderService(newMemoryOrderRepo(), stubAddressReader{}, stubUserReader{}, newMemoryCatalog(), newMemoryCatalog(), stubInventory{}, &stubSnap{}, zeroShippingRates(), passthroughTX{}, zerolog.Nop())

	_, err := svc.Report(context.Background(), dto.AdminReportQuery{StartDate: "2026-12-26", EndDate: "2026-12-25"})
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestReportCountsOnlyPaidStatusesInsideWindow(t *testing.T) {
	orders := newMemoryOrderRepo()
	orders.reportVariants = map[uuid.UUID]reportVariant{}

	productID := uuid.New()
	soldOutID := uuid.New()
	inStockID := uuid.New()
	orders.reportVariants[soldOutID] = reportVariant{
		productID: productID, productName: "Ridge Tempo", productSlug: "ridge-tempo",
		size: "39", sku: "RTM-39", stock: 0,
	}
	orders.reportVariants[inStockID] = reportVariant{
		productID: productID, productName: "Ridge Tempo", productSlug: "ridge-tempo",
		size: "40", sku: "RTM-40", stock: 4,
	}

	inside := time.Date(2026, 12, 25, 3, 0, 0, 0, time.UTC)  // 10:00 WIB
	before := time.Date(2026, 12, 24, 16, 0, 0, 0, time.UTC) // 23:00 WIB previous store day
	after := time.Date(2026, 12, 25, 17, 0, 0, 0, time.UTC)  // next store midnight

	seedReportOrder(t, orders, entity.StatusPaid, 200_000, inside, soldOutID, 2, 200_000)
	seedReportOrder(t, orders, entity.StatusDelivered, 150_000, inside, inStockID, 1, 150_000)
	seedReportOrder(t, orders, entity.StatusPending, 999_000, inside, soldOutID, 1, 999_000)
	seedReportOrder(t, orders, entity.StatusCancelled, 888_000, inside, soldOutID, 1, 888_000)
	seedReportOrder(t, orders, entity.StatusExpired, 777_000, inside, soldOutID, 1, 777_000)
	seedReportOrder(t, orders, entity.StatusFailed, 666_000, inside, soldOutID, 1, 666_000)
	seedReportOrder(t, orders, entity.StatusPaid, 111_000, before, soldOutID, 1, 111_000)
	seedReportOrder(t, orders, entity.StatusShipped, 222_000, after, soldOutID, 1, 222_000)

	svc := NewOrderService(orders, stubAddressReader{}, stubUserReader{}, newMemoryCatalog(), newMemoryCatalog(), stubInventory{}, &stubSnap{}, zeroShippingRates(), passthroughTX{}, zerolog.Nop())
	report, err := svc.Report(context.Background(), dto.AdminReportQuery{StartDate: "2026-12-25", EndDate: "2026-12-25"})
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if report.Revenue != 350_000 || report.PaidOrderCount != 2 {
		t.Fatalf("revenue=%d count=%d", report.Revenue, report.PaidOrderCount)
	}
	if report.ItemsSubtotal != 350_000 || report.DiscountAmount != 0 || report.ShippingFee != 0 {
		t.Fatalf("breakdown subtotal=%d discount=%d shipping=%d", report.ItemsSubtotal, report.DiscountAmount, report.ShippingFee)
	}
	if report.Revenue != report.ItemsSubtotal-report.DiscountAmount+report.ShippingFee {
		t.Fatalf("revenue %d does not match breakdown", report.Revenue)
	}
	if len(report.TopProducts) != 1 || report.TopProducts[0].SoldQuantity != 3 || report.TopProducts[0].LineSubtotal != 350_000 {
		t.Fatalf("top_products=%#v", report.TopProducts)
	}
	if len(report.SoldOutSizes) != 2 || report.SoldOutSizes[0].SKU != "RTM-39" || report.SoldOutSizes[0].SoldQuantity != 2 {
		t.Fatalf("sold_out_sizes=%#v", report.SoldOutSizes)
	}
	if report.SoldOutSizes[1].SKU != "RTM-40" || report.SoldOutSizes[1].SoldQuantity != 1 {
		t.Fatalf("in-stock size missing from sold_out_sizes=%#v", report.SoldOutSizes)
	}
}

func TestReportKeepsSoldSizesAfterRestockAndIgnoresUnsoldZeroStock(t *testing.T) {
	orders := newMemoryOrderRepo()
	orders.reportVariants = map[uuid.UUID]reportVariant{}

	productID := uuid.New()
	restockedID := uuid.New()
	unsoldZeroID := uuid.New()
	orders.reportVariants[restockedID] = reportVariant{
		productID: productID, productName: "Catalog Name", productSlug: "ridge-tempo",
		size: "39", sku: "RTM-39", stock: 8,
	}
	orders.reportVariants[unsoldZeroID] = reportVariant{
		productID: productID, productName: "Catalog Name", productSlug: "ridge-tempo",
		size: "41", sku: "RTM-41", stock: 0,
	}

	inside := time.Date(2026, 12, 25, 3, 0, 0, 0, time.UTC)
	seedReportOrder(t, orders, entity.StatusPaid, 200_000, inside, restockedID, 2, 200_000)

	svc := NewOrderService(orders, stubAddressReader{}, stubUserReader{}, newMemoryCatalog(), newMemoryCatalog(), stubInventory{}, &stubSnap{}, zeroShippingRates(), passthroughTX{}, zerolog.Nop())
	report, err := svc.Report(context.Background(), dto.AdminReportQuery{StartDate: "2026-12-25", EndDate: "2026-12-25"})
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if len(report.SoldOutSizes) != 1 || report.SoldOutSizes[0].SKU != "RTM-39" {
		t.Fatalf("sold_out_sizes=%#v", report.SoldOutSizes)
	}
}

func TestReportReconcilesRevenueAndFreezesSnapshotNames(t *testing.T) {
	orders := newMemoryOrderRepo()
	orders.reportVariants = map[uuid.UUID]reportVariant{}

	productID := uuid.New()
	variantID := uuid.New()
	orders.reportVariants[variantID] = reportVariant{
		productID: productID, productName: "Renamed Catalog Shoe", productSlug: "ridge-tempo",
		size: "42", sku: "RTM-42", stock: 3,
	}

	inside := time.Date(2026, 12, 25, 3, 0, 0, 0, time.UTC)
	paid := inside
	order := &entity.Order{
		ID:             uuid.New(),
		OrderNumber:    "SV-REPORT1",
		UserID:         uuid.New(),
		ItemsSubtotal:  200_000,
		DiscountAmount: 40_000,
		ShippingFee:    20_000,
		TotalAmount:    180_000,
		Status:         entity.StatusPaid,
		PaidAt:         &paid,
		Items: []entity.OrderItem{{
			ProductVariantID:    variantID,
			ProductID:           productID,
			ProductSlug:         "ridge-tempo",
			ProductNameSnapshot: "Checkout Shoe Name",
			SizeSnapshot:        "39",
			Quantity:            2,
			Subtotal:            200_000,
		}},
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed: %v", err)
	}

	svc := NewOrderService(orders, stubAddressReader{}, stubUserReader{}, newMemoryCatalog(), newMemoryCatalog(), stubInventory{}, &stubSnap{}, zeroShippingRates(), passthroughTX{}, zerolog.Nop())
	report, err := svc.Report(context.Background(), dto.AdminReportQuery{StartDate: "2026-12-25", EndDate: "2026-12-25"})
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if report.Revenue != 180_000 || report.ItemsSubtotal != 200_000 || report.DiscountAmount != 40_000 || report.ShippingFee != 20_000 {
		t.Fatalf("money=%#v", report)
	}
	if report.Revenue != report.ItemsSubtotal-report.DiscountAmount+report.ShippingFee {
		t.Fatalf("revenue %d does not match breakdown", report.Revenue)
	}
	if len(report.TopProducts) != 1 || report.TopProducts[0].ProductName != "Checkout Shoe Name" || report.TopProducts[0].LineSubtotal != 200_000 {
		t.Fatalf("top_products=%#v", report.TopProducts)
	}
	if report.TopProducts[0].LineSubtotal != report.ItemsSubtotal {
		t.Fatalf("line_subtotal=%d items_subtotal=%d", report.TopProducts[0].LineSubtotal, report.ItemsSubtotal)
	}
	if len(report.SoldOutSizes) != 1 || report.SoldOutSizes[0].ProductName != "Checkout Shoe Name" || report.SoldOutSizes[0].Size != "39" {
		t.Fatalf("sold_out_sizes=%#v", report.SoldOutSizes)
	}
}

func seedReportOrder(t *testing.T, orders *memoryOrderRepo, status entity.Status, total int64, paidAt time.Time, variantID uuid.UUID, qty int, line int64) {
	t.Helper()
	paid := paidAt
	variant := orders.reportVariants[variantID]
	order := &entity.Order{
		ID:            uuid.New(),
		OrderNumber:   "SV-" + uuid.NewString()[:8],
		UserID:        uuid.New(),
		ItemsSubtotal: line,
		TotalAmount:   total,
		Status:        status,
		PaidAt:        &paid,
		Items: []entity.OrderItem{{
			ProductVariantID:    variantID,
			ProductID:           variant.productID,
			ProductSlug:         variant.productSlug,
			ProductNameSnapshot: variant.productName,
			SizeSnapshot:        variant.size,
			Quantity:            qty,
			Subtotal:            line,
		}},
	}
	if err := orders.Create(context.Background(), order); err != nil {
		t.Fatalf("seed: %v", err)
	}
}
