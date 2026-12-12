package tools

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	mcpp "github.com/cloudwego/eino-ext/components/tool/mcp"
	"github.com/cloudwego/eino/components/tool"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

const (
	variFlightName      = "variflight"
	amapName            = "amap"
	rollingGoHotelName  = "rollinggo-hotel"
	rollingGoFlightName = "rollinggo-flight"
)

func New12306MCPTools(ctx context.Context) ([]tool.BaseTool, func(), error) {
	cli, err := new12306MCPClient()
	if err != nil {
		return nil, nil, err
	}
	initCtx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	return initializeMCPTools(initCtx, cli)
}

func new12306MCPClient() (*client.Client, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("resolve 12306 working directory: %w", err)
	}
	entry, err := find12306Entry(cwd)
	if err != nil {
		return nil, err
	}
	cli, err := client.NewStdioMCPClient("node", nil, entry)
	if err != nil {
		return nil, fmt.Errorf("launch 12306 MCP with Node.js: %w", err)
	}
	return cli, nil
}

// Resolve the locked dependency from either the server or repository directory.
func find12306Entry(cwd string) (string, error) {
	relative := filepath.Join("mcp", "12306", "node_modules", "12306-mcp", "build", "index.js")
	for _, base := range []string{cwd, filepath.Join(cwd, "server")} {
		entry := filepath.Join(base, relative)
		info, err := os.Stat(entry)
		if err == nil && info.Mode().IsRegular() {
			return entry, nil
		}
		if err != nil && !os.IsNotExist(err) {
			return "", fmt.Errorf("open 12306 MCP entry point: %w", err)
		}
	}
	return "", fmt.Errorf("12306 MCP entry point missing; run npm ci --prefix mcp/12306 from server")
}

func NewExternalMCPTools(ctx context.Context, cfg config.ExternalMCPConfig, logger *slog.Logger) ([]tool.BaseTool, func(), error) {
	timeout := time.Duration(cfg.MCPTimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	servers := externalMCPServers(cfg)

	allTools := make([]tool.BaseTool, 0)
	cleanups := make([]func(), 0, len(servers))
	for _, server := range servers {
		if server.url == "" {
			if logger != nil {
				logger.WarnContext(ctx, "mcp_skipped", slog.String("source", server.name), slog.String("reason", "url is empty"))
			}
			continue
		}
		if server.key == "" {
			if logger != nil {
				logger.InfoContext(ctx, "mcp_skipped", slog.String("source", server.name), slog.String("reason", "API key is empty"))
			}
			continue
		}

		mcpTools, cleanup, err := newStreamableHTTPMCPServerTools(ctx, server, timeout)
		if err != nil {
			if logger != nil {
				logger.WarnContext(ctx, "mcp_unavailable", slog.String("source", server.name), slog.Any("error", err))
			}
			continue
		}
		for _, base := range mcpTools {
			if invokable, ok := base.(tool.InvokableTool); ok {
				allTools = append(allTools, &providerTool{InvokableTool: invokable, source: server.name})
			}
		}
		if logger != nil {
			logger.InfoContext(ctx, "mcp_ready", slog.String("source", server.name), slog.Int("tools", len(mcpTools)))
		}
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

type externalMCPServer struct {
	name string
	url  string
	key  string
}

func externalMCPServers(cfg config.ExternalMCPConfig) []externalMCPServer {
	return []externalMCPServer{
		{name: rollingGoHotelName, url: strings.TrimSpace(cfg.RollingGoHotelMCPURL), key: strings.TrimSpace(cfg.RollingGoKey)},
		{name: rollingGoFlightName, url: strings.TrimSpace(cfg.RollingGoFlightMCPURL), key: strings.TrimSpace(cfg.RollingGoFlightKey)},
		{name: variFlightName, url: strings.TrimSpace(cfg.VariFlightMCPURL), key: strings.TrimSpace(cfg.VariFlightAPIKey)},
		{name: amapName, url: strings.TrimSpace(cfg.AmapMCPURL), key: strings.TrimSpace(cfg.AmapMapsAPIKey)},
	}
}

type mcpHTTPTransport struct {
	authHeader string
	authValue  string
	amapKey    string
	lastStatus atomic.Int32
}

func (t *mcpHTTPTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Apply credentials to every MCP request, including session cleanup.
	req = req.Clone(req.Context())
	if t.authHeader != "" {
		req.Header.Set(t.authHeader, t.authValue)
	}
	if t.amapKey != "" {
		// Keep the key out of the URL seen by the MCP client and http.Client errors.
		query := req.URL.Query()
		query.Set("key", t.amapKey)
		req.URL.RawQuery = query.Encode()
	}
	resp, err := http.DefaultTransport.RoundTrip(req)
	if resp != nil && req.Method == http.MethodPost && resp.StatusCode >= 400 {
		t.lastStatus.Store(int32(resp.StatusCode))
	}
	return resp, err
}

func newStreamableHTTPMCPServerTools(ctx context.Context, server externalMCPServer, timeout time.Duration) ([]tool.BaseTool, func(), error) {
	endpoint, err := url.Parse(server.url)
	if err != nil || endpoint.Host == "" || endpoint.User != nil ||
		(endpoint.Scheme != "https" && endpoint.Scheme != "http") {
		return nil, nil, fmt.Errorf("%s MCP URL is invalid", server.name)
	}
	httpTransport := &mcpHTTPTransport{}
	switch server.name {
	case variFlightName:
		httpTransport.authHeader = "X-API-Key"
		httpTransport.authValue = server.key
	case amapName:
		httpTransport.amapKey = server.key
	default:
		httpTransport.authHeader = "Authorization"
		httpTransport.authValue = "Bearer " + server.key
	}
	httpClient := &http.Client{
		Timeout:   timeout,
		Transport: httpTransport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	cli, err := client.NewStreamableHttpClient(
		endpoint.String(),
		transport.WithHTTPBasicClient(httpClient),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("create %s MCP client: %w", server.name, err)
	}
	initCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	registered, cleanup, err := initializeMCPTools(initCtx, cli)
	if err == nil {
		return registered, cleanup, nil
	}
	if status := httpTransport.lastStatus.Load(); status != 0 {
		return nil, nil, fmt.Errorf("%s MCP returned HTTP %d during setup", server.name, status)
	}
	message := strings.NewReplacer(server.key, "[redacted]", url.QueryEscape(server.key), "[redacted]").Replace(err.Error())
	return nil, nil, fmt.Errorf("%s MCP setup failed: %s", server.name, message)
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
		return nil, nil, fmt.Errorf("initialize MCP client: %w", err)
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
