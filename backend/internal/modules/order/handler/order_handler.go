package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/service"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// OrderHandler exposes checkout HTTP endpoints.
type OrderHandler struct {
	orders *service.OrderService
}

func NewOrderHandler(orders *service.OrderService) *OrderHandler {
	return &OrderHandler{orders: orders}
}

// Checkout godoc
// @Summary Checkout cart, apply backend shipping and coupon, and create Midtrans Snap payment
// @Description Inactive products and products in hidden categories are rejected with 409.
// @Tags orders
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.CheckoutRequest true "Checkout payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /checkout [post]
func (h *OrderHandler) Checkout(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	var req dto.CheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid checkout payload")
		return
	}

	result, err := h.orders.Checkout(c.Request.Context(), userID, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, result)
}

// List godoc
// @Summary List member orders and reconcile pending Midtrans payments
// @Description Each order includes up to three current primary product photos in preview_images.
// @Tags orders
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /orders [get]
func (h *OrderHandler) List(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	items, meta, err := h.orders.List(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.JSONWithMeta(c, http.StatusOK, items, meta)
}

// Get godoc
// @Summary Get member order detail, reconcile a pending payment, and report email confirmation state
// @Tags orders
// @Security BearerAuth
// @Produce json
// @Param order_number path string true "Order number"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /orders/{order_number} [get]
func (h *OrderHandler) Get(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	detail, err := h.orders.Get(c.Request.Context(), userID, c.Param("order_number"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, detail)
}

// Cancel godoc
// @Summary Cancel a pending member order and expire the Midtrans transaction
// @Tags orders
// @Security BearerAuth
// @Produce json
// @Param order_number path string true "Order number"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /orders/{order_number}/cancel [post]
func (h *OrderHandler) Cancel(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	detail, err := h.orders.Cancel(c.Request.Context(), userID, c.Param("order_number"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, detail)
}

// ListAllAdmin godoc
// @Summary List all store orders
// @Description Each order includes up to three current primary product photos in preview_images.
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Param status query string false "Order status filter"
// @Param order_number query string false "Order number search"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/orders [get]
func (h *OrderHandler) ListAllAdmin(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	items, meta, err := h.orders.ListAll(c.Request.Context(), dto.AdminOrderListQuery{
		Status:      c.Query("status"),
		OrderNumber: c.Query("order_number"),
	}, page, pageSize)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.JSONWithMeta(c, http.StatusOK, items, meta)
}

// GetAdmin godoc
// @Summary Get store order detail and reconcile a pending Midtrans payment
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Param order_number path string true "Order number"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /admin/orders/{order_number} [get]
func (h *OrderHandler) GetAdmin(c *gin.Context) {
	detail, err := h.orders.GetAdmin(c.Request.Context(), c.Param("order_number"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, detail)
}

// UpdateFulfillment godoc
// @Summary Advance admin order fulfillment
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param order_number path string true "Order number"
// @Param body body dto.FulfillmentRequest true "Fulfillment payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /admin/orders/{order_number}/fulfillment [put]
func (h *OrderHandler) UpdateFulfillment(c *gin.Context) {
	var req dto.FulfillmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid fulfillment payload")
		return
	}
	detail, err := h.orders.UpdateFulfillment(c.Request.Context(), c.Param("order_number"), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, detail)
}

// Dashboard godoc
// @Summary Admin store dashboard
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/dashboard [get]
func (h *OrderHandler) Dashboard(c *gin.Context) {
	payload, err := h.orders.Dashboard(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, payload)
}

// Report godoc
// @Summary Admin sales report for a store-calendar date range
// @Description Revenue is paid total_amount and equals items_subtotal - discount_amount + shipping_fee. refund_amount sums succeeded refunds in the window. net_revenue is revenue minus refund_amount and may be negative. Top product line_subtotal is pre-coupon. Sold-out sizes rank paid quantity and do not use current stock. Product names come from order snapshots.
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Param start_date query string true "Inclusive start date YYYY-MM-DD in Asia/Jakarta"
// @Param end_date query string true "Inclusive end date YYYY-MM-DD in Asia/Jakarta"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/reports [get]
func (h *OrderHandler) Report(c *gin.Context) {
	payload, err := h.orders.Report(c.Request.Context(), dto.AdminReportQuery{
		StartDate: c.Query("start_date"),
		EndDate:   c.Query("end_date"),
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, payload)
}
