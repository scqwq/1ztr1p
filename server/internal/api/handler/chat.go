package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	agentmemory "github.com/aimmetal-tech/1ztrip/server/internal/agent/memory"
	streamprotect "github.com/aimmetal-tech/1ztrip/server/internal/agent/stream_protect"
	agenttools "github.com/aimmetal-tech/1ztrip/server/internal/agent/tools"
	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/aimmetal-tech/1ztrip/server/internal/usermodel"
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
	protected   *streamprotect.Manager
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
		protected:   streamprotect.NewManager(),
	}
}

// CreateCompletion 处理/v1/chat/completions接口的请求
//
// 支持普通和流式
func (h *ChatHandler) CreateCompletion(c *gin.Context) {
	h.createCompletion(c, false)
}

func (h *ChatHandler) CreateJSONCompletion(c *gin.Context) {
	h.createCompletion(c, true)
}

func (h *ChatHandler) WebOptions(c *gin.Context) {
	models, jev := h.webOptions()
	writeSuccess(c, http.StatusOK, gin.H{"models": models, "jev": jev})
}

func (h *ChatHandler) webOptions() ([]string, bool) {
	service, ok := h.chatService.(interface{ WebChatOptions() ([]string, bool) })
	if !ok {
		return nil, false
	}
	return service.WebChatOptions()
}

func (h *ChatHandler) Stop(c *gin.Context) {
	var req struct {
		StreamID string `json:"stream_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeCodeError(c, constants.CodeInvalidRequestParameter)
		return
	}
	userID, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}
	if err := h.protected.Stop(req.StreamID, userID); err != nil {
		writeStreamOpenError(c, err)
		return
	}
	writeSuccess(c, http.StatusOK, gin.H{"stopped": true})
}

func (h *ChatHandler) createCompletion(c *gin.Context, jsonWrapped bool) {
	req, messages, err := h.parseCompletionRequest(c)
	if err != nil {
		writeCompletionRequestError(c, err)
		return
	}
	if name := usermodel.ModelName(c.Request.Context()); name != "" {
		req.Model = name
		req.WebModel = ""
	}
	if req.WebModel != "" {
		models, _ := h.webOptions()
		if !slices.Contains(models, req.WebModel) {
			writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, "模型未配置")
			return
		}
	}
	ctx := config.WithChatPreferences(c.Request.Context(), config.ChatPreferences{Model: req.WebModel, Jev: req.WebJev, JSONOutput: jsonWrapped, WebMarkdown: !jsonWrapped && c.GetHeader(middleware.WebClientHeader) != ""})
	c.Request = c.Request.WithContext(ctx)

	userID, err := parseAuthenticatedUserID(c)
	if err != nil {
		writeCodeError(c, constants.CodeUnauthorized)
		return
	}
	// 如果请求中stream为true，使用流式接口
	if req.Stream {
		h.streamCompletion(c, req, messages, userID, jsonWrapped)
		return
	}

	ctx, cancel := context.WithTimeout(ctx, h.timeout)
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

	c.JSON(http.StatusOK, h.buildCompletionResponse(req, convID, result, jsonWrapped))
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
	if req.StreamResumeID != nil {
		if !req.Stream {
			return model.ChatRequest{}, nil, errors.New("stream_resume_id requires stream=true")
		}
		if strings.TrimSpace(*req.StreamResumeID) == "" {
			return model.ChatRequest{}, nil, errors.New("invalid stream_resume_id")
		}
		if req.StreamOffset < 0 {
			return model.ChatRequest{}, nil, errors.New("invalid stream_offset")
		}
		if len(req.Messages) == 0 {
			return req, nil, nil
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
func (h *ChatHandler) streamCompletion(c *gin.Context, req model.ChatRequest, messages []*schema.Message, userID uint, jsonWrapped bool) {
	if !h.acquireStreamSlot() {
		writeCodeError(c, constants.CodeTooManyRequests)
		return
	}
	defer h.releaseStreamSlot()

	reqCtx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
	defer cancel()

	subscription, convID, err := h.openProtectedSubscription(reqCtx, req, messages, userID)
	if err != nil {
		logCompletionDebugError("open_protected_stream_failed", err, req.ConversationID, req.Stream)
		writeStreamOpenError(c, err)
		return
	}
	defer subscription.Close()

	id := h.id()
	created := h.now().Unix()
	responseModelName := responseModel(req.Model)
	finishReason := "stop"

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	if convID != nil {
		c.Header("X-Conversation-Id", *convID)
	}
	c.Header("X-Stream-Id", subscription.StreamID)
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
	if jsonWrapped {
		prefix, err := marshalJSONContentPrefix("assistant")
		if err != nil {
			_ = writeStreamError(c, constants.CodeInternalServerError, "")
			return
		}
		if err := writeCompletionChunk(c, id, created, responseModelName, prefix); err != nil {
			return
		}
	}

	ticker := time.NewTicker(h.heartbeat)
	defer ticker.Stop()

	events := subscription.Events
	for events != nil {
		select {
		case <-reqCtx.Done():
			if errors.Is(reqCtx.Err(), context.DeadlineExceeded) {
				_ = writeStreamError(c, constants.CodeLLMServiceTimeout, "")
			}
			return
		case <-ticker.C:
			if err := writeSSEComment(c, "ping"); err != nil {
				return
			}
		case event, ok := <-events:
			if !ok {
				return
			}
			if event.Err != nil {
				logCompletionDebugError("stream_completion_failed", event.Err, req.ConversationID, req.Stream)
				_ = writeStreamServiceError(c, event.Err)
				return
			}
			if event.Done {
				events = nil
				continue
			}
			if err := writeCompletionAgentChunk(c, id, created, responseModelName, event.Chunk, jsonWrapped); err != nil {
				return
			}
		}
	}
	if jsonWrapped {
		if err := writeCompletionChunk(c, id, created, responseModelName, "\"}"); err != nil {
			return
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
	if err.Error() == "invalid stream_resume_id" || err.Error() == "invalid stream_offset" || err.Error() == "stream_resume_id requires stream=true" {
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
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
	case errors.Is(err, context.DeadlineExceeded):
		writeCodeError(c, constants.CodeLLMServiceTimeout)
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
	case errors.Is(err, context.DeadlineExceeded):
		return writeStreamError(c, constants.CodeLLMServiceTimeout, "")
	default:
		return writeStreamError(c, constants.CodeLLMServiceError, "")
	}
}

func writeStreamOpenError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, streamprotect.ErrStreamNotFound):
		writeCodeError(c, constants.CodeResourceNotFound)
	case errors.Is(err, streamprotect.ErrStreamAccessDenied):
		writeCodeError(c, constants.CodeConversationAccessDenied)
	case errors.Is(err, streamprotect.ErrInvalidStreamOffset):
		writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
	default:
		writeCompletionServiceError(c, err)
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

func writeCompletionAgentChunk(c *gin.Context, id string, created int64, modelName string, chunk agent.ChatChunk, jsonWrapped bool) error {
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
	content := chunk.Content
	if jsonWrapped {
		content = escapeJSONStringChunk(chunk.Content)
	}
	return writeCompletionChunk(c, id, created, modelName, content)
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

func (h *ChatHandler) openProtectedSubscription(reqCtx context.Context, req model.ChatRequest, messages []*schema.Message, userID uint) (*streamprotect.Subscription, *string, error) {
	if h.protected == nil {
		h.protected = streamprotect.NewManager()
	}
	if req.StreamResumeID != nil {
		subscription, err := h.protected.Resume(*req.StreamResumeID, userID, req.StreamOffset)
		if err != nil {
			return nil, nil, err
		}
		return subscription, subscription.ConversationID, nil
	}

	ctx := agentmemory.WithChatRequestMeta(reqCtx, agentmemory.ChatRequestMeta{
		UserID:         userID,
		ConversationID: req.ConversationID,
	})

	_, session, err := h.chatService.Prepare(ctx, messages)
	if err != nil {
		return nil, nil, err
	}
	if session != nil {
		ctx = agentmemory.WithSession(ctx, session)
	}

	runBase := context.WithoutCancel(ctx)
	runCtx, runCancel := context.WithTimeout(runBase, h.timeout)

	var convID *string
	if session != nil {
		id := session.ID.String()
		convID = &id
	}

	subscription, err := h.protected.Start(runCtx, streamprotect.StartInput{
		UserID:         userID,
		ConversationID: convID,
	}, func(streamCtx context.Context) agent.ChatStream {
		return h.chatService.Stream(streamCtx, messages)
	}, runCancel)
	if err != nil {
		runCancel()
		return nil, nil, err
	}
	return subscription, convID, nil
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

func (h *ChatHandler) buildCompletionResponse(req model.ChatRequest, convID *string, result agent.ChatResult, jsonWrapped bool) model.ChatCompletionResponse {
	content := result.Content
	if jsonWrapped {
		content = formatAssistantJSONContent("assistant", result.Content)
	}
	return model.ChatCompletionResponse{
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
					Content:   content,
					ToolCalls: genUIToolCallChunks(result.GenUIChunks),
				},
				FinishReason: "stop",
			},
		},
		Usage: model.ChatCompletionUsage{},
	}
}

func formatAssistantJSONContent(role string, content string) string {
	payload, err := agenttools.BuildJSONOutput(context.Background(), agenttools.JSONOutputParams{
		Role:    role,
		Message: content,
	})
	if err == nil {
		return payload
	}
	fallback, marshalErr := json.Marshal(map[string]string{
		"role":    role,
		"message": content,
	})
	if marshalErr != nil {
		return fmt.Sprintf(`{"role":%q,"message":%q}`, role, content)
	}
	return string(fallback)
}

func marshalJSONContentPrefix(role string) (string, error) {
	prefix, err := json.Marshal(map[string]string{
		"role": role,
	})
	if err != nil {
		return "", err
	}
	text := string(prefix)
	text = strings.TrimSuffix(text, "}")
	return text + ",\"message\":\"", nil
}

func escapeJSONStringChunk(content string) string {
	encoded, err := json.Marshal(content)
	if err != nil {
		return content
	}
	if len(encoded) < 2 {
		return content
	}
	return string(encoded[1 : len(encoded)-1])
}
