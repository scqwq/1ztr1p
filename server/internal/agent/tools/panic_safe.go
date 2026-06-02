package tools

import (
	"context"
	"errors"
	"log/slog"
	"runtime/debug"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

func wrapPanicSafeTools(in []tool.BaseTool, logger *slog.Logger) []tool.BaseTool {
	out := make([]tool.BaseTool, 0, len(in))
	for _, baseTool := range in {
		out = append(out, wrapPanicSafeTool(baseTool, logger))
	}
	return out
}

func wrapPanicSafeTool(baseTool tool.BaseTool, logger *slog.Logger) tool.BaseTool {
	invokable, ok := baseTool.(tool.InvokableTool)
	if !ok {
		if logger != nil {
			logger.Warn("tool_panic_wrapper_skipped", slog.String("reason", "unsupported tool interface"))
		}
		return baseTool
	}
	return &panicSafeInvokableTool{
		tool:   invokable,
		logger: logger,
	}
}

type panicSafeInvokableTool struct {
	tool   tool.InvokableTool
	logger *slog.Logger
}

func (t *panicSafeInvokableTool) Info(ctx context.Context) (info *schema.ToolInfo, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			t.logPanic(ctx, "tool_info_panic_recovered", "", recovered)
			info = nil
			err = errorsFromPanic("tool info failed")
		}
	}()
	return t.tool.Info(ctx)
}

func (t *panicSafeInvokableTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (result string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			toolName := t.toolName(ctx)
			t.logPanic(ctx, "tool_run_panic_recovered", toolName, recovered)
			result = ""
			err = errorsFromPanic("tool invocation failed")
		}
	}()
	return t.tool.InvokableRun(ctx, argumentsInJSON, opts...)
}

func (t *panicSafeInvokableTool) toolName(ctx context.Context) (name string) {
	defer func() {
		if recover() != nil {
			name = ""
		}
	}()
	info, err := t.tool.Info(ctx)
	if err != nil || info == nil {
		return ""
	}
	return info.Name
}

func (t *panicSafeInvokableTool) logPanic(ctx context.Context, message string, toolName string, recovered any) {
	if t.logger == nil {
		return
	}
	attrs := []slog.Attr{
		slog.Any("panic", recovered),
		slog.String("stack", string(debug.Stack())),
	}
	if toolName != "" {
		attrs = append(attrs, slog.String("tool", toolName))
	}
	t.logger.LogAttrs(ctx, slog.LevelError, message, attrs...)
}

func errorsFromPanic(message string) error {
	return errors.New(message)
}
