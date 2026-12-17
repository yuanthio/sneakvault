package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/modules/member/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/member/service"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// AuthHandler exposes member authentication HTTP endpoints.
type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// Register godoc
// @Summary Register a new member
// @Tags auth
// @Accept json
// @Produce json
// @Param body body dto.RegisterRequest true "Registration payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid registration payload")
		return
	}

	tokens, err := h.auth.Register(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, tokens)
}

// Login godoc
// @Summary Login member
// @Tags auth
// @Accept json
// @Produce json
// @Param body body dto.LoginRequest true "Login payload"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 429 {object} map[string]interface{}
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid login payload")
		return
	}

	tokens, err := h.auth.Login(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, tokens)
}

// Logout godoc
// @Summary Logout member and blacklist tokens
// @Tags auth
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.LogoutRequest false "Optional refresh token to revoke"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest
	_ = c.ShouldBindJSON(&req)

	accessToken := middleware.BearerToken(c)
	if err := h.auth.Logout(c.Request.Context(), accessToken, req.RefreshToken); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.MessageResponse{Message: "logged out"})
}
