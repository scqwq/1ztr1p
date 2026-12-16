package agent

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent/memory"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/usermodel"
	einoopenai "github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

type userChatModel struct {
	store  *usermodel.Store
	client *http.Client
	tools  []*schema.ToolInfo
}

func configuredChatModel(ctx context.Context, cfg config.OpenAIConfig, logger *slog.Logger, stores []*usermodel.Store) (model.ToolCallingChatModel, error) {
	if len(stores) == 0 || stores[0] == nil {
		return newFailoverChatModel(ctx, cfg, logger)
	}
	return &userChatModel{store: stores[0], client: usermodel.NewHTTPClient(time.Duration(cfg.RouteTimeoutSeconds) * time.Second)}, nil
}

func TestUserModel(ctx context.Context, store *usermodel.Store) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	client := &userChatModel{store: store, client: usermodel.NewHTTPClient(12 * time.Second)}
	_, err := client.Generate(ctx, []*schema.Message{schema.UserMessage("Reply with OK.")}, model.WithMaxTokens(16))
	return err
}

func (m *userChatModel) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	bound := *m
	bound.tools = tools
	return &bound, nil
}

func (m *userChatModel) resolve(ctx context.Context) (model.ToolCallingChatModel, uint, error) {
	id := usermodel.UserID(ctx)
	if meta, ok := memory.ChatRequestMetaFromContext(ctx); id == 0 && ok {
		id = meta.UserID
	}
	settings, err := m.store.Load(ctx, id)
	if err != nil {
		return nil, id, err
	}
	client, err := einoopenai.NewChatModel(ctx, &einoopenai.ChatModelConfig{
		APIKey: settings.APIKey, Model: settings.Model, BaseURL: settings.BaseURL, HTTPClient: m.client,
	})
	if err != nil {
		return nil, id, providerError(err)
	}
	if len(m.tools) != 0 {
		bound, err := client.WithTools(m.tools)
		if err != nil {
			return nil, id, providerError(err)
		}
		return bound, id, nil
	}
	return client, id, nil
}

func providerError(err error) error {
	switch {
	case err == nil, err == io.EOF:
		return err
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	default:
		// A remote provider can include credentials or request payloads in its errors.
		return errors.New("模型服务请求失败，请检查模型名称、地址和 API Key")
	}
}

func (m *userChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	client, id, err := m.resolve(ctx)
	if err != nil {
		return nil, err
	}
	m.record(ctx, id)
	result, err := client.Generate(ctx, input, opts...)
	return result, providerError(err)
}

func (m *userChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	client, id, err := m.resolve(ctx)
	if err != nil {
		return nil, err
	}
	m.record(ctx, id)
	source, err := client.Stream(ctx, input, opts...)
	if err != nil {
		return nil, providerError(err)
	}
	reader, writer := schema.Pipe[*schema.Message](1)
	go func() {
		defer writer.Close()
		defer source.Close()
		for {
			message, err := source.Recv()
			if err == io.EOF || writer.Send(message, providerError(err)) || err != nil {
				return
			}
		}
	}()
	return reader, nil
}

func (m *userChatModel) record(ctx context.Context, id uint) {
	statsCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	_ = m.store.RecordCall(statsCtx, id)
}
