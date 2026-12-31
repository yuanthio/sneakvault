package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/service"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// ShippingHandler exposes checkout quote and admin shipping-rate endpoints.
type ShippingHandler struct {
	orders *service.OrderService
	rates  *service.ShippingRateService
}

func NewShippingHandler(orders *service.OrderService, rates *service.ShippingRateService) *ShippingHandler {
	return &ShippingHandler{orders: orders, rates: rates}
}

// Quote godoc
// @Summary Quote checkout subtotal, coupon discount, shipping, and total
// @Description Inactive products and products in hidden categories are rejected with 409.
// @Tags orders
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.CheckoutRequest true "Quote payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /checkout/quote [post]
func (h *ShippingHandler) Quote(c *gin.Context) {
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
	result, err := h.orders.Quote(c.Request.Context(), userID, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

// ListRates godoc
// @Summary List store shipping rates
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/shipping-rates [get]
func (h *ShippingHandler) ListRates(c *gin.Context) {
	items, err := h.rates.List(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

// CreateRate godoc
// @Summary Create a city shipping rate or default rate
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.UpsertShippingRateRequest true "Shipping rate payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /admin/shipping-rates [post]
func (h *ShippingHandler) CreateRate(c *gin.Context) {
	var req dto.UpsertShippingRateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid shipping rate payload")
		return
	}
	item, err := h.rates.Create(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, item)
}

// UpdateRate godoc
// @Summary Update a shipping rate
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Shipping rate ID"
// @Param body body dto.UpsertShippingRateRequest true "Shipping rate payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /admin/shipping-rates/{id} [put]
func (h *ShippingHandler) UpdateRate(c *gin.Context) {
	id, ok := parseShippingRateID(c)
	if !ok {
		return
	}
	var req dto.UpsertShippingRateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid shipping rate payload")
		return
	}
	item, err := h.rates.Update(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

// DeleteRate godoc
// @Summary Delete a city shipping rate
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Param id path string true "Shipping rate ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /admin/shipping-rates/{id} [delete]
func (h *ShippingHandler) DeleteRate(c *gin.Context) {
	id, ok := parseShippingRateID(c)
	if !ok {
		return
	}
	if err := h.rates.Delete(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

func parseShippingRateID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid shipping rate id")
		return uuid.Nil, false
	}
	return id, true
}
