package handler

import (
	"errors"
	"net/http"

	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *auth.Service
}

// NewAuthHandler creates the HTTP handler for username-based authentication.
func NewAuthHandler(authService *auth.Service) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register handles POST /auth/register requests.
func (h *AuthHandler) Register(c *gin.Context) {
	var req model.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeCodeError(c, constants.CodeInvalidJSONBody)
		return
	}

	resp, err := h.authService.Register(req.Username, req.Password)
	if err != nil {
		h.writeAuthError(c, err)
		return
	}

	writeSuccess(c, http.StatusCreated, resp)
}

// Login handles POST /auth/login requests.
func (h *AuthHandler) Login(c *gin.Context) {
	var req model.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeCodeError(c, constants.CodeInvalidJSONBody)
		return
	}
	resp, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		h.writeAuthError(c, err)
		return
	}

	writeSuccess(c, http.StatusOK, resp)
}

// Refresh handles POST /auth/refresh requests.
func (h *AuthHandler) Refresh(c *gin.Context) {
	header := c.GetHeader("Authorization")
	if header == "" || len(header) < 8 || header[:7] != "Bearer " {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}
	token := header[7:]

	resp, err := h.authService.RefreshToken(token)
	if err != nil {
		writeCodeError(c, constants.CodeInvalidToken)
		return
	}

	writeSuccess(c, http.StatusOK, resp)
}

// Logout handles POST /auth/logout requests.
func (h *AuthHandler) Logout(c *gin.Context) {
	writeSuccess(c, http.StatusOK, gin.H{"message": "logged out"})
}

func (h *AuthHandler) writeAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidRequest):
		writeCodeError(c, constants.CodeMissingRequiredParameter)
	case errors.Is(err, auth.ErrDuplicateUsername):
		writeCodeErrorMessage(c, constants.CodeBusinessError, err.Error())
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeCodeError(c, constants.CodeInvalidUsernameOrPassword)
	default:
		writeCodeError(c, constants.CodeInternalServerError)
	}
}
