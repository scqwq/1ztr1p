package database

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

/*
相比 conversation 没有从 SQL 读取再回填的逻辑
失效后，不会去sql找结果，而是重新执行，之后直到 TTL 过期前，都可以复用这条缓存
*/

type ConversationIDLookup func(ctx context.Context) (string, bool)

const defaultToolRunAttempts = 3

type ToolRuntimePolicy struct {
	MaxAttempts    int
	TimeoutPerCall time.Duration
}

func WrapToolResultCachedTools(in []tool.BaseTool, cache ToolResultCache, logger *slog.Logger, lookup ConversationIDLookup, policy ToolRuntimePolicy) []tool.BaseTool {
	if cache == nil || lookup == nil {
		return in
	}

	out := make([]tool.BaseTool, 0, len(in))
	for _, baseTool := range in {
		out = append(out, wrapToolResultCachedTool(baseTool, cache, logger, lookup, policy))
	}
	return out
}

func wrapToolResultCachedTool(baseTool tool.BaseTool, cache ToolResultCache, logger *slog.Logger, lookup ConversationIDLookup, policy ToolRuntimePolicy) tool.BaseTool {
	invokable, ok := baseTool.(tool.InvokableTool)
	if !ok {
		return baseTool
	}
	return &cachedInvokableTool{
		tool:                 invokable,
		cache:                cache,
		logger:               logger,
		conversationIDLookup: lookup,
		policy:               normalizeToolRuntimePolicy(policy),
	}
}

type cachedInvokableTool struct {
	tool                 tool.InvokableTool
	cache                ToolResultCache
	logger               *slog.Logger
	conversationIDLookup ConversationIDLookup
	policy               ToolRuntimePolicy
}

func (t *cachedInvokableTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return t.tool.Info(ctx)
}

func (t *cachedInvokableTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	conversationID, ok := t.conversationIDLookup(ctx)
	if !ok {
		return t.tool.InvokableRun(ctx, argumentsInJSON, opts...)
	}

	toolName := t.toolName(ctx)
	// Live inventory must not inherit an older conversation quote or retry outside the planner budget.
	switch toolName {
	case "get-tickets", "get-interline-tickets", "getFlightPriceByCities", "getTicketPriceCalendar", "getHotelDetail", "searchHotels":
		return t.tool.InvokableRun(ctx, argumentsInJSON, opts...)
	}
	if toolName == "" || toolName == "write_plan" || toolName == "validate_ticket_plan" || toolName == "search_direct_tickets" || toolName == "find_split_ticket_plans" {
		return t.tool.InvokableRun(ctx, argumentsInJSON, opts...)
	}

	normalizedArguments := NormalizeToolArguments(argumentsInJSON)
	cached, err := t.cache.GetByConversationToolAndArguments(ctx, conversationID, toolName, normalizedArguments)
	if err != nil {
		t.logCacheIssue(ctx, "tool_cache_lookup_failed", toolName, err)
	} else if cached != nil && strings.TrimSpace(cached.CallResult) != "" {
		if t.logger != nil {
			logAttrs := []slog.Attr{
				slog.String("tool", toolName),
				slog.String("conversation_id", conversationID),
			}
			if !cached.OK {
				logAttrs = append(logAttrs,
					slog.String("error_type", cached.ErrorType),
					slog.Int("attempt_count", cached.AttemptCount),
				)
			}
			t.logger.LogAttrs(ctx, slog.LevelInfo, "tool_cache_hit",
				logAttrs...,
			)
		}
		return cached.CallResult, nil
	}

	var (
		result      string
		runErr      error
		attemptUsed int
	)
	for attempt := 1; attempt <= t.policy.MaxAttempts; attempt++ {
		attemptUsed = attempt
		attemptCtx, cancel := context.WithCancel(ctx)
		if t.policy.TimeoutPerCall > 0 {
			attemptCtx, cancel = context.WithTimeout(ctx, t.policy.TimeoutPerCall)
		}
		result, runErr = t.tool.InvokableRun(attemptCtx, argumentsInJSON, opts...)
		cancel()
		if runErr == nil {
			break
		}
		if attempt < t.policy.MaxAttempts && t.logger != nil {
			t.logger.WarnContext(ctx, "tool_run_retrying",
				slog.String("tool", toolName),
				slog.String("conversation_id", conversationID),
				slog.Int("attempt", attempt),
				slog.Int("max_attempts", t.policy.MaxAttempts),
				slog.Any("error", runErr),
			)
		}
	}
	if runErr != nil {
		failurePayload := buildToolFailureObservation(toolName, runErr)
		if err := t.cache.Save(ctx, CachedToolCallResult{
			ConversationID: conversationID,
			ToolName:       toolName,
			ToolArguments:  normalizedArguments,
			CallResult:     failurePayload,
			OK:             false,
			ErrorType:      "tool_call_failed",
			Retryable:      true,
			AttemptCount:   attemptUsed,
			CreatedAt:      time.Now(),
		}); err != nil {
			t.logCacheIssue(ctx, "tool_cache_save_failed", toolName, err)
		}
		return failurePayload, nil
	}

	if err := t.cache.Save(ctx, CachedToolCallResult{
		ConversationID: conversationID,
		ToolName:       toolName,
		ToolArguments:  normalizedArguments,
		CallResult:     result,
		OK:             true,
		AttemptCount:   attemptUsed,
		CreatedAt:      time.Now(),
	}); err != nil {
		t.logCacheIssue(ctx, "tool_cache_save_failed", toolName, err)
	}

	return result, nil
}

func normalizeToolRuntimePolicy(policy ToolRuntimePolicy) ToolRuntimePolicy {
	if policy.MaxAttempts <= 0 {
		policy.MaxAttempts = defaultToolRunAttempts
	}
	if policy.TimeoutPerCall < 0 {
		policy.TimeoutPerCall = 0
	}
	return policy
}

func (t *cachedInvokableTool) toolName(ctx context.Context) string {
	info, err := t.tool.Info(ctx)
	if err != nil || info == nil {
		return ""
	}
	return strings.TrimSpace(info.Name)
}

func (t *cachedInvokableTool) logCacheIssue(ctx context.Context, message string, toolName string, err error) {
	if t.logger == nil {
		return
	}
	t.logger.WarnContext(ctx, message,
		slog.String("tool", toolName),
		slog.Any("error", err),
	)
}

type toolFailureObservation struct {
	OK        bool   `json:"ok"`
	ErrorType string `json:"error_type"`
	Message   string `json:"message"`
	ToolName  string `json:"tool_name,omitempty"`
	Retryable bool   `json:"retryable"`
	CreatedAt string `json:"created_at"`
	Hint      string `json:"hint"`
}

func buildToolFailureObservation(toolName string, err error) string {
	record := toolFailureObservation{
		OK:        false,
		ErrorType: "tool_call_failed",
		Message:   sanitizeToolErrorForCache(err),
		ToolName:  strings.TrimSpace(toolName),
		Retryable: true,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Hint:      "Read this error as an observation, fix invalid arguments or choose an alternate tool, then retry if the user goal still requires the tool.",
	}
	payload, marshalErr := json.Marshal(record)
	if marshalErr != nil {
		return `{"ok":false,"error_type":"tool_call_failed","message":"tool call failed","retryable":true}`
	}
	return string(payload)
}

func sanitizeToolErrorForCache(err error) string {
	if err == nil {
		return "tool call failed"
	}
	message := strings.TrimSpace(err.Error())
	if message == "" {
		return "tool call failed"
	}
	const maxLen = 500
	if len(message) <= maxLen {
		return message
	}
	return message[:maxLen] + "...[truncated]"
}
