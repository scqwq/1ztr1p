package database

import (
	"context"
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

func WrapToolResultCachedTools(in []tool.BaseTool, cache ToolResultCache, logger *slog.Logger, lookup ConversationIDLookup) []tool.BaseTool {
	if cache == nil || lookup == nil {
		return in
	}

	out := make([]tool.BaseTool, 0, len(in))
	for _, baseTool := range in {
		out = append(out, wrapToolResultCachedTool(baseTool, cache, logger, lookup))
	}
	return out
}

func wrapToolResultCachedTool(baseTool tool.BaseTool, cache ToolResultCache, logger *slog.Logger, lookup ConversationIDLookup) tool.BaseTool {
	invokable, ok := baseTool.(tool.InvokableTool)
	if !ok {
		return baseTool
	}
	return &cachedInvokableTool{
		tool:                 invokable,
		cache:                cache,
		logger:               logger,
		conversationIDLookup: lookup,
	}
}

type cachedInvokableTool struct {
	tool                 tool.InvokableTool
	cache                ToolResultCache
	logger               *slog.Logger
	conversationIDLookup ConversationIDLookup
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
	if toolName == "" {
		return t.tool.InvokableRun(ctx, argumentsInJSON, opts...)
	}

	normalizedArguments := NormalizeToolArguments(argumentsInJSON)
	cached, err := t.cache.GetByConversationToolAndArguments(ctx, conversationID, toolName, normalizedArguments)
	if err != nil {
		t.logCacheIssue(ctx, "tool_cache_lookup_failed", toolName, err)
	} else if cached != nil && strings.TrimSpace(cached.CallResult) != "" {
		if t.logger != nil {
			t.logger.InfoContext(ctx, "tool_cache_hit",
				slog.String("tool", toolName),
				slog.String("conversation_id", conversationID),
			)
		}
		return cached.CallResult, nil
	}

	result, err := t.tool.InvokableRun(ctx, argumentsInJSON, opts...)
	if err != nil {
		return "", err
	}

	if err := t.cache.Save(ctx, CachedToolCallResult{
		ConversationID: conversationID,
		ToolName:       toolName,
		ToolArguments:  normalizedArguments,
		CallResult:     result,
		CreatedAt:      time.Now(),
	}); err != nil {
		t.logCacheIssue(ctx, "tool_cache_save_failed", toolName, err)
	}

	return result, nil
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
