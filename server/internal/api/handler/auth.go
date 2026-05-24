package handler

import (
	"errors"
	"net/http"

	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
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
		writeError(c, http.StatusBadRequest, "invalid_request_error", "invalid JSON body")
		return
	}

	resp, err := h.authService.Register(req.Username, req.Password)
	if err != nil {
		h.writeAuthError(c, err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// Login handles POST /auth/login requests.
func (h *AuthHandler) Login(c *gin.Context) {
	var req model.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request_error", "invalid JSON body")
		return
	}

	resp, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		h.writeAuthError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) writeAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidRequest):
		writeError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
	case errors.Is(err, auth.ErrDuplicateUsername):
		writeError(c, http.StatusConflict, "conflict_error", err.Error())
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeError(c, http.StatusUnauthorized, "authentication_error", err.Error())
	default:
		writeError(c, http.StatusInternalServerError, "internal_error", "authentication failed")
	}
}
