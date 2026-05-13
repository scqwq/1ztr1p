package agent

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aimmetal-tech/1ztrip/internal/config"
	einoopenai "github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
)

type ChatResult struct {
	Content string
}

type ChatChunk struct {
	Content string
}

type ChatStream struct {
	Chunks <-chan ChatChunk
	Errors <-chan error
}

type ChatService interface {
	Chat(ctx context.Context, messages []*schema.Message) (ChatResult, error)
	Stream(ctx context.Context, messages []*schema.Message) ChatStream
}

type EinoChatService struct {
	agent *adk.ChatModelAgent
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

	chatAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "travel_chat_demo",
		Description: "A minimal 1zTrip assistant demo that can chat and understand image inputs.",
		Instruction: "You are 1zTrip's travel assistant. Answer concisely and help with travel questions. When images are provided, describe relevant travel details.",
		Model:       chatModel,
	})
	if err != nil {
		return nil, fmt.Errorf("create chat model agent: %w", err)
	}

	return &EinoChatService{agent: chatAgent}, nil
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
				if output.Message != nil && output.Message.Content != "" {
					chunks <- ChatChunk{Content: output.Message.Content}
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
				if msg != nil && msg.Content != "" {
					chunks <- ChatChunk{Content: msg.Content}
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
