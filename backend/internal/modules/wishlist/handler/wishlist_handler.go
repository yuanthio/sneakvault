package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/wishlist/service"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// WishlistHandler exposes member wishlist endpoints.
type WishlistHandler struct {
	wishlist *service.WishlistService
}

func NewWishlistHandler(wishlist *service.WishlistService) *WishlistHandler {
	return &WishlistHandler{wishlist: wishlist}
}

// List godoc
// @Summary List member wishlist
// @Description Inactive products and products in hidden categories are omitted.
// @Tags wishlist
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /wishlist [get]
func (h *WishlistHandler) List(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	items, err := h.wishlist.List(c.Request.Context(), userID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

// Add godoc
// @Summary Save a product to the member wishlist
// @Description Returns 404 for inactive products and products in hidden categories.
// @Tags wishlist
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.AddWishlistRequest true "Wishlist payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /wishlist [post]
func (h *WishlistHandler) Add(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	var req dto.AddWishlistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid wishlist payload")
		return
	}
	if err := h.wishlist.Add(c.Request.Context(), userID, req); err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, gin.H{"saved": true})
}

// Remove godoc
// @Summary Remove a product from the member wishlist
// @Tags wishlist
// @Security BearerAuth
// @Produce json
// @Param productId path string true "Product ID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /wishlist/{productId} [delete]
func (h *WishlistHandler) Remove(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	productID, err := uuid.Parse(c.Param("productId"))
	if err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid productId")
		return
	}
	if err := h.wishlist.Remove(c.Request.Context(), userID, productID); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"removed": true})
}
