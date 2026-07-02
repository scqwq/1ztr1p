package handler

import (
	"errors"
	"net/http"

	"github.com/aimmetal-tech/1ztrip/server/internal/asyncjob"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AsyncHandler struct {
	parser  *ChatHandler
	manager *asyncjob.Manager
}

func NewAsyncHandler(parser *ChatHandler, manager *asyncjob.Manager) *AsyncHandler {
	return &AsyncHandler{
		parser:  parser,
		manager: manager,
	}
}

func (h *AsyncHandler) CreateChatCompletion(c *gin.Context) {
	req, messages, err := h.parser.parseCompletionRequest(c)
	if err != nil {
		writeCompletionRequestError(c, err)
		return
	}

	userID, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}

	snapshot := h.manager.Submit(userID, req.ConversationID, messages)
	writeSuccess(c, http.StatusAccepted, snapshot)
}

func (h *AsyncHandler) Get(c *gin.Context) {
	asyncID := c.Param("async_id")
	if asyncID == "" {
		asyncID = c.Query("id")
	}
	if asyncID == "" {
		writeCodeError(c, constants.CodeMissingRequiredParameter)
		return
	}
	if _, err := uuid.Parse(asyncID); err != nil {
		writeCodeErrorMessage(c, constants.CodeInvalidUUID, "invalid async_id")
		return
	}

	userID, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}

	snapshot, ok, err := h.manager.GetForUser(c.Request.Context(), asyncID, userID)
	if err != nil {
		if errors.Is(err, asyncjob.ErrTaskNotFound) {
			writeCodeError(c, constants.CodePermissionDenied)
			return
		}
		writeCodeErrorMessage(c, constants.CodeInternalServerError, err.Error())
		return
	}
	if !ok {
		writeCodeError(c, constants.CodeResourceNotFound)
		return
	}

	writeSuccess(c, http.StatusOK, snapshot)
}

func (h *AsyncHandler) List(c *gin.Context) {
	userID, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}
	pg := parsePagination(c)
	result, err := h.manager.ListForUser(c.Request.Context(), userID, pg.offset(), pg.PageSize)
	if err != nil {
		writeCodeErrorMessage(c, constants.CodeInternalServerError, err.Error())
		return
	}
	writeSuccess(c, http.StatusOK, gin.H{
		"tasks":      result.Tasks,
		"pagination": newPaginationMeta(pg.Page, pg.PageSize, result.Total),
	})
}

func (h *AsyncHandler) Delete(c *gin.Context) {
	asyncID := c.Param("async_id")
	if asyncID == "" {
		writeCodeError(c, constants.CodeMissingRequiredParameter)
		return
	}
	if _, err := uuid.Parse(asyncID); err != nil {
		writeCodeErrorMessage(c, constants.CodeInvalidUUID, "invalid async_id")
		return
	}
	userID, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}
	deleted, err := h.manager.DeleteForUser(c.Request.Context(), asyncID, userID)
	if err != nil {
		writeCodeErrorMessage(c, constants.CodeInternalServerError, err.Error())
		return
	}
	if !deleted {
		writeCodeError(c, constants.CodeResourceNotFound)
		return
	}
	writeSuccess(c, http.StatusOK, gin.H{"async_id": asyncID})
}
