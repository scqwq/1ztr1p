package tools

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

func wrapToolErrorRecordTools(in []tool.BaseTool, logger *slog.Logger) []tool.BaseTool {
	out := make([]tool.BaseTool, 0, len(in))
	for _, baseTool := range in {
		out = append(out, wrapToolErrorRecordTool(baseTool, logger))
	}
	return out
}

func wrapToolErrorRecordTool(baseTool tool.BaseTool, logger *slog.Logger) tool.BaseTool {
	invokable, ok := baseTool.(tool.InvokableTool)
	if !ok {
		return baseTool
	}
	return &errorRecordInvokableTool{
		tool:   invokable,
		logger: logger,
	}
}

type errorRecordInvokableTool struct {
	tool   tool.InvokableTool
	logger *slog.Logger
}

type toolErrorRecord struct {
	OK        bool   `json:"ok"`
	ErrorType string `json:"error_type"`
	Message   string `json:"message"`
	ToolName  string `json:"tool_name,omitempty"`
	Retryable bool   `json:"retryable"`
	CreatedAt string `json:"created_at"`
	Hint      string `json:"hint"`
}

func (t *errorRecordInvokableTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return t.tool.Info(ctx)
}

func (t *errorRecordInvokableTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	result, err := t.tool.InvokableRun(ctx, argumentsInJSON, opts...)
	if err == nil {
		return result, nil
	}

	toolName := t.toolName(ctx)
	if t.logger != nil {
		t.logger.WarnContext(ctx, "tool_call_failed_recorded",
			slog.String("tool", toolName),
			slog.Any("error", err),
		)
	}

	record := toolErrorRecord{
		OK:        false,
		ErrorType: "tool_call_failed",
		Message:   sanitizeToolError(err.Error()),
		ToolName:  toolName,
		Retryable: true,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Hint:      "Read this error as an observation, fix invalid arguments or choose an alternate tool, then retry if the user goal still requires the tool.",
	}
	payload, marshalErr := json.Marshal(record)
	if marshalErr != nil {
		return `{"ok":false,"error_type":"tool_call_failed","message":"tool call failed","retryable":true}`, nil
	}
	return string(payload), nil
}

func (t *errorRecordInvokableTool) toolName(ctx context.Context) string {
	info, err := t.tool.Info(ctx)
	if err != nil || info == nil {
		return ""
	}
	return strings.TrimSpace(info.Name)
}

func sanitizeToolError(message string) string {
	message = strings.TrimSpace(message)
	if message == "" {
		return "tool call failed"
	}
	const maxLen = 500
	if len(message) <= maxLen {
		return message
	}
	return message[:maxLen] + "...[truncated]"
}
