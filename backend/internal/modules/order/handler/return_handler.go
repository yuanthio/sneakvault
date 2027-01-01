package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/service"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// ReturnHandler exposes member and admin return endpoints.
type ReturnHandler struct {
	returns *service.ReturnService
}

// NewReturnHandler builds the return HTTP handler.
func NewReturnHandler(returns *service.ReturnService) *ReturnHandler {
	return &ReturnHandler{returns: returns}
}

// Create godoc
// @Summary Request a return or size exchange
// @Description Only the owning member of a DELIVERED order may apply, within 7x24 hours after delivered_at. Refund amounts from the client are ignored.
// @Tags orders
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param order_number path string true "Order number"
// @Param body body dto.CreateReturnRequest true "Return payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /orders/{order_number}/returns [post]
func (h *ReturnHandler) Create(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	var req dto.CreateReturnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid return payload")
		return
	}
	created, err := h.returns.Create(c.Request.Context(), userID, c.Param("order_number"), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, created)
}

// ListMine godoc
// @Summary List return requests for one member order
// @Tags orders
// @Security BearerAuth
// @Produce json
// @Param order_number path string true "Order number"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /orders/{order_number}/returns [get]
func (h *ReturnHandler) ListMine(c *gin.Context) {
	userID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	items, err := h.returns.ListMine(c.Request.Context(), userID, c.Param("order_number"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

// ListAdmin godoc
// @Summary List the admin return queue
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Param status query string false "PENDING, APPROVED, REJECTED, or COMPLETED"
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/returns [get]
func (h *ReturnHandler) ListAdmin(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	items, meta, err := h.returns.ListAdmin(c.Request.Context(), c.Query("status"), page, pageSize)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.JSONWithMeta(c, http.StatusOK, items, meta)
}

// Decide godoc
// @Summary Approve or reject a return request
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Return request id"
// @Param body body dto.DecideReturnRequest true "Decision payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /admin/returns/{id} [put]
func (h *ReturnHandler) Decide(c *gin.Context) {
	adminID, returnID, ok := adminReturnIDs(c)
	if !ok {
		return
	}
	var req dto.DecideReturnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid return decision payload")
		return
	}
	updated, err := h.returns.Decide(c.Request.Context(), adminID, returnID, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, updated)
}

// Receive godoc
// @Summary Mark return goods received and process stock and refund
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Return request id"
// @Param body body dto.ReceiveReturnRequest true "Receive payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /admin/returns/{id}/receive [post]
func (h *ReturnHandler) Receive(c *gin.Context) {
	adminID, returnID, ok := adminReturnIDs(c)
	if !ok {
		return
	}
	var req dto.ReceiveReturnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid return receive payload")
		return
	}
	updated, err := h.returns.Receive(c.Request.Context(), adminID, returnID, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, updated)
}

// RetryRefund godoc
// @Summary Retry a failed Midtrans refund
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Param id path string true "Return request id"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /admin/returns/{id}/refund/retry [post]
func (h *ReturnHandler) RetryRefund(c *gin.Context) {
	adminID, returnID, ok := adminReturnIDs(c)
	if !ok {
		return
	}
	updated, err := h.returns.RetryRefund(c.Request.Context(), adminID, returnID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, updated)
}

// ManualRefund godoc
// @Summary Switch a failed refund to manual or complete a manual refund
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Return request id"
// @Param body body dto.ManualRefundRequest false "Manual reference"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /admin/returns/{id}/refund/manual [post]
func (h *ReturnHandler) ManualRefund(c *gin.Context) {
	adminID, returnID, ok := adminReturnIDs(c)
	if !ok {
		return
	}
	var req dto.ManualRefundRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			response.FailMessage(c, http.StatusBadRequest, "validation", "invalid manual refund payload")
			return
		}
	}
	updated, err := h.returns.ManualRefund(c.Request.Context(), adminID, returnID, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, updated)
}

func adminReturnIDs(c *gin.Context) (uuid.UUID, uuid.UUID, bool) {
	adminID, err := middleware.UserIDFromContext(c)
	if err != nil {
		response.FailMessage(c, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return uuid.Nil, uuid.Nil, false
	}
	returnID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid return id")
		return uuid.Nil, uuid.Nil, false
	}
	return adminID, returnID, true
}
