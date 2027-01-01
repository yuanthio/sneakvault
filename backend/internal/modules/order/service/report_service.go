package service

import (
	"context"
	"strings"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// Report returns read-only sales figures for an inclusive store-calendar date range.
// Revenue uses paid_at and ignores PENDING, CANCELLED, EXPIRED, and FAILED orders.
func (s *OrderService) Report(ctx context.Context, query dto.AdminReportQuery) (*dto.AdminReport, error) {
	startDate := strings.TrimSpace(query.StartDate)
	endDate := strings.TrimSpace(query.EndDate)
	from, to, err := entity.ParseReportWindow(startDate, endDate)
	if err != nil {
		return nil, apperrors.Validation(err.Error())
	}

	sales, err := s.orders.ReportSales(ctx, from, to, entity.RevenueStatusNames(), entity.ReportListLimit)
	if err != nil {
		return nil, err
	}
	refundAmount := sales.RefundAmount
	if s.returns != nil {
		refundAmount, err = s.returns.SumSucceededRefunds(ctx, from, to)
		if err != nil {
			return nil, err
		}
	}

	report := &dto.AdminReport{
		StartDate:      startDate,
		EndDate:        endDate,
		Revenue:        sales.Revenue,
		ItemsSubtotal:  sales.ItemsSubtotal,
		DiscountAmount: sales.DiscountAmount,
		ShippingFee:    sales.ShippingFee,
		PaidOrderCount: sales.PaidOrderCount,
		RefundAmount:   refundAmount,
		NetRevenue:     sales.Revenue - refundAmount,
		TopProducts:    make([]dto.ReportProductSale, 0, len(sales.TopProducts)),
		SoldOutSizes:   make([]dto.ReportSoldOutSize, 0, len(sales.SoldOutSizes)),
	}
	for _, row := range sales.TopProducts {
		report.TopProducts = append(report.TopProducts, dto.ReportProductSale{
			ProductID:    row.ProductID.String(),
			ProductName:  row.ProductName,
			ProductSlug:  row.ProductSlug,
			SoldQuantity: row.SoldQuantity,
			LineSubtotal: row.LineSubtotal,
		})
	}
	for _, row := range sales.SoldOutSizes {
		report.SoldOutSizes = append(report.SoldOutSizes, dto.ReportSoldOutSize{
			ProductID:    row.ProductID.String(),
			ProductName:  row.ProductName,
			ProductSlug:  row.ProductSlug,
			VariantID:    row.VariantID.String(),
			Size:         row.Size,
			SKU:          row.SKU,
			SoldQuantity: row.SoldQuantity,
			OrderCount:   row.OrderCount,
		})
	}
	return report, nil
}
