package agent

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent/tools"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	einoopenai "github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type ChatResult struct {
	Content string
}

type ChunkType string

const (
	ChunkTypeText ChunkType = "text"
	ChunkTypeTool ChunkType = "tool"
)

type ChatChunk struct {
	Type     ChunkType `json:"type"`
	Content  string    `json:"content"`
	ToolName string    `json:"tool_name,omitempty"`
}

type ChatStream struct {
	Chunks <-chan ChatChunk // 流式的聊天响应块, 只读的通道, 用于流式传输ChatChunk
	Errors <-chan error     // 流式过程中可能出现的错误
}

type ChatService interface {
	Chat(ctx context.Context, messages []*schema.Message) (ChatResult, error)
	Stream(ctx context.Context, messages []*schema.Message) ChatStream
	Close() error
}

type EinoChatService struct {
	agent   *adk.ChatModelAgent
	cleanup func()
}

func NewEinoChatService(ctx context.Context, cfg config.OpenAIConfig) (*EinoChatService, error) {
	chatModel, err := einoopenai.NewChatModel(ctx, &einoopenai.ChatModelConfig{
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
		ByAzure: cfg.ByAzure,
	})
	if err != nil {
		return nil, fmt.Errorf("create openai chat model: %w", err)
	}

	citySearchTool, err := tools.NewCityInfoTool()
	if err != nil {
		return nil, fmt.Errorf("create city search tool: %w", err)
	}

	weatherTool, err := tools.NewGetWeatherTool()
	if err != nil {
		return nil, fmt.Errorf("create weather tool: %w", err)
	}

	weatherForecastTool, err := tools.NewWeatherForecastTool()
	if err != nil {
		return nil, fmt.Errorf("create weather forecast tool: %w", err)
	}

	mcpTools, cleanup, err := tools.NewSTDIOMCPTools(ctx)
	if err != nil {
		return nil, err
	}

	allTools := []tool.BaseTool{citySearchTool, weatherTool, weatherForecastTool}
	allTools = append(allTools, mcpTools...)

	chatAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "travel_chat_demo",
		Description: "A minimal 1zTrip assistant demo that can chat and understand image inputs.",
		Instruction: "You are 1zTrip's travel assistant. Answer concisely and help with travel questions. When asked about city, use 'city-search' tool to get city Location ID first.",
		Model:       chatModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: allTools,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("create chat model agent: %w", err)
	}

	return &EinoChatService{agent: chatAgent, cleanup: cleanup}, nil
}

func (s *EinoChatService) Close() error {
	if s.cleanup != nil {
		s.cleanup()
		s.cleanup = nil
	}
	return nil
}

func (s *EinoChatService) Chat(ctx context.Context, messages []*schema.Message) (ChatResult, error) {
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: s.agent})
	iter := runner.Run(ctx, messages)

	var last string
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		content, err := eventContent(event)
		if err != nil {
			return ChatResult{}, err
		}
		if content != "" {
			last = content
		}
	}

	return ChatResult{Content: last}, nil
}

func (s *EinoChatService) Stream(ctx context.Context, messages []*schema.Message) ChatStream {
	chunks := make(chan ChatChunk)
	errs := make(chan error, 1)

	go func() {
		defer close(chunks)
		defer close(errs)

		runner := adk.NewRunner(ctx, adk.RunnerConfig{
			Agent:           s.agent,
			EnableStreaming: true,
		})
		iter := runner.Run(ctx, messages)

		for {
			event, ok := iter.Next()
			if !ok {
				return
			}
			if event.Err != nil {
				errs <- event.Err
				return
			}
			if event.Output == nil || event.Output.MessageOutput == nil {
				continue
			}

			output := event.Output.MessageOutput
			if !output.IsStreaming {
				if output.Message != nil {
					if output.Message.Role == schema.Assistant && len(output.Message.ToolCalls) > 0 {
						for _, tc := range output.Message.ToolCalls {
							chunks <- ChatChunk{
								Type:     ChunkTypeTool,
								Content:  fmt.Sprintf("\n\n**<正在调用工具: %s>**\n\n", tc.Function.Name),
								ToolName: tc.Function.Name,
							}
						}
					}
				}

				if output.Message.Role == schema.Assistant && len(output.Message.ToolCalls) == 0 && output.Message.Content != "" {
					chunks <- ChatChunk{Type: ChunkTypeText, Content: output.Message.Content}
				}
				continue
			}

			for {
				msg, err := output.MessageStream.Recv()
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					errs <- err
					return
				}
				if msg != nil {
					if msg.Role == schema.Assistant && len(msg.ToolCalls) > 0 {
						for _, tc := range msg.ToolCalls {
							if tc.Function.Name != "" {
								chunks <- ChatChunk{
									Type:     ChunkTypeTool,
									Content:  fmt.Sprintf("\n\n**<正在调用工具: %s...>**\n\n", tc.Function.Name),
									ToolName: tc.Function.Name,
								}
							}
						}
					}
					// 正常文本流
					if msg.Role == schema.Assistant && len(msg.ToolCalls) == 0 && msg.Content != "" {
						chunks <- ChatChunk{Type: ChunkTypeText, Content: msg.Content}
					}
				}
			}
		}
	}()

	return ChatStream{Chunks: chunks, Errors: errs}
}

func eventContent(event *adk.AgentEvent) (string, error) {
	if event.Err != nil {
		return "", event.Err
	}
	if event.Output == nil || event.Output.MessageOutput == nil {
		return "", nil
	}

	msg, err := event.Output.MessageOutput.GetMessage()
	if err != nil {
		return "", err
	}
	if msg == nil {
		return "", nil
	}
	return msg.Content, nil
}
