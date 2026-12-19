package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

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

// Update godoc
// @Summary Update a shipping address
// @Tags addresses
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Address ID"
// @Param body body dto.UpdateAddressRequest true "Address payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /addresses/{id} [put]
func (h *AddressHandler) Update(c *gin.Context) {
	userID, addressID, ok := addressIDsFromRequest(c)
	if !ok {
		return
	}

	var req dto.UpdateAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid address payload")
		return
	}

	item, err := h.addresses.Update(c.Request.Context(), userID, addressID, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

// Delete godoc
// @Summary Delete a shipping address
// @Tags addresses
// @Security BearerAuth
// @Produce json
// @Param id path string true "Address ID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /addresses/{id} [delete]
func (h *AddressHandler) Delete(c *gin.Context) {
	userID, addressID, ok := addressIDsFromRequest(c)
	if !ok {
		return
	}

	if err := h.addresses.Delete(c.Request.Context(), userID, addressID); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.MessageResponse{Message: "address deleted"})
}

// SetDefault godoc
// @Summary Mark a shipping address as the default
// @Tags addresses
// @Security BearerAuth
// @Produce json
// @Param id path string true "Address ID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /addresses/{id}/default [put]
func (h *AddressHandler) SetDefault(c *gin.Context) {
	userID, addressID, ok := addressIDsFromRequest(c)
	if !ok {
		return
	}

	item, err := h.addresses.SetDefault(c.Request.Context(), userID, addressID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

func addressIDsFromRequest(c *gin.Context) (uuid.UUID, uuid.UUID, bool) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return uuid.Nil, uuid.Nil, false
	}

	addressID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid address id")
		return uuid.Nil, uuid.Nil, false
	}
	return userID, addressID, true
}
