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

type ConversationHandler struct {
	chatService agent.ChatService
	db          *gorm.DB
}

func NewConversationHandler(chatService agent.ChatService, db *gorm.DB) *ConversationHandler {
	return &ConversationHandler{chatService: chatService, db: db}
}

// 当Conversations_id为空返回用户对应的会话表
// ListConversations returns all conversations for the current user.
func (h *ConversationHandler) ListConversations() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract user ID from context
		raw, ok := c.Get(middleware.ContextUserIDKey)
		if !ok {
			apiresponse.Abort(c, constants.CodeUnauthorized)
			return
		}
		uidStr, ok := raw.(string)
		if !ok || uidStr == "" {
			apiresponse.Abort(c, constants.CodeUnauthorized)
			return
		}
		parsed, err := strconv.ParseUint(uidStr, 10, 64)
		if err != nil {
			apiresponse.Abort(c, constants.CodeUnauthorized)
			return
		}
		userID := uint(parsed)

		var conversations []model.Conversation
		if err := h.db.Where("user_id = ?", userID).Order("updated_at DESC").Find(&conversations).Error; err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInternalServerError, err.Error())
			return
		}
		apiresponse.Success(c, http.StatusOK, gin.H{"conversations": conversations})
	}
}

// 当conversation_id不为空时返回对应会话的消息记录
// FindHistory returns conversation messages by conversation_id.
func (h *ConversationHandler) FindHistory() gin.HandlerFunc {
	return func(c *gin.Context) {
		convIDStr := c.Param("conversation_id")

		// Validate conversation_id format
		if _, err := uuid.Parse(convIDStr); err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInvalidUUID, err.Error())
			return
		}

		// Extract user ID from context
		raw, ok := c.Get(middleware.ContextUserIDKey)
		if !ok {
			apiresponse.Abort(c, constants.CodeUnauthorized)
			return
		}
		uidStr, ok := raw.(string)
		if !ok || uidStr == "" {
			apiresponse.Abort(c, constants.CodeUnauthorized)
			return
		}
		parsed, err := strconv.ParseUint(uidStr, 10, 64)
		if err != nil {
			apiresponse.Abort(c, constants.CodeUnauthorized)
			return
		}
		userID := uint(parsed)

		// Try to access conversation memory through concrete implementation.
		eino, ok := h.chatService.(*agent.EinoChatService)
		if !ok || eino == nil || eino.Conversation() == nil {
			apiresponse.Success(c, http.StatusOK, gin.H{"conversation_id": convIDStr, "messages": []any{}})
			return
		}

		// Build a context that tells Prepare which conversation to load.
		ctx := agentmemory.WithChatRequestMeta(c.Request.Context(), agentmemory.ChatRequestMeta{UserID: userID, ConversationID: &convIDStr})

		// Call Prepare with empty current messages to get the session and avoid creating extra messages.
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

		msgs, err := session.GetMessages()
		if err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInternalServerError, err.Error())
			return
		}

		// msgs are []*agentmemory.LocalMessage which already have JSON tags matching desired output
		apiresponse.Success(c, http.StatusOK, gin.H{"conversation_id": session.ID.String(), "messages": msgs})
	}
}
