package tools

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	mcpp "github.com/cloudwego/eino-ext/components/tool/mcp"
	"github.com/cloudwego/eino/components/tool"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

const (
	modelScopeVariFlightName = "variflight"
	modelScopeAmapName       = "amap"
	rollingGoHotelName       = "rollinggo-hotel"
	rollingGoFlightName      = "rollinggo-flight"
)

func New12306MCPTools(ctx context.Context) ([]tool.BaseTool, func(), error) {
	cli, err := new12306MCPClient()
	if err != nil {
		return nil, nil, err
	}
	initCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return initializeMCPTools(initCtx, cli)
}

func new12306MCPClient() (*client.Client, error) {
	entry, err := filepath.Abs(filepath.Join("mcp", "12306", "node_modules", "12306-mcp", "build", "index.js"))
	if err != nil {
		return nil, fmt.Errorf("resolve 12306 MCP entry point: %w", err)
	}
	info, err := os.Stat(entry)
	if err != nil {
		return nil, fmt.Errorf("open 12306 MCP entry point (run npm ci --prefix mcp/12306 from server): %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("12306 MCP entry point is not a regular file: %s", entry)
	}
	cli, err := client.NewStdioMCPClient("node", nil, entry)
	if err != nil {
		return nil, fmt.Errorf("launch 12306 MCP with Node.js: %w", err)
	}
	return cli, nil
}

func NewModelScopeMCPTools(ctx context.Context, cfg config.ModelScopeConfig, logger *slog.Logger) ([]tool.BaseTool, func(), error) {
	timeout := time.Duration(cfg.MCPTimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	servers := []struct {
		name  string
		url   string
		token string
	}{
		{name: rollingGoHotelName, url: strings.TrimSpace(cfg.RollingGoHotelMCPURL), token: strings.TrimSpace(cfg.RollingGoKey)},
		{name: rollingGoFlightName, url: strings.TrimSpace(cfg.RollingGoFlightMCPURL), token: strings.TrimSpace(cfg.RollingGoKey)},
		{name: modelScopeVariFlightName, url: strings.TrimSpace(cfg.VariFlightMCPURL), token: strings.TrimSpace(cfg.Token)},
		{name: modelScopeAmapName, url: strings.TrimSpace(cfg.AmapMCPURL), token: strings.TrimSpace(cfg.Token)},
	}

	allTools := make([]tool.BaseTool, 0)
	cleanups := make([]func(), 0, len(servers))
	for _, server := range servers {
		if server.url == "" {
			if logger != nil {
				logger.WarnContext(ctx, "mcp_skipped", slog.String("source", server.name), slog.String("reason", "url is empty"))
			}
			continue
		}
		if server.token == "" {
			if logger != nil {
				logger.WarnContext(ctx, "mcp_skipped", slog.String("source", server.name), slog.String("reason", "token is empty"))
			}
			continue
		}

		mcpTools, cleanup, err := newStreamableHTTPMCPServerTools(ctx, server.name, server.url, server.token, timeout)
		if err != nil {
			if logger != nil {
				logger.WarnContext(ctx, "mcp_unavailable", slog.String("source", server.name), slog.Any("error", err))
			}
			continue
		}
		allTools = append(allTools, mcpTools...)
		if cleanup != nil {
			cleanups = append(cleanups, cleanup)
		}
	}

	return allTools, func() {
		for _, cleanup := range cleanups {
			cleanup()
		}
	}, nil
}

func newStreamableHTTPMCPServerTools(ctx context.Context, name string, url string, token string, timeout time.Duration) ([]tool.BaseTool, func(), error) {
	cli, err := client.NewStreamableHttpClient(
		url,
		transport.WithHTTPHeaders(map[string]string{
			"Authorization": "Bearer " + token,
		}),
		transport.WithHTTPTimeout(timeout),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("create %s streamable http mcp client: %w", name, err)
	}
	return initializeMCPTools(ctx, cli)
}

func initializeMCPTools(ctx context.Context, cli *client.Client) ([]tool.BaseTool, func(), error) {
	if err := cli.Start(ctx); err != nil {
		return nil, nil, fmt.Errorf("start mcp client: %w", err)
	}

	initReq := mcp.InitializeRequest{}
	initReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initReq.Params.ClientInfo = mcp.Implementation{
		Name:    "1zTrip-server",
		Version: "0.0.1",
	}

	if _, err := cli.Initialize(ctx, initReq); err != nil {
		_ = cli.Close()
		return nil, nil, fmt.Errorf("initialize stdio mcp client: %w", err)
	}

	tools, err := mcpp.GetTools(ctx, &mcpp.Config{Cli: cli})
	if err != nil {
		_ = cli.Close()
		return nil, nil, fmt.Errorf("get mcp tools: %w", err)
	}

	return tools, func() {
		_ = cli.Close()
	}, nil
}
