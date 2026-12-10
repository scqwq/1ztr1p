package tools

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/cloudwego/eino/components/tool"
)

func Test12306MCPTicketSearchIntegration(t *testing.T) {
	if os.Getenv("RAIL_MCP_INTEGRATION") != "1" {
		t.Skip("set RAIL_MCP_INTEGRATION=1 to query 12306")
	}
	t.Chdir(filepath.Join("..", "..", ".."))
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	catalog, cleanup, err := New12306MCPTools(ctx)
	if err != nil {
		t.Fatalf("launch 12306 MCP: %v", err)
	}
	defer cleanup()
	t.Logf("12306 MCP initialized and exposed %d tools", len(catalog))

	var search tool.InvokableTool
	for _, item := range catalog {
		if toolInfoName(ctx, item) == "get-tickets" {
			search, _ = item.(tool.InvokableTool)
			break
		}
	}
	if search == nil {
		t.Fatal("12306 MCP did not register an invokable get-tickets tool")
	}

	china := time.FixedZone("CST", 8*60*60)
	date := time.Now().In(china).AddDate(0, 0, 1).Format(time.DateOnly)
	args, err := json.Marshal(map[string]any{
		"date": date, "fromStation": "VNP", "toStation": "AOH",
		"trainFilterFlags": "G", "limitedNum": 3, "format": "json",
	})
	if err != nil {
		t.Fatal(err)
	}
	reply, err := search.InvokableRun(ctx, string(args))
	if err != nil {
		t.Fatalf("query %s from Beijing South to Shanghai Hongqiao: %v", date, err)
	}
	var envelope struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal([]byte(reply), &envelope); err != nil {
		t.Fatalf("decode MCP response: %v", err)
	}
	payload := ""
	for _, item := range envelope.Content {
		if item.Type == "text" {
			payload = strings.TrimSpace(item.Text)
			break
		}
	}
	var tickets []struct {
		Train     string `json:"start_train_code"`
		Departure string `json:"start_time"`
	}
	if err := json.Unmarshal([]byte(payload), &tickets); err != nil {
		t.Fatalf("decode ticket response: %v, returned %.250s", err, payload)
	}
	if len(tickets) == 0 || tickets[0].Train == "" || tickets[0].Departure == "" {
		t.Fatalf("no usable train result for %s", date)
	}
	t.Logf("12306 returned %d trains for %s; first train %s at %s",
		len(tickets), date, tickets[0].Train, tickets[0].Departure)
}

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
