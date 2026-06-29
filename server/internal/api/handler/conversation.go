package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	agentmemory "github.com/aimmetal-tech/1ztrip/server/internal/agent/memory"
	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

type paginationParams struct {
	Page     int
	PageSize int
}

type paginationMeta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

func parsePagination(c *gin.Context) paginationParams {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", strconv.Itoa(defaultPageSize)))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	return paginationParams{Page: page, PageSize: pageSize}
}

func (p paginationParams) offset() int {
	return (p.Page - 1) * p.PageSize
}

func newPaginationMeta(page, pageSize int, total int64) paginationMeta {
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}
	return paginationMeta{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}
}

type ConversationHandler struct {
	chatService agent.ChatService
	db          *gorm.DB
}

func NewConversationHandler(chatService agent.ChatService, db *gorm.DB) *ConversationHandler {
	return &ConversationHandler{chatService: chatService, db: db}
}

// ListConversations returns paginated conversations for the current user.
func (h *ConversationHandler) ListConversations() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := parseUserID(c)
		if err != nil {
			apiresponse.Abort(c, constants.CodeUnauthorized)
			return
		}

		pg := parsePagination(c)

		var total int64
		if err := h.db.Model(&model.Conversation{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInternalServerError, err.Error())
			return
		}

		var conversations []model.Conversation
		if err := h.db.Where("user_id = ?", userID).
			Order("updated_at DESC").
			Offset(pg.offset()).
			Limit(pg.PageSize).
			Find(&conversations).Error; err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInternalServerError, err.Error())
			return
		}

		apiresponse.Success(c, http.StatusOK, gin.H{
			"conversations": conversations,
			"pagination":    newPaginationMeta(pg.Page, pg.PageSize, total),
		})
	}
}

// FindHistory returns paginated conversation messages by conversation_id.
func (h *ConversationHandler) FindHistory() gin.HandlerFunc {
	return func(c *gin.Context) {
		convIDStr := c.Param("conversation_id")

		if _, err := uuid.Parse(convIDStr); err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInvalidUUID, err.Error())
			return
		}

		userID, err := parseUserID(c)
		if err != nil {
			apiresponse.Abort(c, constants.CodeUnauthorized)
			return
		}

		eino, ok := h.chatService.(*agent.EinoChatService)
		if !ok || eino == nil || eino.Conversation() == nil {
			apiresponse.Success(c, http.StatusOK, gin.H{"conversation_id": convIDStr, "messages": []any{}})
			return
		}

		ctx := agentmemory.WithChatRequestMeta(c.Request.Context(), agentmemory.ChatRequestMeta{UserID: userID, ConversationID: &convIDStr})

		_, session, err := eino.Conversation().Prepare(ctx, []*schema.Message{})
		if err != nil {
			switch {
			case errors.Is(err, agentmemory.ErrConversationNotFound):
				apiresponse.ErrorWithMessage(c, constants.CodeConversationNotFound, "")
			case errors.Is(err, agentmemory.ErrConversationAccessDenied):
				apiresponse.ErrorWithMessage(c, constants.CodeConversationAccessDenied, "")
			default:
				apiresponse.ErrorWithMessage(c, constants.CodeInternalServerError, err.Error())
			}
			return
		}

		if session == nil {
			apiresponse.Success(c, http.StatusOK, gin.H{"conversation_id": convIDStr, "messages": []any{}})
			return
		}

		pg := parsePagination(c)

		msgs, total, err := session.GetMessagesPaginated(pg.offset(), pg.PageSize)
		if err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInternalServerError, err.Error())
			return
		}

		apiresponse.Success(c, http.StatusOK, gin.H{
			"conversation_id": session.ID.String(),
			"messages":        msgs,
			"pagination":      newPaginationMeta(pg.Page, pg.PageSize, total),
		})
	}
}

// DeleteConversation deletes a conversation by ID.
func (h *ConversationHandler) DeleteConversation() gin.HandlerFunc {
	return func(c *gin.Context) {
		convIDStr := c.Param("conversation_id")

		if _, err := uuid.Parse(convIDStr); err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInvalidUUID, err.Error())
			return
		}

		userID, err := parseUserID(c)
		if err != nil {
			apiresponse.Abort(c, constants.CodeUnauthorized)
			return
		}

		eino, ok := h.chatService.(*agent.EinoChatService)
		if !ok || eino == nil || eino.Conversation() == nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInternalServerError, "conversation service unavailable")
			return
		}

		convUUID := uuid.MustParse(convIDStr)
		if err := eino.Conversation().Store().DeleteConversation(convUUID, userID); err != nil {
			switch {
			case errors.Is(err, agentmemory.ErrConversationNotFound):
				apiresponse.ErrorWithMessage(c, constants.CodeConversationNotFound, "")
			case errors.Is(err, agentmemory.ErrConversationAccessDenied):
				apiresponse.ErrorWithMessage(c, constants.CodeConversationAccessDenied, "")
			default:
				apiresponse.ErrorWithMessage(c, constants.CodeInternalServerError, err.Error())
			}
			return
		}

		apiresponse.Success(c, http.StatusOK, gin.H{"conversation_id": convIDStr})
	}
}

type renameRequest struct {
	Title string `json:"title" binding:"required"`
}

// RenameConversation updates the title of a conversation.
func (h *ConversationHandler) RenameConversation() gin.HandlerFunc {
	return func(c *gin.Context) {
		convIDStr := c.Param("conversation_id")

		if _, err := uuid.Parse(convIDStr); err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInvalidUUID, err.Error())
			return
		}

		var req renameRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInvalidJSONBody, err.Error())
			return
		}

		if len(req.Title) > 255 {
			apiresponse.Error(c, constants.CodeConversationTitleTooLong)
			return
		}

		userID, err := parseUserID(c)
		if err != nil {
			apiresponse.Abort(c, constants.CodeUnauthorized)
			return
		}

		eino, ok := h.chatService.(*agent.EinoChatService)
		if !ok || eino == nil || eino.Conversation() == nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInternalServerError, "conversation service unavailable")
			return
		}

		ctx := agentmemory.WithChatRequestMeta(c.Request.Context(), agentmemory.ChatRequestMeta{UserID: userID, ConversationID: &convIDStr})
		_, session, err := eino.Conversation().Prepare(ctx, []*schema.Message{})
		if err != nil {
			switch {
			case errors.Is(err, agentmemory.ErrConversationNotFound):
				apiresponse.ErrorWithMessage(c, constants.CodeConversationNotFound, "")
			case errors.Is(err, agentmemory.ErrConversationAccessDenied):
				apiresponse.ErrorWithMessage(c, constants.CodeConversationAccessDenied, "")
			default:
				apiresponse.ErrorWithMessage(c, constants.CodeInternalServerError, err.Error())
			}
			return
		}

		if err := session.SetTitle(req.Title); err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInternalServerError, err.Error())
			return
		}

		apiresponse.Success(c, http.StatusOK, gin.H{
			"conversation_id": session.ID.String(),
			"title":           req.Title,
		})
	}
}

func parseUserID(c *gin.Context) (uint, error) {
	raw, ok := c.Get(middleware.ContextUserIDKey)
	if !ok {
		return 0, errors.New("user id missing")
	}
	uidStr, ok := raw.(string)
	if !ok || uidStr == "" {
		return 0, errors.New("user id invalid")
	}
	parsed, err := strconv.ParseUint(uidStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(parsed), nil
}
