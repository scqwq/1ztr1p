package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/internal/agent"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	chatService agent.ChatService
	now         func() time.Time
	id          func() string
}

type ChatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
}

type ChatMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type contentPart struct {
	Type     string        `json:"type"`
	Text     string        `json:"text,omitempty"`
	ImageURL *imageURLPart `json:"image_url,omitempty"`
}

type imageURLPart struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

type chatCompletionResponse struct {
	ID      string                 `json:"id"`
	Object  string                 `json:"object"`
	Created int64                  `json:"created"`
	Model   string                 `json:"model"`
	Choices []chatCompletionChoice `json:"choices"`
	Usage   chatCompletionUsage    `json:"usage"`
}

type chatCompletionChoice struct {
	Index        int                   `json:"index"`
	Message      chatCompletionMessage `json:"message"`
	FinishReason string                `json:"finish_reason"`
}

type chatCompletionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type chatCompletionChunk struct {
	ID      string                      `json:"id"`
	Object  string                      `json:"object"`
	Created int64                       `json:"created"`
	Model   string                      `json:"model"`
	Choices []chatCompletionChunkChoice `json:"choices"`
}

type chatCompletionChunkChoice struct {
	Index        int                      `json:"index"`
	Delta        chatCompletionChunkDelta `json:"delta"`
	FinishReason *string                  `json:"finish_reason"`
}

type chatCompletionChunkDelta struct {
	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`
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
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request_error", "invalid JSON body")
		return
	}

	messages, err := convertMessages(req.Messages)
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

	c.JSON(http.StatusOK, chatCompletionResponse{
		ID:      h.id(),
		Object:  "chat.completion",
		Created: h.now().Unix(),
		Model:   responseModel(req.Model),
		Choices: []chatCompletionChoice{
			{
				Index: 0,
				Message: chatCompletionMessage{
					Role:    "assistant",
					Content: result.Content,
				},
				FinishReason: "stop",
			},
		},
		Usage: chatCompletionUsage{},
	})
}

func (h *ChatHandler) streamCompletion(c *gin.Context, req ChatRequest, messages []*schema.Message) {
	stream := h.chatService.Stream(c.Request.Context(), messages)
	id := h.id()
	created := h.now().Unix()
	model := responseModel(req.Model)
	finishReason := "stop"

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Status(http.StatusOK)

	writeSSE(c, chatCompletionChunk{
		ID:      id,
		Object:  "chat.completion.chunk",
		Created: created,
		Model:   model,
		Choices: []chatCompletionChunkChoice{
			{Index: 0, Delta: chatCompletionChunkDelta{Role: "assistant"}},
		},
	})

	for chunk := range stream.Chunks {
		writeSSE(c, chatCompletionChunk{
			ID:      id,
			Object:  "chat.completion.chunk",
			Created: created,
			Model:   model,
			Choices: []chatCompletionChunkChoice{
				{Index: 0, Delta: chatCompletionChunkDelta{Content: chunk.Content}},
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

	writeSSE(c, chatCompletionChunk{
		ID:      id,
		Object:  "chat.completion.chunk",
		Created: created,
		Model:   model,
		Choices: []chatCompletionChunkChoice{
			{Index: 0, Delta: chatCompletionChunkDelta{}, FinishReason: &finishReason},
		},
	})
	_, _ = c.Writer.WriteString("data: [DONE]\n\n")
	c.Writer.Flush()
}

func convertMessages(messages []ChatMessage) ([]*schema.Message, error) {
	if len(messages) == 0 {
		return nil, errors.New("messages is required")
	}

	out := make([]*schema.Message, 0, len(messages))
	for i, msg := range messages {
		role, err := convertRole(msg.Role)
		if err != nil {
			return nil, fmt.Errorf("messages[%d].role: %w", i, err)
		}
		converted := &schema.Message{Role: role}

		content, multiContent, err := convertContent(msg.Content)
		if err != nil {
			return nil, fmt.Errorf("messages[%d].content: %w", i, err)
		}
		converted.Content = content
		if len(multiContent) > 0 {
			if role != schema.User {
				return nil, fmt.Errorf("messages[%d].content: multimodal content is only supported for user messages", i)
			}
			converted.UserInputMultiContent = multiContent
		}

		out = append(out, converted)
	}

	return out, nil
}

func convertRole(role string) (schema.RoleType, error) {
	switch role {
	case "system":
		return schema.System, nil
	case "user":
		return schema.User, nil
	case "assistant":
		return schema.Assistant, nil
	case "tool":
		return schema.Tool, nil
	default:
		return "", fmt.Errorf("unsupported role %q", role)
	}
}

func convertContent(raw json.RawMessage) (string, []schema.MessageInputPart, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil, nil
	}

	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text, nil, nil
	}

	var parts []contentPart
	if err := json.Unmarshal(raw, &parts); err != nil {
		return "", nil, errors.New("must be a string or an array of content parts")
	}

	inputParts := make([]schema.MessageInputPart, 0, len(parts))
	for i, part := range parts {
		switch part.Type {
		case "text":
			inputParts = append(inputParts, schema.MessageInputPart{
				Type: schema.ChatMessagePartTypeText,
				Text: part.Text,
			})
		case "image_url":
			if part.ImageURL == nil || part.ImageURL.URL == "" {
				return "", nil, fmt.Errorf("content[%d].image_url.url is required", i)
			}
			inputParts = append(inputParts, schema.MessageInputPart{
				Type:  schema.ChatMessagePartTypeImageURL,
				Image: imageInput(part.ImageURL),
			})
		default:
			return "", nil, fmt.Errorf("content[%d].type %q is not supported", i, part.Type)
		}
	}

	return "", inputParts, nil
}

func imageInput(part *imageURLPart) *schema.MessageInputImage {
	common := schema.MessagePartCommon{}
	if mimeType, data, ok := parseDataURL(part.URL); ok {
		common.MIMEType = mimeType
		common.Base64Data = &data
	} else {
		common.URL = &part.URL
	}

	return &schema.MessageInputImage{
		MessagePartCommon: common,
		Detail:            imageDetail(part.Detail),
	}
}

func imageDetail(detail string) schema.ImageURLDetail {
	switch detail {
	case "high":
		return schema.ImageURLDetailHigh
	case "low":
		return schema.ImageURLDetailLow
	default:
		return schema.ImageURLDetailAuto
	}
}

func parseDataURL(value string) (string, string, bool) {
	const marker = ";base64,"
	if !strings.HasPrefix(value, "data:") {
		return "", "", false
	}

	body := strings.TrimPrefix(value, "data:")
	index := strings.Index(body, marker)
	if index < 0 {
		return "", "", false
	}

	mimeType := body[:index]
	data := body[index+len(marker):]
	if mimeType == "" || data == "" {
		return "", "", false
	}
	return mimeType, data, true
}

func responseModel(model string) string {
	if model == "" {
		return "default"
	}
	return model
}

func writeSSE(c *gin.Context, data any) {
	payload, err := json.Marshal(data)
	if err != nil {
		return
	}
	_, _ = c.Writer.WriteString("data: ")
	_, _ = c.Writer.Write(payload)
	_, _ = c.Writer.WriteString("\n\n")
	c.Writer.Flush()
}

func writeError(c *gin.Context, status int, errorType string, message string) {
	c.JSON(status, gin.H{
		"error": gin.H{
			"type":    errorType,
			"message": message,
		},
	})
}
