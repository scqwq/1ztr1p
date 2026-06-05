package handler

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
)

// 消息格式转换，可将API请求中的消息格式转换为 eino 框架内部使用的格式。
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
