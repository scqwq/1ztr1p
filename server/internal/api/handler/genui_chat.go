package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	agentmemory "github.com/aimmetal-tech/1ztrip/server/internal/agent/memory"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/aimmetal-tech/1ztrip/server/internal/usermodel"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GenuiChatHandler struct {
	genuiService *agent.GenuiChatService
	now          func() time.Time
	id           func() string
	timeout      time.Duration
	heartbeat    time.Duration
	streamLimit  chan struct{}
}

func NewGenuiChatHandler(genuiService *agent.GenuiChatService) *GenuiChatHandler {
	return &GenuiChatHandler{
		genuiService: genuiService,
		now:          time.Now,
		id: func() string {
			return fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano())
		},
		timeout:     120 * time.Second,
		heartbeat:   15 * time.Second,
		streamLimit: make(chan struct{}, 32),
	}
}

func (h *GenuiChatHandler) CreateCompletion(c *gin.Context) {
	var req model.GenuiChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeCodeError(c, constants.CodeInvalidJSONBody)
		return
	}
	if name := usermodel.ModelName(c.Request.Context()); name != "" {
		req.Model = name
	}
	if req.ConversationID != nil {
		if _, err := uuid.Parse(*req.ConversationID); err != nil {
			writeCodeErrorMessage(c, constants.CodeInvalidUUID, err.Error())
			return
		}
	}
	if req.SystemPrompt == "" {
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, "system_prompt is required")
		return
	}

	messages, err := convertMessages(req.Messages)
	if err != nil {
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
		return
	}

	userID, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
	defer cancel()
	ctx = agentmemory.WithChatRequestMeta(ctx, agentmemory.ChatRequestMeta{
		UserID:         userID,
		ConversationID: req.ConversationID,
	})

	preparedMessages, session, err := h.genuiService.Prepare(ctx, messages)
	if err != nil {
		writeGenuiServiceError(c, err)
		return
	}
	if session != nil {
		ctx = agentmemory.WithSession(ctx, session)
	}

	if !h.acquireStreamSlot() {
		writeCodeError(c, constants.CodeTooManyRequests)
		return
	}
	defer h.releaseStreamSlot()

	stream := h.genuiService.StreamGenui(ctx, req.SystemPrompt, preparedMessages, req.UseTools)

	id := h.id()
	created := h.now().Unix()
	responseModelName := responseModel(req.Model)
	finishReason := "stop"

	var convID *string
	if session != nil {
		sid := session.ID.String()
		convID = &sid
		c.Header("X-Conversation-Id", sid)
	}
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	if err := writeSSE(c, model.ChatCompletionChunk{
		ID:             id,
		Object:         "chat.completion.chunk",
		Created:        created,
		Model:          responseModelName,
		ConversationID: convID,
		Choices: []model.ChatCompletionChunkChoice{
			{Index: 0, Delta: model.ChatCompletionChunkDelta{Role: "assistant"}},
		},
	}); err != nil {
		return
	}

	ticker := time.NewTicker(h.heartbeat)
	defer ticker.Stop()

	chunks := stream.Chunks
	errs := stream.Errors
	for chunks != nil || errs != nil {
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				_ = writeStreamError(c, constants.CodeLLMServiceTimeout, "")
			}
			return
		case <-ticker.C:
			if err := writeSSEComment(c, "ping"); err != nil {
				return
			}
		case chunk, ok := <-chunks:
			if !ok {
				chunks = nil
				continue
			}
			if err := writeGenuiChunk(c, id, created, responseModelName, chunk); err != nil {
				return
			}
		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			if err != nil {
				_ = writeStreamServiceError(c, err)
				return
			}
		}
	}

	if err := writeSSE(c, model.ChatCompletionChunk{
		ID:      id,
		Object:  "chat.completion.chunk",
		Created: created,
		Model:   responseModelName,
		Choices: []model.ChatCompletionChunkChoice{
			{Index: 0, Delta: model.ChatCompletionChunkDelta{}, FinishReason: &finishReason},
		},
	}); err != nil {
		return
	}
	_ = writeSSEDone(c)
}

func writeGenuiChunk(c *gin.Context, id string, created int64, modelName string, chunk agent.ChatChunk) error {
	delta := model.ChatCompletionChunkDelta{}
	switch chunk.Type {
	case agent.ChunkTypeText:
		delta.Content = chunk.Content
	case agent.ChunkTypeTool:
		delta.ToolCalls = []model.ToolCallChunk{
			{
				Index: 0,
				ID:    fmt.Sprintf("call_%d", time.Now().UnixNano()),
				Type:  "function",
				Function: model.FunctionCallChunk{
					Name:      chunk.ToolName,
					Arguments: chunk.Content,
				},
			},
		}
	}
	return writeSSE(c, model.ChatCompletionChunk{
		ID:      id,
		Object:  "chat.completion.chunk",
		Created: created,
		Model:   modelName,
		Choices: []model.ChatCompletionChunkChoice{
			{Index: 0, Delta: delta},
		},
	})
}

func writeGenuiServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, agentmemory.ErrConversationNotFound):
		writeCodeError(c, constants.CodeConversationNotFound)
	case errors.Is(err, agentmemory.ErrConversationAccessDenied):
		writeCodeError(c, constants.CodeConversationAccessDenied)
	default:
		writeCodeError(c, constants.CodeLLMServiceError)
	}
}

func (h *GenuiChatHandler) acquireStreamSlot() bool {
	if h.streamLimit == nil {
		return true
	}
	select {
	case h.streamLimit <- struct{}{}:
		return true
	default:
		return false
	}
}

func (h *GenuiChatHandler) releaseStreamSlot() {
	if h.streamLimit == nil {
		return
	}
	select {
	case <-h.streamLimit:
	default:
	}
}
