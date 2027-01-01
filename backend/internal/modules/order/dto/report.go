package dto

// AdminReportQuery is the date filter for GET /admin/reports.
type AdminReportQuery struct {
	StartDate string
	EndDate   string
}

// AdminReport is returned by GET /admin/reports.
// Revenue is the sum of paid total_amount values and equals ItemsSubtotal - DiscountAmount + ShippingFee.
// RefundAmount is succeeded refunds whose refunded_at falls in the window. NetRevenue is Revenue - RefundAmount.
type AdminReport struct {
	StartDate      string              `json:"start_date"`
	EndDate        string              `json:"end_date"`
	Revenue        int64               `json:"revenue"`
	ItemsSubtotal  int64               `json:"items_subtotal"`
	DiscountAmount int64               `json:"discount_amount"`
	ShippingFee    int64               `json:"shipping_fee"`
	PaidOrderCount int64               `json:"paid_order_count"`
	RefundAmount   int64               `json:"refund_amount"`
	NetRevenue     int64               `json:"net_revenue"`
	TopProducts    []ReportProductSale `json:"top_products"`
	SoldOutSizes   []ReportSoldOutSize `json:"sold_out_sizes"`
}

// ReportProductSale is a best-selling product in the report window.
// ProductName is frozen from the order snapshot. LineSubtotal is pre-coupon and excludes shipping.
type ReportProductSale struct {
	ProductID    string `json:"product_id"`
	ProductName  string `json:"product_name"`
	ProductSlug  string `json:"product_slug"`
	SoldQuantity int64  `json:"sold_quantity"`
	LineSubtotal int64  `json:"line_subtotal"`
}

// ReportSoldOutSize is a size that sold the most in paid orders during the window.
// Historical stock is not stored, so this list does not use current inventory.
type ReportSoldOutSize struct {
	ProductID    string `json:"product_id"`
	ProductName  string `json:"product_name"`
	ProductSlug  string `json:"product_slug"`
	VariantID    string `json:"variant_id"`
	Size         string `json:"size"`
	SKU          string `json:"sku"`
	SoldQuantity int64  `json:"sold_quantity"`
	OrderCount   int64  `json:"order_count"`
}
