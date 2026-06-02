package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	chatService agent.ChatService // api层依赖的agent内部chat服务
	now         func() time.Time
	id          func() string
	timeout     time.Duration
	heartbeat   time.Duration
	streamLimit chan struct{}
}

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
	// 如果请求中stream为true，使用流式接口
	if req.Stream {
		h.streamCompletion(c, req, messages)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
	defer cancel()

	result, err := h.chatService.Chat(ctx, messages)
	if err != nil {
		writeCodeError(c, constants.CodeLLMServiceError)
		return
	}

	c.JSON(http.StatusOK, model.ChatCompletionResponse{
		ID:      h.id(),
		Object:  "chat.completion",
		Created: h.now().Unix(),
		Model:   responseModel(req.Model),
		Choices: []model.ChatCompletionChoice{
			{
				Index: 0,
				Message: model.ChatCompletionMessage{
					Role:    "assistant",
					Content: result.Content,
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

	messages, err := convertMessages(req.Messages)
	if err != nil {
		return model.ChatRequest{}, nil, err
	}
	return req, messages, nil
}

// 调用agent层的chatService.Stream方法
//
// 将用户请求传入agent层并获得响应输出
func (h *ChatHandler) streamCompletion(c *gin.Context, req model.ChatRequest, messages []*schema.Message) {
	if !h.acquireStreamSlot() {
		writeCodeError(c, constants.CodeTooManyRequests)
		return
	}
	defer h.releaseStreamSlot()

	ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
	defer cancel()

	stream := h.chatService.Stream(ctx, messages)
	id := h.id()
	created := h.now().Unix()
	responseModelName := responseModel(req.Model)
	finishReason := "stop"

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	if err := writeSSE(c, model.ChatCompletionChunk{
		ID:      id,
		Object:  "chat.completion.chunk",
		Created: created,
		Model:   responseModelName,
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
			if err := writeCompletionChunk(c, id, created, responseModelName, chunk.Content); err != nil {
				return
			}
		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			if err != nil {
				_ = writeStreamError(c, constants.CodeLLMServiceError, "")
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
	writeCodeErrorMessage(c, constants.CodeInvalidRequestParameter, err.Error())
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

func writeStreamError(c *gin.Context, code constants.ErrCode, message string) error {
	return writeSSE(c, apiresponse.SSEErrorBody(code, message))
}
