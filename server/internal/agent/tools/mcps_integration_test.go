package tools

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
)

func TestModelScopeMCPToolsIntegration(t *testing.T) {
	if os.Getenv("MODELSCOPE_MCP_INTEGRATION") != "1" {
		t.Skip("set MODELSCOPE_MCP_INTEGRATION=1 to run ModelScope MCP integration test")
	}
	if err := config.LoadEnv(); err != nil {
		t.Fatalf("LoadEnv() error = %v", err)
	}
	cfg := config.ModelScopeConfig{
		Token:                 os.Getenv("MODELSCOPE_TOKEN"),
		RollingGoKey:          os.Getenv("ROLLINGGO_KEY"),
		RollingGoHotelMCPURL:  envOrDefaultForTest("ROLLINGGO_HOTEL_MCP_URL", "https://mcp.rollinggo.cn/mcp"),
		RollingGoFlightMCPURL: envOrDefaultForTest("ROLLINGGO_FLIGHT_MCP_URL", "https://mcp.rollinggo.cn/mcp/flight"),
		VariFlightMCPURL:      os.Getenv("VARIFLIGHT_URL"),
		AmapMCPURL:            os.Getenv("AMAP_URL"),
		MCPTimeoutSeconds:     30,
	}
	if cfg.Token == "" {
		t.Fatal("MODELSCOPE_TOKEN is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	mcpTools, cleanup, err := NewModelScopeMCPTools(ctx, cfg, slog.Default())
	if err != nil {
		t.Fatalf("NewModelScopeMCPTools() error = %v", err)
	}
	defer cleanup()
	if len(mcpTools) == 0 {
		t.Fatal("NewModelScopeMCPTools() returned no tools")
	}
}

func envOrDefaultForTest(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
