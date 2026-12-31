package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/review/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/review/service"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// ReviewHandler exposes public, member, and admin review endpoints.
type ReviewHandler struct {
	reviews *service.ReviewService
}

func NewReviewHandler(reviews *service.ReviewService) *ReviewHandler {
	return &ReviewHandler{reviews: reviews}
}

// ListPublic godoc
// @Summary List visible product reviews
// @Description Returns 404 for inactive products and products in hidden categories.
// @Tags reviews
// @Produce json
// @Param slug path string true "Product slug"
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /products/{slug}/reviews [get]
func (h *ReviewHandler) ListPublic(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	data, meta, err := h.reviews.ListPublic(c.Request.Context(), c.Param("slug"), page, pageSize)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.JSONWithMeta(c, http.StatusOK, data, meta)
}

// Create godoc
// @Summary Create a product review
// @Description Returns 404 for inactive products and products in hidden categories.
// @Tags reviews
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.CreateReviewRequest true "Review payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /reviews [post]
func (h *ReviewHandler) Create(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	var req dto.CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid review payload")
		return
	}
	item, err := h.reviews.Create(c.Request.Context(), userID, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, item)
}

// ListMine godoc
// @Summary List the authenticated member reviews
// @Tags reviews
// @Security BearerAuth
// @Produce json
// @Param product_id query string false "Filter by product ID"
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /reviews [get]
func (h *ReviewHandler) ListMine(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	items, meta, err := h.reviews.ListMine(c.Request.Context(), userID, c.Query("product_id"), page, pageSize)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.JSONWithMeta(c, http.StatusOK, items, meta)
}

// GetMine godoc
// @Summary Get one owned product review
// @Tags reviews
// @Security BearerAuth
// @Produce json
// @Param id path string true "Review ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /reviews/{id} [get]
func (h *ReviewHandler) GetMine(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	reviewID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid review id")
		return
	}
	item, err := h.reviews.GetMine(c.Request.Context(), userID, reviewID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

// Update godoc
// @Summary Update an owned product review
// @Tags reviews
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Review ID"
// @Param body body dto.UpdateReviewRequest true "Review payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /reviews/{id} [put]
func (h *ReviewHandler) Update(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	reviewID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid review id")
		return
	}
	var req dto.UpdateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid review payload")
		return
	}
	item, err := h.reviews.Update(c.Request.Context(), userID, reviewID, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

// Delete godoc
// @Summary Delete an owned product review
// @Tags reviews
// @Security BearerAuth
// @Produce json
// @Param id path string true "Review ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /reviews/{id} [delete]
func (h *ReviewHandler) Delete(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	reviewID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid review id")
		return
	}
	if err := h.reviews.Delete(c.Request.Context(), userID, reviewID); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// ListAdmin godoc
// @Summary List all product reviews
// @Tags admin-reviews
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/reviews [get]
func (h *ReviewHandler) ListAdmin(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	items, meta, err := h.reviews.ListAdmin(c.Request.Context(), page, pageSize)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.JSONWithMeta(c, http.StatusOK, items, meta)
}

// SetVisibility godoc
// @Summary Hide or republish a product review
// @Tags admin-reviews
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Review ID"
// @Param body body dto.UpdateVisibilityRequest true "Visibility payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /admin/reviews/{id}/visibility [put]
func (h *ReviewHandler) SetVisibility(c *gin.Context) {
	reviewID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid review id")
		return
	}
	var req dto.UpdateVisibilityRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.IsHidden == nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid review payload")
		return
	}
	item, err := h.reviews.SetVisibility(c.Request.Context(), reviewID, *req.IsHidden)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}
