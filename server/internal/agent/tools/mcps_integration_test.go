package tools

import (
	"context"
	"encoding/json"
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

func TestExternalMCPToolsIntegration(t *testing.T) {
	if os.Getenv("EXTERNAL_MCP_INTEGRATION") != "1" {
		t.Skip("set EXTERNAL_MCP_INTEGRATION=1 to test the configured external MCP services")
	}
	t.Chdir(filepath.Join("..", "..", ".."))
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load configuration: %v", err)
	}
	timeout := time.Duration(cfg.ExternalMCP.MCPTimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	for _, server := range externalMCPServers(cfg.ExternalMCP) {
		t.Run(server.name, func(t *testing.T) {
			if server.url == "" || server.key == "" {
				t.Skip("MCP URL or API key is missing")
			}
			catalog, cleanup, err := newStreamableHTTPMCPServerTools(context.Background(), server, timeout)
			if err != nil {
				t.Fatal(err)
			}
			defer cleanup()
			if len(catalog) == 0 {
				t.Fatal("no tools were registered")
			}
			t.Logf("%d tools registered", len(catalog))
		})
	}
}

func TestFind12306EntryFromServerAndRepository(t *testing.T) {
	root := t.TempDir()
	server := filepath.Join(root, "server")
	entry := filepath.Join(server, "mcp", "12306", "node_modules", "12306-mcp", "build", "index.js")
	if err := os.MkdirAll(filepath.Dir(entry), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, []byte("// test entry"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, cwd := range []string{root, server} {
		got, err := find12306Entry(cwd)
		if err != nil || got != entry {
			t.Fatalf("entry from %s = %q, err=%v", cwd, got, err)
		}
	}
}
