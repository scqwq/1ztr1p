package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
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
	if !allowWebSessionWrite(c) {
		return
	}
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

	h.writeLogin(c, http.StatusCreated, resp)
}

// Login handles POST /auth/login requests.
func (h *AuthHandler) Login(c *gin.Context) {
	if !allowWebSessionWrite(c) {
		return
	}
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

	h.writeLogin(c, http.StatusOK, resp)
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
	if !allowWebSessionWrite(c) {
		return
	}
	if c.GetHeader(middleware.WebSessionHeader) == "cookie" {
		writeWebCookie(c, "", -1)
	}
	writeSuccess(c, http.StatusOK, gin.H{"message": "logged out"})
}

func (h *AuthHandler) Session(c *gin.Context) {
	id, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}
	c.Header("Cache-Control", "no-store")
	writeSuccess(c, http.StatusOK, model.AuthUserInfo{ID: id, Username: c.GetString(middleware.ContextUsernameKey)})
}

func allowWebSessionWrite(c *gin.Context) bool {
	if c.GetHeader(middleware.WebSessionHeader) != "cookie" {
		return true
	}
	if middleware.SameWebOrigin(c) {
		return true
	}
	writeCodeError(c, constants.CodePermissionDenied)
	return false
}

func (h *AuthHandler) writeLogin(c *gin.Context, status int, resp model.AuthResponse) {
	c.Header("Cache-Control", "no-store")
	if c.GetHeader(middleware.WebSessionHeader) != "cookie" {
		writeSuccess(c, status, resp)
		return
	}
	claims, err := h.authService.ValidateToken(resp.Token)
	if err != nil {
		writeCodeError(c, constants.CodeInternalServerError)
		return
	}
	writeWebCookie(c, resp.Token, max(1, int(time.Until(time.Unix(claims.ExpiresAt, 0)).Seconds())))
	writeSuccess(c, status, gin.H{"user": resp.User})
}

func writeWebCookie(c *gin.Context, token string, maxAge int) {
	secure := !middleware.IsLoopbackWebHost(c.Request.Host) || c.Request.TLS != nil
	http.SetCookie(c.Writer, &http.Cookie{
		Name: middleware.WebSessionCookie, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}
func (h *AuthHandler) writeAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, auth.ErrBanned):
		writeCodeErrorMessage(c, constants.CodePermissionDenied, "此账号已被封禁")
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
