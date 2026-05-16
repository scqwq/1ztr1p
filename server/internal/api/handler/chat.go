package handler

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	chatService agent.ChatService
	now         func() time.Time
	id          func() string
}

func NewChatHandler(chatService agent.ChatService) *ChatHandler {
	return &ChatHandler{
		chatService: chatService,
		now:         time.Now,
		id: func() string {
			return fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano())
		},
	}
}

func (h *ChatHandler) CreateCompletion(c *gin.Context) {
	req, messages, err := h.parseCompletionRequest(c)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return
	}

	if req.Stream {
		h.streamCompletion(c, req, messages)
		return
	}

	result, err := h.chatService.Chat(c.Request.Context(), messages)
	if err != nil {
		writeError(c, http.StatusBadGateway, "upstream_error", err.Error())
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

func (h *ChatHandler) streamCompletion(c *gin.Context, req model.ChatRequest, messages []*schema.Message) {
	stream := h.chatService.Stream(c.Request.Context(), messages)
	id := h.id()
	created := h.now().Unix()
	responseModelName := responseModel(req.Model)
	finishReason := "stop"

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Status(http.StatusOK)

	writeSSE(c, model.ChatCompletionChunk{
		ID:      id,
		Object:  "chat.completion.chunk",
		Created: created,
		Model:   responseModelName,
		Choices: []model.ChatCompletionChunkChoice{
			{Index: 0, Delta: model.ChatCompletionChunkDelta{Role: "assistant"}},
		},
	})

	for chunk := range stream.Chunks {
		writeSSE(c, model.ChatCompletionChunk{
			ID:      id,
			Object:  "chat.completion.chunk",
			Created: created,
			Model:   responseModelName,
			Choices: []model.ChatCompletionChunkChoice{
				{Index: 0, Delta: model.ChatCompletionChunkDelta{Content: chunk.Content}},
			},
		})
	}

	if err := <-stream.Errors; err != nil {
		writeSSE(c, map[string]any{
			"error": map[string]any{
				"type":    "upstream_error",
				"message": err.Error(),
			},
		})
		return
	}

	writeSSE(c, model.ChatCompletionChunk{
		ID:      id,
		Object:  "chat.completion.chunk",
		Created: created,
		Model:   responseModelName,
		Choices: []model.ChatCompletionChunkChoice{
			{Index: 0, Delta: model.ChatCompletionChunkDelta{}, FinishReason: &finishReason},
		},
	})
	_, _ = c.Writer.WriteString("data: [DONE]\n\n")
	c.Writer.Flush()
}
