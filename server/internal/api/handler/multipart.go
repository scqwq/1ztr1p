package handler

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/gin-gonic/gin"
)

func isMultipart(contentType string) bool {
	return strings.HasPrefix(strings.ToLower(contentType), "multipart/form-data")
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
	if convID := c.PostForm("conversation_id"); convID != "" {
		req.ConversationID = &convID
		if _, err := uuid.Parse(convID); err != nil {
			return model.ChatRequest{}, nil, errors.New("invalid conversation_id")
		}
	}
	// conversation_id 为空时 req.ConversationID 保持 nil，触发创建新会话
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
