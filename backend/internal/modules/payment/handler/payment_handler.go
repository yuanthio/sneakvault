package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	paymentdto "github.com/yuanthio/sneakvault/backend/internal/modules/payment/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/payment/service"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// PaymentHandler exposes Midtrans webhook endpoints.
type PaymentHandler struct {
	payments *service.PaymentService
}

func NewPaymentHandler(payments *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{payments: payments}
}

// MidtransNotification godoc
// @Summary Midtrans payment notification webhook
// @Tags payments
// @Accept json
// @Produce json
// @Param body body paymentdto.MidtransNotification true "Midtrans notification"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /payments/midtrans/notification [post]
func (h *PaymentHandler) MidtransNotification(c *gin.Context) {
	var note paymentdto.MidtransNotification
	if err := c.ShouldBindJSON(&note); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid midtrans notification payload")
		return
	}

	if err := h.payments.HandleMidtransNotification(c.Request.Context(), note); err != nil {
		response.Fail(c, err)
		return
	}

	// Midtrans expects a 2xx acknowledgement body.
	c.JSON(http.StatusOK, gin.H{"success": true})
}
