package agent

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	einoopenai "github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

type failoverRouteModel struct {
	name      string
	modelName string
	model     model.ToolCallingChatModel
}

type failoverChatModel struct {
	routes       []failoverRouteModel
	routeTimeout time.Duration
	logger       *slog.Logger
}

func newFailoverChatModel(ctx context.Context, cfg config.OpenAIConfig, logger *slog.Logger) (model.ToolCallingChatModel, error) {
	routes := make([]failoverRouteModel, 0, len(cfg.Routes))
	for index, route := range cfg.Routes {
		chatModel, err := einoopenai.NewChatModel(ctx, &einoopenai.ChatModelConfig{
			APIKey:  route.APIKey,
			Model:   route.Model,
			BaseURL: route.BaseURL,
			ByAzure: route.ByAzure,
		})
		if err != nil {
			return nil, fmt.Errorf("create openai route %d (%s): %w", index+1, routeName(route, index), err)
		}
		routes = append(routes, failoverRouteModel{
			name:      routeName(route, index),
			modelName: route.Model,
			model:     chatModel,
		})
	}
	if len(routes) == 0 {
		return nil, errors.New("no OpenAI routes configured")
	}

	return &failoverChatModel{
		routes:       routes,
		routeTimeout: time.Duration(cfg.RouteTimeoutSeconds) * time.Second,
		logger:       logger,
	}, nil
}

func (m *failoverChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	var errs []string
	for index, route := range m.preferredRoutes(ctx) {
		attemptCtx, cancel, timedOut := startAttemptContext(ctx, m.routeTimeout)
		msg, err := route.model.Generate(attemptCtx, input, opts...)
		cancel()
		if err == nil {
			if index > 0 {
				m.logRouteRecovery(ctx, route.name, "generate")
			}
			return msg, nil
		}
		if ctx.Err() != nil && !timedOut.Load() {
			return nil, err
		}
		errs = append(errs, m.formatRouteError(route.name, err, timedOut.Load()))
		m.logRouteFailure(ctx, route.name, "generate", err, timedOut.Load())
	}
	return nil, errors.New(strings.Join(errs, " | "))
}

func (m *failoverChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	var errs []string
	for index, route := range m.preferredRoutes(ctx) {
		reader, firstChunk, err, timedOut := m.openStreamAttempt(ctx, route, input, opts...)
		if err == nil {
			if index > 0 {
				m.logRouteRecovery(ctx, route.name, "stream")
			}
			return wrapStreamWithFirstChunk(reader, firstChunk), nil
		}
		if ctx.Err() != nil && !timedOut {
			return nil, err
		}
		errs = append(errs, m.formatRouteError(route.name, err, timedOut))
		m.logRouteFailure(ctx, route.name, "stream", err, timedOut)
	}
	return nil, errors.New(strings.Join(errs, " | "))
}

func (m *failoverChatModel) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	routes := make([]failoverRouteModel, 0, len(m.routes))
	for _, route := range m.routes {
		bound, err := route.model.WithTools(tools)
		if err != nil {
			return nil, fmt.Errorf("bind tools for route %s: %w", route.name, err)
		}
		route.model = bound
		routes = append(routes, route)
	}
	return &failoverChatModel{
		routes:       routes,
		routeTimeout: m.routeTimeout,
		logger:       m.logger,
	}, nil
}

func (m *failoverChatModel) preferredRoutes(ctx context.Context) []failoverRouteModel {
	preferred := config.ChatPreferencesFrom(ctx).Model
	for index, route := range m.routes {
		if preferred != "" && route.modelName == preferred && index > 0 {
			routes := append([]failoverRouteModel{route}, m.routes[:index]...)
			return append(routes, m.routes[index+1:]...)
		}
		if route.modelName == preferred {
			break
		}
	}
	return m.routes
}

func (m *failoverChatModel) openStreamAttempt(ctx context.Context, route failoverRouteModel, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], *schema.Message, error, bool) {
	attemptCtx, cancel, timedOut := startAttemptContext(ctx, m.routeTimeout)
	reader, err := route.model.Stream(attemptCtx, input, opts...)
	if err != nil {
		cancel()
		return nil, nil, err, timedOut.Load()
	}

	firstChunk, recvErr := recvFirstChunk(attemptCtx, reader)
	if recvErr != nil {
		reader.Close()
		cancel()
		return nil, nil, recvErr, timedOut.Load()
	}

	return reader, firstChunk, nil, false
}

func wrapStreamWithFirstChunk(reader *schema.StreamReader[*schema.Message], firstChunk *schema.Message) *schema.StreamReader[*schema.Message] {
	out, writer := schema.Pipe[*schema.Message](1)
	go func() {
		defer writer.Close()
		defer reader.Close()

		if writer.Send(firstChunk, nil) {
			return
		}
		for {
			chunk, err := reader.Recv()
			if err != nil {
				if errors.Is(err, io.EOF) {
					return
				}
				var zero *schema.Message
				_ = writer.Send(zero, err)
				return
			}
			if writer.Send(chunk, nil) {
				return
			}
		}
	}()
	return out
}

func recvFirstChunk(ctx context.Context, reader *schema.StreamReader[*schema.Message]) (*schema.Message, error) {
	type result struct {
		chunk *schema.Message
		err   error
	}
	done := make(chan result, 1)
	go func() {
		chunk, err := reader.Recv()
		done <- result{chunk: chunk, err: err}
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res := <-done:
		return res.chunk, res.err
	}
}

func startAttemptContext(parent context.Context, timeout time.Duration) (context.Context, context.CancelFunc, *atomic.Bool) {
	ctx, cancel := context.WithCancel(parent)
	timedOut := &atomic.Bool{}
	if timeout <= 0 {
		return ctx, cancel, timedOut
	}

	timer := time.AfterFunc(timeout, func() {
		timedOut.Store(true)
		cancel()
	})

	return ctx, func() {
		timer.Stop()
		cancel()
	}, timedOut
}

func routeName(route config.OpenAIRouteConfig, index int) string {
	if strings.TrimSpace(route.Name) != "" {
		return route.Name
	}
	return fmt.Sprintf("route_%d", index+1)
}

func (m *failoverChatModel) formatRouteError(routeName string, err error, timedOut bool) string {
	if timedOut {
		return fmt.Sprintf("%s timed out after %s", routeName, m.routeTimeout)
	}
	return fmt.Sprintf("%s failed: %v", routeName, err)
}

func (m *failoverChatModel) logRouteFailure(ctx context.Context, routeName string, operation string, err error, timedOut bool) {
	if m.logger == nil {
		return
	}
	m.logger.WarnContext(ctx, "llm_route_failed",
		slog.String("route", routeName),
		slog.String("operation", operation),
		slog.Bool("timed_out", timedOut),
		slog.Any("error", err),
	)
}

func (m *failoverChatModel) logRouteRecovery(ctx context.Context, routeName string, operation string) {
	if m.logger == nil {
		return
	}
	m.logger.InfoContext(ctx, "llm_route_recovered",
		slog.String("route", routeName),
		slog.String("operation", operation),
	)
}
