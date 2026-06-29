package tools

import (
	"context"
	"log/slog"
	"strings"

	agentmemory "github.com/aimmetal-tech/1ztrip/server/internal/agent/memory"
	"github.com/aimmetal-tech/1ztrip/server/internal/database"
	"github.com/cloudwego/eino/components/tool"
)

var new12306MCPTools = New12306MCPTools

func ToolsCatalog(cache database.ToolResultCache, logger *slog.Logger) ([]tool.BaseTool, func(), error) {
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

	baseTools := []tool.BaseTool{citySearchTool, weatherTool, weatherForecastTool}

	mcpTools, cleanup, err := new12306MCPTools(context.Background())
	if err != nil {
		if logger != nil {
			logger.Warn("optional_mcp_tools_unavailable", slog.Any("error", err))
		}
		mcpTools = nil
		cleanup = func() {}
	}
	if cleanup == nil {
		cleanup = func() {}
	}

	toolsCatalog := make([]tool.BaseTool, 0, len(baseTools)+len(mcpTools))
	toolsCatalog = append(toolsCatalog, baseTools...)
	toolsCatalog = append(toolsCatalog, mcpTools...)
	toolsCatalog = database.WrapToolResultCachedTools(toolsCatalog, cache, logger, conversationIDFromContext)
	return wrapPanicSafeTools(toolsCatalog, logger), cleanup, nil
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
