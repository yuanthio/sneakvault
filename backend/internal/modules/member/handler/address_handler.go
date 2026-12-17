package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/modules/member/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/member/service"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// AddressHandler exposes shipping address HTTP endpoints.
type AddressHandler struct {
	addresses *service.AddressService
}

func NewAddressHandler(addresses *service.AddressService) *AddressHandler {
	return &AddressHandler{addresses: addresses}
}

// List godoc
// @Summary List member shipping addresses
// @Tags addresses
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /addresses [get]
func (h *AddressHandler) List(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	items, err := h.addresses.List(c.Request.Context(), userID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

// Create godoc
// @Summary Create a shipping address
// @Tags addresses
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.CreateAddressRequest true "Address payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /addresses [post]
func (h *AddressHandler) Create(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	var req dto.CreateAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid address payload")
		return
	}

	item, err := h.addresses.Create(c.Request.Context(), userID, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, item)
}
