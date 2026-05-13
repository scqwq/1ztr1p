package handler

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/internal/agent"
	"github.com/aimmetal-tech/1ztrip/internal/model"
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

func parseMultipartCompletionRequest(c *gin.Context) (model.ChatRequest, []*schema.Message, error) {
	form, err := c.MultipartForm()
	if err != nil {
		return model.ChatRequest{}, nil, errors.New("invalid multipart form")
	}

	messagesValue := c.PostForm("messages")
	if messagesValue == "" {
		return model.ChatRequest{}, nil, errors.New("messages is required")
	}

	streamValue := c.PostForm("stream")
	stream := false
	if streamValue != "" {
		parsed, err := strconv.ParseBool(streamValue)
		if err != nil {
			return model.ChatRequest{}, nil, errors.New("stream must be true or false")
		}
		stream = parsed
	}

	req := model.ChatRequest{
		Model:  c.PostForm("model"),
		Stream: stream,
	}
	if err := json.Unmarshal([]byte(messagesValue), &req.Messages); err != nil {
		return model.ChatRequest{}, nil, errors.New("messages must be valid JSON")
	}

	messages, err := convertMessages(req.Messages)
	if err != nil {
		return model.ChatRequest{}, nil, err
	}

	imageParts, err := multipartImageParts(form.File["images"])
	if err != nil {
		return model.ChatRequest{}, nil, err
	}
	if len(imageParts) > 0 {
		if err := appendImagePartsToLastUserMessage(messages, imageParts); err != nil {
			return model.ChatRequest{}, nil, err
		}
	}

	return req, messages, nil
}

func isMultipart(contentType string) bool {
	return strings.HasPrefix(strings.ToLower(contentType), "multipart/form-data")
}

func multipartImageParts(files []*multipart.FileHeader) ([]schema.MessageInputPart, error) {
	parts := make([]schema.MessageInputPart, 0, len(files))
	for i, fileHeader := range files {
		part, err := multipartImagePart(fileHeader)
		if err != nil {
			return nil, fmt.Errorf("images[%d]: %w", i, err)
		}
		parts = append(parts, part)
	}
	return parts, nil
}

func multipartImagePart(fileHeader *multipart.FileHeader) (schema.MessageInputPart, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return schema.MessageInputPart{}, errors.New("could not open uploaded file")
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return schema.MessageInputPart{}, errors.New("could not read uploaded file")
	}
	if len(data) == 0 {
		return schema.MessageInputPart{}, errors.New("uploaded file is empty")
	}

	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" || mimeType == "application/octet-stream" {
		mimeType = http.DetectContentType(data)
	}
	if !strings.HasPrefix(strings.ToLower(mimeType), "image/") {
		return schema.MessageInputPart{}, fmt.Errorf("content type %q is not an image", mimeType)
	}

	encoded := base64.StdEncoding.EncodeToString(data)
	return schema.MessageInputPart{
		Type: schema.ChatMessagePartTypeImageURL,
		Image: &schema.MessageInputImage{
			MessagePartCommon: schema.MessagePartCommon{
				MIMEType:   mimeType,
				Base64Data: &encoded,
			},
			Detail: schema.ImageURLDetailAuto,
		},
	}, nil
}

func appendImagePartsToLastUserMessage(messages []*schema.Message, imageParts []schema.MessageInputPart) error {
	for i := len(messages) - 1; i >= 0; i-- {
		msg := messages[i]
		if msg.Role != schema.User {
			continue
		}

		if msg.Content != "" && len(msg.UserInputMultiContent) == 0 {
			msg.UserInputMultiContent = append(msg.UserInputMultiContent, schema.MessageInputPart{
				Type: schema.ChatMessagePartTypeText,
				Text: msg.Content,
			})
			msg.Content = ""
		}
		msg.UserInputMultiContent = append(msg.UserInputMultiContent, imageParts...)
		return nil
	}

	return errors.New("images require at least one user message")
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

func convertMessages(messages []model.ChatMessage) ([]*schema.Message, error) {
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

	var parts []model.ContentPart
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

func imageInput(part *model.ImageURLPart) *schema.MessageInputImage {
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
