package agent

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"runtime/debug"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent/tools"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	einoopenai "github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/adk"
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
	agent        *adk.ChatModelAgent
	cleanup      func()
	logger       *slog.Logger
	streamRunner func(context.Context, []*schema.Message, chan ChatChunk, chan error)
}

func NewEinoChatService(ctx context.Context, cfg config.OpenAIConfig, logger *slog.Logger) (*EinoChatService, error) {
	// 创建ChatModel，使用OpenAI Chat Completions
	chatModel, err := einoopenai.NewChatModel(ctx, &einoopenai.ChatModelConfig{
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
		ByAzure: cfg.ByAzure,
	})
	if err != nil {
		return nil, fmt.Errorf("create openai chat model: %w", err)
	}
	// 获取工具目录和清理函数
	toolsCatalog, cleanup, err := tools.ToolsCatalog(logger)
	if err != nil {
		return nil, fmt.Errorf("create tools catalog: %w", err)
	}

	// 创建Agent
	chatAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "travel_chat_demo",
		Description: "A minimal 1zTrip assistant demo that can chat and understand image inputs.",
		Instruction: "You are 1zTrip's travel assistant. Answer concisely and help with travel questions. When asked about city, use 'city-search' tool to get city Location ID first.",
		Model:       chatModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: toolsCatalog,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("create chat model agent: %w", err)
	}

	return &EinoChatService{agent: chatAgent, cleanup: cleanup, logger: logger}, nil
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

// Stream 开始一个流式聊天处理。
//
// 接收者 s 指向 EinoChatService 实例，负责管理聊天服务配置。
//
// 参数 ctx 用于传递请求上下文，支持超时、取消等操作。
// 参数 messages 是一组对话消息（通常按时间顺序排列），类型为 []*schema.Message。
//
// 返回值 ChatStream 是一个流接口，调用方可通过其逐步接收流式响应内容。
func (s *EinoChatService) Stream(ctx context.Context, messages []*schema.Message) ChatStream {
	chunks := make(chan ChatChunk)
	errs := make(chan error, 1)

	go func() {
		defer close(chunks)
		defer close(errs)
		defer s.recoverStreamPanic(ctx, errs)

		if s.streamRunner != nil {
			s.streamRunner(ctx, messages, chunks, errs)
			return
		}
		s.runStream(ctx, messages, chunks, errs)
	}()

	return ChatStream{Chunks: chunks, Errors: errs}
}

func (s *EinoChatService) runStream(ctx context.Context, messages []*schema.Message, chunks chan ChatChunk, errs chan error) {
	// 创建一个Runner，作为Agent运行的入口
	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           s.agent,
		EnableStreaming: true, //启用流式输出
	})

	// 运行Agent，获得一个AgentEvent的迭代器
	iter := runner.Run(ctx, messages)

	// 循环处理AgentEvent，直到结束
	for {
		// 获取下一个事件
		event, ok := iter.Next()

		// 结束则退出循环
		if !ok {
			return
		}
		// 发送错误信息
		if event.Err != nil {
			sendError(ctx, errs, event.Err)
			return
		}
		// 事件输出为空，继续等待下一个事件
		if event.Output == nil || event.Output.MessageOutput == nil {
			continue
		}

		// 获取事件中的消息输出
		output := event.Output.MessageOutput
		// 处理非流式输出
		if !output.IsStreaming {
			if !unstreamReport(ctx, output, chunks) {
				return
			}
			continue
		}

		// 处理流式输出
		if !streamReport(ctx, output.MessageStream, chunks, errs) {
			return
		}
	}
}

func (s *EinoChatService) recoverStreamPanic(ctx context.Context, errs chan error) {
	recovered := recover()
	if recovered == nil {
		return
	}
	if s.logger != nil {
		s.logger.ErrorContext(ctx, "agent_stream_panic_recovered",
			slog.Any("panic", recovered),
			slog.String("stack", string(debug.Stack())),
		)
	}
	sendError(ctx, errs, errors.New("agent stream failed"))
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

// unStreamReport处理非流式输出
func unstreamReport(ctx context.Context, output *adk.MessageVariant, chunks chan ChatChunk) bool {
	if output.IsStreaming || output.Message == nil {
		return true
	}

	if output.Message.Role == schema.Assistant && len(output.Message.ToolCalls) > 0 {
		for _, tc := range output.Message.ToolCalls {
			if !sendChunk(ctx, chunks, ChatChunk{
				Type:     ChunkTypeTool,
				Content:  fmt.Sprintf("\n\n**<正在调用工具: %s>**\n\n", tc.Function.Name),
				ToolName: tc.Function.Name,
			}) {
				return false
			}
		}
	}

	if output.Message.Role == schema.Assistant && len(output.Message.ToolCalls) == 0 && output.Message.Content != "" {
		if !sendChunk(ctx, chunks, ChatChunk{Type: ChunkTypeText, Content: output.Message.Content}) {
			return false
		}
	}
	return true
}

// streamReport处理流式输出
func streamReport(ctx context.Context, messageStream adk.MessageStream, chunks chan ChatChunk, errs chan error) bool {
	for {
		msg, err := messageStream.Recv()
		if errors.Is(err, io.EOF) {
			return true
		}
		if err != nil {
			sendError(ctx, errs, err)
			return false
		}
		if msg != nil {
			if msg.Role == schema.Assistant && len(msg.ToolCalls) > 0 {
				for _, tc := range msg.ToolCalls {
					if tc.Function.Name != "" {
						if !sendChunk(ctx, chunks, ChatChunk{
							Type:     ChunkTypeTool,
							Content:  fmt.Sprintf("\n\n**<正在调用工具: %s...>**\n\n", tc.Function.Name),
							ToolName: tc.Function.Name,
						}) {
							return false
						}
					}
				}
			}
			// 正常文本流
			if msg.Role == schema.Assistant && len(msg.ToolCalls) == 0 && msg.Content != "" {
				if !sendChunk(ctx, chunks, ChatChunk{Type: ChunkTypeText, Content: msg.Content}) {
					return false
				}
			}
		}
	}
}

func sendChunk(ctx context.Context, chunks chan ChatChunk, chunk ChatChunk) bool {
	select {
	case chunks <- chunk:
		return true
	case <-ctx.Done():
		return false
	}
}

func sendError(ctx context.Context, errs chan error, err error) bool {
	select {
	case errs <- err:
		return true
	case <-ctx.Done():
		return false
	}
}
