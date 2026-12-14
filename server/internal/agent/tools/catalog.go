package tools

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	agentmemory "github.com/aimmetal-tech/1ztrip/server/internal/agent/memory"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/database"
	"github.com/cloudwego/eino/components/tool"
)

var new12306MCPTools = New12306MCPTools
var newExternalMCPTools = NewExternalMCPTools

func ToolsCatalog(cache database.ToolResultCache, agentCfg config.AgentConfig, externalCfg config.ExternalMCPConfig, logger *slog.Logger) ([]tool.BaseTool, func(), error) {
	citySearchTool, err := NewCityInfoTool()
	if err != nil {
		return nil, nil, err
	}
	weatherTool, err := NewGetWeatherTool()
	if err != nil {
		return nil, nil, err
	}
	weatherForecastTool, err := NewWeatherForecastTool()
	if err != nil {
		return nil, nil, err
	}
	writePlanTool, err := NewWritePlanTool()
	if err != nil {
		return nil, nil, err
	}
	searchDirectTicketsTool, err := NewSearchDirectTicketsTool()
	if err != nil {
		return nil, nil, err
	}
	findSplitTicketPlansTool, err := NewFindSplitTicketPlansTool()
	if err != nil {
		return nil, nil, err
	}
	validateTicketPlanTool, err := NewValidateTicketPlanTool()
	if err != nil {
		return nil, nil, err
	}
	genUITool, err := NewGenUITool()
	if err != nil {
		return nil, nil, err
	}
	jsonOutputTool, err := NewJSONOutputTool()
	if err != nil {
		return nil, nil, err
	}

	baseTools := []tool.BaseTool{
		citySearchTool,
		weatherTool,
		weatherForecastTool,
		writePlanTool,
		searchDirectTicketsTool,
		findSplitTicketPlansTool,
		validateTicketPlanTool,
		genUITool,
		jsonOutputTool,
	}

	mcpTools, cleanup, err := new12306MCPTools(context.Background())
	if err != nil {
		if logger != nil {
			logger.Warn("optional_mcp_tools_unavailable", slog.String("source", "12306"), slog.Any("error", err))
		}
		mcpTools = nil
		cleanup = func() {}
	} else if logger != nil {
		logger.Info("rail_mcp_ready", slog.Int("tools", len(mcpTools)))
	}
	if cleanup == nil {
		cleanup = func() {}
	}
	externalTools, externalCleanup, err := newExternalMCPTools(context.Background(), externalCfg, logger)
	if err != nil {
		if logger != nil {
			logger.Warn("optional_mcp_tools_unavailable", slog.String("source", "external"), slog.Any("error", err))
		}
		externalTools = nil
		externalCleanup = func() {}
	}
	if externalCleanup == nil {
		externalCleanup = func() {}
	}
	cleanupAll := func() {
		cleanup()
		externalCleanup()
	}

	toolsCatalog := make([]tool.BaseTool, 0, len(baseTools)+len(mcpTools)+len(externalTools))
	toolsCatalog = appendUniqueTools(context.Background(), toolsCatalog, baseTools, logger)
	toolsCatalog = appendUniqueTools(context.Background(), toolsCatalog, mcpTools, logger)
	// Check provider identity before deduplicating names or sharing tools with the Go planner.
	externalTools = slices.DeleteFunc(externalTools, func(t tool.BaseTool) bool { return !allowedTool("chat", t) })
	toolsCatalog = appendUniqueTools(context.Background(), toolsCatalog, externalTools, logger)
	sources := make([]string, len(toolsCatalog))
	for i, t := range toolsCatalog {
		if provider, ok := t.(*providerTool); ok {
			sources[i] = provider.source
		}
	}
	toolsCatalog = database.WrapToolResultCachedTools(toolsCatalog, cache, logger, conversationIDFromContext, database.ToolRuntimePolicy{
		MaxAttempts:    agentCfg.ToolMaxAttempts,
		TimeoutPerCall: time.Duration(agentCfg.ToolTimeoutSeconds) * time.Second,
	})
	toolsCatalog = wrapPanicSafeTools(toolsCatalog, logger)
	toolsCatalog = wrapToolErrorRecordTools(toolsCatalog, logger)
	for i, source := range sources {
		if source != "" {
			toolsCatalog[i] = &providerTool{InvokableTool: toolsCatalog[i].(tool.InvokableTool), source: source}
		}
	}
	return toolsCatalog, cleanupAll, nil
}

func appendUniqueTools(ctx context.Context, dst []tool.BaseTool, candidates []tool.BaseTool, logger *slog.Logger) []tool.BaseTool {
	seen := make(map[string]struct{}, len(dst)+len(candidates))
	for _, baseTool := range dst {
		name := toolInfoName(ctx, baseTool)
		if name != "" {
			seen[name] = struct{}{}
		}
	}
	for _, candidate := range candidates {
		name := toolInfoName(ctx, candidate)
		if name != "" {
			if _, ok := seen[name]; ok {
				if logger != nil {
					logger.Warn("duplicate_tool_skipped", slog.String("tool", name))
				}
				continue
			}
			seen[name] = struct{}{}
		}
		dst = append(dst, candidate)
	}
	return dst
}

func toolInfoName(ctx context.Context, baseTool tool.BaseTool) string {
	if baseTool == nil {
		return ""
	}
	info, err := baseTool.Info(ctx)
	if err != nil || info == nil {
		return ""
	}
	return strings.TrimSpace(info.Name)
}

func conversationIDFromContext(ctx context.Context) (string, bool) {
	session, ok := agentmemory.SessionFromContext(ctx)
	if !ok || session == nil {
		return "", false
	}
	conversationID := strings.TrimSpace(session.ID.String())
	if conversationID == "" {
		return "", false
	}
	return conversationID, true
}
