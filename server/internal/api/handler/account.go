package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/usermodel"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AccountHandler struct {
	accounts *auth.Service
	models   *usermodel.Store
}

func NewAccountHandler(accounts *auth.Service, models *usermodel.Store) *AccountHandler {
	return &AccountHandler{accounts: accounts, models: models}
}

// IssueInvite godoc
// @Summary Generate a single-use invite valid for 15 minutes
// @Tags admin
// @Security BearerAuth
// @Success 201 {object} apidoc.IssuedInviteResponse
// @Failure 403 {object} apidoc.ErrorResponse
// @Failure 429 {object} apidoc.ErrorResponse
// @Router /admin/invites [post]
func (h *AccountHandler) IssueInvite(c *gin.Context) {
	ctx := c.Request.Context()
	invite, err := h.accounts.IssueInvite(ctx, usermodel.UserID(ctx))
	if err != nil {
		writeModerationError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	writeSuccess(c, http.StatusCreated, invite)
}

// ModelSettings godoc
// @Summary Read this account's model settings and site owner status
// @Tags account
// @Security BearerAuth
// @Success 200 {object} apidoc.ModelSettingsResponse
// @Router /account/model [get]
func (h *AccountHandler) ModelSettings(c *gin.Context) {
	ctx := c.Request.Context()
	id := usermodel.UserID(ctx)
	settings, err := h.models.Settings(ctx, id)
	if err != nil {
		writeCodeError(c, constants.CodeInternalServerError)
		return
	}
	owner, err := h.accounts.IsOwner(ctx, id)
	if err != nil {
		writeCodeError(c, constants.CodeInternalServerError)
		return
	}
	c.Header("Cache-Control", "no-store")
	writeSuccess(c, http.StatusOK, gin.H{"model": settings.Model, "base_url": settings.BaseURL, "has_api_key": settings.HasAPIKey, "is_owner": owner})
}

// SaveModel godoc
// @Summary Save this account's model settings
// @Tags account
// @Security BearerAuth
// @Param settings body usermodel.Input true "Model settings"
// @Success 200 {object} apidoc.ModelSettingsResponse
// @Router /account/model [put]
func (h *AccountHandler) SaveModel(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
	var input usermodel.Input
	if err := c.ShouldBindJSON(&input); err != nil {
		writeCodeError(c, constants.CodeInvalidRequestParameter)
		return
	}
	ctx := c.Request.Context()
	settings, err := h.models.Save(ctx, usermodel.UserID(ctx), input)
	switch {
	case errors.Is(err, usermodel.ErrInvalidSettings), errors.Is(err, usermodel.ErrKeyRequired):
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
	case err != nil:
		writeCodeError(c, constants.CodeInternalServerError)
	default:
		c.Header("Cache-Control", "no-store")
		writeSuccess(c, http.StatusOK, settings)
	}
}

// DeleteModel godoc
// @Summary Remove this account's model configuration
// @Tags account
// @Security BearerAuth
// @Success 200 {object} apidoc.EmptyResponse
// @Router /account/model [delete]
func (h *AccountHandler) DeleteModel(c *gin.Context) {
	ctx := c.Request.Context()
	if err := h.models.Delete(ctx, usermodel.UserID(ctx)); err != nil {
		writeCodeError(c, constants.CodeInternalServerError)
		return
	}
	writeSuccess(c, http.StatusOK, nil)
}

// TestModel godoc
// @Summary Test the current account's saved model
// @Tags account
// @Security BearerAuth
// @Success 200 {object} apidoc.EmptyResponse
// @Router /account/model/test [post]
func (h *AccountHandler) TestModel(c *gin.Context) {
	err := agent.TestUserModel(c.Request.Context(), h.models)
	if errors.Is(err, usermodel.ErrNotConfigured) {
		writeCodeErrorMessage(c, constants.CodeBusinessError, usermodel.ErrNotConfigured.Error())
		return
	}
	if err != nil {
		writeCodeErrorMessage(c, constants.CodeThirdPartyServiceError, "连接失败，请检查模型名称、Base URL 和 API Key")
		return
	}
	writeSuccess(c, http.StatusOK, nil)
}

// Users godoc
// @Summary List accounts and usage counters as site owner
// @Tags admin
// @Security BearerAuth
// @Param page query int false "Page number, 50 accounts per page"
// @Success 200 {object} apidoc.AccountPageResponse
// @Router /admin/users [get]
func (h *AccountHandler) Users(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 || page > 1000000 {
		writeCodeError(c, constants.CodeInvalidRequestParameter)
		return
	}
	ctx := c.Request.Context()
	result, err := h.accounts.Accounts(ctx, usermodel.UserID(ctx), page)
	if err != nil {
		writeModerationError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	writeSuccess(c, http.StatusOK, result)
}

type ModerationRequest struct {
	Banned *bool `json:"banned" binding:"required"`
}

// Moderate godoc
// @Summary Ban or restore an existing account as site owner
// @Tags admin
// @Security BearerAuth
// @Param id path int true "Account ID"
// @Param moderation body ModerationRequest true "New ban state"
// @Success 200 {object} apidoc.EmptyResponse
// @Router /admin/users/{id} [patch]
func (h *AccountHandler) Moderate(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024)
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	var input ModerationRequest
	if err != nil || id == 0 || c.ShouldBindJSON(&input) != nil || input.Banned == nil {
		writeCodeError(c, constants.CodeInvalidRequestParameter)
		return
	}
	ctx := c.Request.Context()
	if err := h.accounts.SetBanned(ctx, usermodel.UserID(ctx), uint(id), *input.Banned); err != nil {
		writeModerationError(c, err)
		return
	}
	writeSuccess(c, http.StatusOK, nil)
}

func writeModerationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, auth.ErrOwnerRequired):
		writeCodeError(c, constants.CodePermissionDenied)
	case errors.Is(err, auth.ErrOwnerProtected):
		writeCodeErrorMessage(c, constants.CodeBusinessError, "不能封禁站主账号")
	case errors.Is(err, gorm.ErrRecordNotFound):
		writeCodeError(c, constants.CodeResourceNotFound)
	default:
		writeCodeError(c, constants.CodeInternalServerError)
	}
}
