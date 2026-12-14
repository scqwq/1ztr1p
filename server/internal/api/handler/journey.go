package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type JourneyHandler struct {
	planner *journey.Planner
	store   *journey.Store
}

func NewJourneyHandler(planner *journey.Planner, store *journey.Store) *JourneyHandler {
	return &JourneyHandler{planner: planner, store: store}
}

func (h *JourneyHandler) Cities(c *gin.Context) {
	c.Header("Cache-Control", "public, max-age=3600")
	writeSuccess(c, http.StatusOK, journey.Cities())
}

func (h *JourneyHandler) Search(c *gin.Context) {
	owner, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}
	var req journey.Request
	if err := c.ShouldBindJSON(&req); err != nil {
		writeCodeError(c, constants.CodeInvalidJSONBody)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), journey.SearchTimeout)
	defer cancel()
	result, err := h.planner.Search(ctx, req)
	if err != nil {
		var invalid journey.ValidationError
		if errors.As(err, &invalid) {
			writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, invalid.Error())
		} else {
			writeCodeErrorMessage(c, constants.CodeThirdPartyServiceError, "票源暂不可用，请重试")
		}
		return
	}
	h.planner.Publish(owner, &result)
	writeSuccess(c, http.StatusOK, result)
}

func (h *JourneyHandler) Page(c *gin.Context) {
	owner, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}
	var req journey.PageRequest
	if c.ShouldBindJSON(&req) != nil {
		writeCodeError(c, constants.CodeInvalidRequestParameter)
		return
	}
	page, err := h.planner.Page(owner, req)
	if err != nil {
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
		return
	}
	writeSuccess(c, http.StatusOK, page)
}

func (h *JourneyHandler) Save(c *gin.Context) {
	owner, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}
	var req journey.Request
	if err := c.ShouldBindJSON(&req); err != nil {
		writeCodeError(c, constants.CodeInvalidJSONBody)
		return
	}
	id := uuid.Nil
	status := http.StatusCreated
	if c.Request.Method == http.MethodPut {
		id, err = uuid.Parse(c.Param("id"))
		if err != nil || id == uuid.Nil {
			writeCodeError(c, constants.CodeInvalidUUID)
			return
		}
		status = http.StatusOK
	}
	saved, err := h.store.Save(c.Request.Context(), owner, id, req)
	var invalid journey.ValidationError
	switch {
	case errors.As(err, &invalid):
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, invalid.Error())
	case errors.Is(err, gorm.ErrRecordNotFound):
		writeCodeError(c, constants.CodeResourceNotFound)
	case err != nil:
		writeCodeError(c, constants.CodeInternalServerError)
	default:
		writeSuccess(c, status, saved)
	}
}

func (h *JourneyHandler) List(c *gin.Context) {
	owner, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}
	page := parsePagination(c)
	items, total, err := h.store.List(c.Request.Context(), owner, page.offset(), page.PageSize)
	if err != nil {
		writeCodeError(c, constants.CodeInternalServerError)
		return
	}
	writeSuccess(c, http.StatusOK, gin.H{
		"journeys": items, "pagination": newPaginationMeta(page.Page, page.PageSize, total),
	})
}
