package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/coupon/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/coupon/service"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// CouponHandler exposes admin coupon endpoints.
type CouponHandler struct {
	coupons *service.CouponService
}

func NewCouponHandler(coupons *service.CouponService) *CouponHandler {
	return &CouponHandler{coupons: coupons}
}

// List godoc
// @Summary List coupons
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/coupons [get]
func (h *CouponHandler) List(c *gin.Context) {
	items, err := h.coupons.List(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

// Create godoc
// @Summary Create a coupon
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.UpsertCouponRequest true "Coupon payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /admin/coupons [post]
func (h *CouponHandler) Create(c *gin.Context) {
	var req dto.UpsertCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid coupon payload")
		return
	}
	item, err := h.coupons.Create(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, item)
}

// Update godoc
// @Summary Update a coupon
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Coupon ID"
// @Param body body dto.UpsertCouponRequest true "Coupon payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /admin/coupons/{id} [put]
func (h *CouponHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid coupon id")
		return
	}
	var req dto.UpsertCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid coupon payload")
		return
	}
	item, err := h.coupons.Update(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}
