package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	agentmemory "github.com/aimmetal-tech/1ztrip/server/internal/agent/memory"
	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ChatHandler struct {
	chatService agent.ChatService // api层依赖的agent内部chat服务
	now         func() time.Time
	id          func() string
	timeout     time.Duration
	heartbeat   time.Duration
	streamLimit chan struct{}
}

// NewChatHandler 创建ChatHandler实例
func NewChatHandler(chatService agent.ChatService) *ChatHandler {
	return &ChatHandler{
		chatService: chatService,
		now:         time.Now,
		id: func() string {
			return fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano())
		},
		timeout:     120 * time.Second,
		heartbeat:   15 * time.Second,
		streamLimit: make(chan struct{}, 32),
	}
}

// CreateCompletion 处理/v1/chat/completions接口的请求
//
// 支持普通和流式
func (h *ChatHandler) CreateCompletion(c *gin.Context) {
	req, messages, err := h.parseCompletionRequest(c)
	if err != nil {
		writeCompletionRequestError(c, err)
		return
	}

	userID, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}
	// 如果请求中stream为true，使用流式接口
	if req.Stream {
		h.streamCompletion(c, req, messages, userID)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
	defer cancel()

	// 将用户ID和对话id存到ctx
	ctx = agentmemory.WithChatRequestMeta(ctx, agentmemory.ChatRequestMeta{
		UserID:         userID,
		ConversationID: req.ConversationID,
	})

	// 预调用 Prepare 获取 session（含新创建的 conversation_id）
	_, session, err := h.chatService.Prepare(ctx, messages)
	if err != nil {
		logCompletionDebugError("prepare_completion_failed", err, req.ConversationID, req.Stream)
		writeCompletionServiceError(c, err)
		return
	}
	// 将 session 存入 ctx，Chat 内部 prepareMessages 会复用
	if session != nil {
		ctx = agentmemory.WithSession(ctx, session)
	}

	result, err := h.chatService.Chat(ctx, messages)
	if err != nil {
		logCompletionDebugError("chat_completion_failed", err, req.ConversationID, req.Stream)
		writeCompletionServiceError(c, err)
		return
	}

	var convID *string
	if session != nil {
		id := session.ID.String()
		convID = &id
	}

	c.JSON(http.StatusOK, model.ChatCompletionResponse{
		ID:             h.id(),
		Object:         "chat.completion",
		Created:        h.now().Unix(),
		Model:          responseModel(req.Model),
		ConversationID: convID,
		Choices: []model.ChatCompletionChoice{
			{
				Index: 0,
				Message: model.ChatCompletionMessage{
					Role:      "assistant",
					Content:   result.Content,
					ToolCalls: genUIToolCallChunks(result.GenUIChunks),
				},
				FinishReason: "stop",
			},
		},
		Usage: model.ChatCompletionUsage{},
	})
}

// 解析请求体
//
// 分为普通JSON和Multipart两种格式
func (h *ChatHandler) parseCompletionRequest(c *gin.Context) (model.ChatRequest, []*schema.Message, error) {
	if isMultipart(c.GetHeader("Content-Type")) {
		return parseMultipartCompletionRequest(c)
	}

	var req model.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return model.ChatRequest{}, nil, errors.New("invalid JSON body")
	}
	if req.ConversationID != nil {
		if _, err := uuid.Parse(*req.ConversationID); err != nil {
			return model.ChatRequest{}, nil, errors.New("invalid conversation_id")
		}
	}

	messages, err := convertMessages(req.Messages)
	if err != nil {
		return model.ChatRequest{}, nil, err
	}
	return req, messages, nil
}

// 调用agent层的chatService.Stream方法
//
// 将用户请求传入agent层并获得响应输出
func (h *ChatHandler) streamCompletion(c *gin.Context, req model.ChatRequest, messages []*schema.Message, userID uint) {
	if !h.acquireStreamSlot() {
		writeCodeError(c, constants.CodeTooManyRequests)
		return
	}
	defer h.releaseStreamSlot()

	//check timeout
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
	defer cancel()
	ctx = agentmemory.WithChatRequestMeta(ctx, agentmemory.ChatRequestMeta{
		UserID:         userID,
		ConversationID: req.ConversationID,
	})

	// 预调用 Prepare 获取 session（含新创建的 conversation_id）
	_, session, err := h.chatService.Prepare(ctx, messages)
	if err != nil {
		logCompletionDebugError("prepare_stream_completion_failed", err, req.ConversationID, req.Stream)
		writeCompletionServiceError(c, err)
		return
	}
	// 将 session 存入 ctx，Stream 内部 prepareMessages 会复用
	if session != nil {
		ctx = agentmemory.WithSession(ctx, session)
	}

	//stream response
	stream := h.chatService.Stream(ctx, messages)
	id := h.id()
	created := h.now().Unix()
	responseModelName := responseModel(req.Model)
	finishReason := "stop"

	// 提取 conversation_id 用于第一个 SSE 事件
	var convID *string
	if session != nil {
		id := session.ID.String()
		convID = &id
	}
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	if convID != nil {
		c.Header("X-Conversation-Id", *convID)
	}
	c.Status(http.StatusOK)

	// 第一个事件：携带 role 和 conversation_id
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
			if err := writeCompletionAgentChunk(c, id, created, responseModelName, chunk); err != nil {
				return
			}
		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			if err != nil {
				logCompletionDebugError("stream_completion_failed", err, req.ConversationID, req.Stream)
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

func writeCompletionRequestError(c *gin.Context, err error) {
	if err.Error() == "invalid JSON body" {
		writeCodeError(c, constants.CodeInvalidJSONBody)
		return
	}
	if err.Error() == "invalid conversation_id" {
		writeCodeErrorMessage(c, constants.CodeInvalidUUID, err.Error())
		return
	}
	writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
}

func writeCompletionServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, agentmemory.ErrConversationNotFound):
		writeCodeError(c, constants.CodeConversationNotFound)
	case errors.Is(err, agentmemory.ErrConversationAccessDenied):
		writeCodeError(c, constants.CodeConversationAccessDenied)
	default:
		writeCodeError(c, constants.CodeLLMServiceError)
	}
}

func writeStreamServiceError(c *gin.Context, err error) error {
	switch {
	case errors.Is(err, agentmemory.ErrConversationNotFound):
		return writeStreamError(c, constants.CodeConversationNotFound, "")
	case errors.Is(err, agentmemory.ErrConversationAccessDenied):
		return writeStreamError(c, constants.CodeConversationAccessDenied, "")
	default:
		return writeStreamError(c, constants.CodeLLMServiceError, "")
	}
}

func parseAuthenticatedUserID(c *gin.Context) (uint, error) {
	raw, ok := c.Get(middleware.ContextUserIDKey)
	if !ok {
		return 0, errors.New("user id missing in context")
	}

	value, ok := raw.(string)
	if !ok || value == "" {
		return 0, errors.New("user id is invalid")
	}

	userID, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(userID), nil
}

func (h *ChatHandler) acquireStreamSlot() bool {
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

func (h *ChatHandler) releaseStreamSlot() {
	if h.streamLimit == nil {
		return
	}
	select {
	case <-h.streamLimit:
	default:
	}
}

func writeCompletionChunk(c *gin.Context, id string, created int64, modelName string, content string) error {
	return writeSSE(c, model.ChatCompletionChunk{
		ID:      id,
		Object:  "chat.completion.chunk",
		Created: created,
		Model:   modelName,
		Choices: []model.ChatCompletionChunkChoice{
			{Index: 0, Delta: model.ChatCompletionChunkDelta{Content: content}},
		},
	})
}

func writeCompletionAgentChunk(c *gin.Context, id string, created int64, modelName string, chunk agent.ChatChunk) error {
	if chunk.Type == agent.ChunkTypeGenUI {
		return writeSSE(c, model.ChatCompletionChunk{
			ID:      id,
			Object:  "chat.completion.chunk",
			Created: created,
			Model:   modelName,
			Choices: []model.ChatCompletionChunkChoice{
				{Index: 0, Delta: model.ChatCompletionChunkDelta{
					ToolCalls: genUIToolCallChunks([]agent.ChatChunk{chunk}),
				}},
			},
		})
	}
	return writeCompletionChunk(c, id, created, modelName, chunk.Content)
}

func genUIToolCallChunks(chunks []agent.ChatChunk) []model.ToolCallChunk {
	if len(chunks) == 0 {
		return nil
	}
	out := make([]model.ToolCallChunk, 0, len(chunks))
	for _, chunk := range chunks {
		if chunk.Type != agent.ChunkTypeGenUI {
			continue
		}
		out = append(out, model.ToolCallChunk{
			Index: len(out),
			ID:    fmt.Sprintf("call_genui_%d", len(out)),
			Type:  "function",
			Function: model.FunctionCallChunk{
				Name:      chunk.ToolName,
				Arguments: chunk.Content,
			},
		})
	}
	return out
}

func writeStreamError(c *gin.Context, code constants.ErrCode, message string) error {
	return writeSSE(c, apiresponse.SSEErrorBody(code, message))
}

// TEMP DEBUG: remove after chat error diagnosis is complete.
func logCompletionDebugError(event string, err error, conversationID *string, stream bool) {
	if err == nil {
		return
	}
	attrs := []slog.Attr{
		slog.Any("error", err),
		slog.Bool("stream", stream),
	}
	if conversationID != nil {
		attrs = append(attrs, slog.String("conversation_id", *conversationID))
	}
	slog.LogAttrs(context.Background(), slog.LevelError, event, attrs...)
}
