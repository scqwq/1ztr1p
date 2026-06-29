package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent/memory"
	agenttools "github.com/aimmetal-tech/1ztrip/server/internal/agent/tools"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	einoopenai "github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"gorm.io/gorm"
)

type GenuiChatService struct {
	chatModel    model.ToolCallingChatModel
	conversation *memory.ConversationMemory
	logger       *slog.Logger
}

func NewGenuiChatService(ctx context.Context, cfg config.OpenAIConfig, db *gorm.DB, logger *slog.Logger) (*GenuiChatService, error) {
	chatModel, err := einoopenai.NewChatModel(ctx, &einoopenai.ChatModelConfig{
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
		ByAzure: cfg.ByAzure,
	})
	if err != nil {
		return nil, fmt.Errorf("create genui chat model: %w", err)
	}

	conversationMemory, err := memory.NewConversationMemory(db, nil, 20)
	if err != nil {
		return nil, fmt.Errorf("create conversation memory: %w", err)
	}

	return &GenuiChatService{
		chatModel:    chatModel,
		conversation: conversationMemory,
		logger:       logger,
	}, nil
}

func (s *GenuiChatService) Close() error {
	return nil
}

func (s *GenuiChatService) Conversation() *memory.ConversationMemory {
	return s.conversation
}

func (s *GenuiChatService) Prepare(ctx context.Context, messages []*schema.Message) ([]*schema.Message, *memory.Session, error) {
	if s.conversation == nil {
		return messages, nil, nil
	}
	return s.conversation.Prepare(ctx, messages)
}

func (s *GenuiChatService) StreamGenui(ctx context.Context, systemPrompt string, messages []*schema.Message, useTools bool) ChatStream {
	chunks := make(chan ChatChunk)
	errs := make(chan error, 1)

	s.logger.Info("genui_stream_start", slog.Bool("use_tools", useTools), slog.Int("messages", len(messages)))

	go func() {
		defer close(chunks)
		defer close(errs)
		s.runGenuiStream(ctx, systemPrompt, messages, useTools, chunks, errs)
	}()

	return ChatStream{Chunks: chunks, Errors: errs}
}

func (s *GenuiChatService) runGenuiStream(ctx context.Context, systemPrompt string, messages []*schema.Message, useTools bool, chunks chan ChatChunk, errs chan error) {
	fullMessages := []*schema.Message{
		schema.SystemMessage(systemPrompt),
	}
	fullMessages = append(fullMessages, messages...)

	var opts []model.Option
	if useTools {
		a2uiTools, err := agenttools.A2UITools()
		if err != nil {
			sendError(ctx, errs, fmt.Errorf("create a2ui tools: %w", err))
			return
		}
		toolInfos := make([]*schema.ToolInfo, 0, len(a2uiTools))
		for _, t := range a2uiTools {
			info, err := t.Info(ctx)
			if err != nil {
				sendError(ctx, errs, fmt.Errorf("get tool info: %w", err))
				return
			}
			toolInfos = append(toolInfos, info)
			s.logger.Info("genui_tool_registered", slog.String("name", info.Name))
		}
		opts = append(opts, model.WithTools(toolInfos), model.WithToolChoice(schema.ToolChoiceAllowed))
	}

	reader, err := s.chatModel.Stream(ctx, fullMessages, opts...)
	if err != nil {
		sendError(ctx, errs, fmt.Errorf("start stream: %w", err))
		return
	}
	defer reader.Close()

	var assistantReply string

	for {
		chunk, err := reader.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			sendError(ctx, errs, fmt.Errorf("recv chunk: %w", err))
			return
		}
		if chunk == nil {
			continue
		}

		if len(chunk.ToolCalls) > 0 {
			for _, tc := range chunk.ToolCalls {
				name := tc.Function.Name
				args := tc.Function.Arguments
				if name != "" {
					if !sendChunk(ctx, chunks, ChatChunk{
						Type:     ChunkTypeTool,
						ToolName: name,
						Content:  args,
					}) {
						return
					}
				}
			}
		}

		if chunk.Content != "" {
			assistantReply += chunk.Content
			if !sendChunk(ctx, chunks, ChatChunk{
				Type:    ChunkTypeText,
				Content: chunk.Content,
			}) {
				return
			}
		}
	}

	if s.conversation != nil {
		_, session, err := s.conversation.Prepare(ctx, messages)
		if err == nil && session != nil {
			if err := s.conversation.SaveCompletion(session, messages, nil, stripA2UIJSONBlocks(assistantReply)); err != nil {
				s.logger.Warn("genui_persist_reply_failed", slog.Any("error", err))
			}
		}
	}
}

func stripA2UIJSONBlocks(content string) string {
	var builder strings.Builder
	remaining := content
	for {
		start := strings.Index(remaining, "```")
		if start == -1 {
			builder.WriteString(remaining)
			break
		}

		builder.WriteString(remaining[:start])
		afterStart := remaining[start+3:]
		end := strings.Index(afterStart, "```")
		if end == -1 {
			builder.WriteString(remaining[start:])
			break
		}

		block := afterStart[:end]
		if !isA2UIJSONBlock(block) {
			builder.WriteString(remaining[start : start+3+end+3])
		}
		remaining = afterStart[end+3:]
	}

	return strings.TrimSpace(compactBlankLines(builder.String()))
}

func isA2UIJSONBlock(block string) bool {
	content := strings.TrimSpace(block)
	if firstLine, rest, ok := strings.Cut(content, "\n"); ok && strings.EqualFold(strings.TrimSpace(firstLine), "json") {
		content = strings.TrimSpace(rest)
	}

	var payload any
	if err := json.Unmarshal([]byte(content), &payload); err != nil {
		return false
	}
	return containsA2UIMessage(payload)
}

func containsA2UIMessage(payload any) bool {
	switch value := payload.(type) {
	case map[string]any:
		if version, ok := value["version"].(string); ok && version == "v0.9" {
			if _, ok := value["createSurface"]; ok {
				return true
			}
			if _, ok := value["updateComponents"]; ok {
				return true
			}
			if _, ok := value["updateDataModel"]; ok {
				return true
			}
			if _, ok := value["deleteSurface"]; ok {
				return true
			}
		}
	case []any:
		for _, item := range value {
			if containsA2UIMessage(item) {
				return true
			}
		}
	}
	return false
}

func compactBlankLines(content string) string {
	lines := strings.Split(content, "\n")
	compacted := make([]string, 0, len(lines))
	blank := false
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			if !blank {
				compacted = append(compacted, "")
			}
			blank = true
			continue
		}
		compacted = append(compacted, line)
		blank = false
	}
	return strings.Join(compacted, "\n")
}
