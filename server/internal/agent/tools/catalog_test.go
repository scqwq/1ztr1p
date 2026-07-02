package tools

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type catalogFakeTool struct {
	name string
}

func (f catalogFakeTool) Info(context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{Name: f.name, Desc: "fake catalog tool"}, nil
}

func (f catalogFakeTool) InvokableRun(context.Context, string, ...tool.Option) (string, error) {
	return `{"ok":true}`, nil
}

func TestToolsCatalogSkipsModelScopeWhenTokenEmpty(t *testing.T) {
	original12306 := new12306MCPTools
	originalModelScope := newModelScopeMCPTools
	modelScopeCalled := false
	new12306MCPTools = func(context.Context) ([]tool.BaseTool, func(), error) {
		return nil, func() {}, nil
	}
	newModelScopeMCPTools = func(context.Context, config.ModelScopeConfig, *slog.Logger) ([]tool.BaseTool, func(), error) {
		modelScopeCalled = true
		return nil, func() {}, nil
	}
	defer func() {
		new12306MCPTools = original12306
		newModelScopeMCPTools = originalModelScope
	}()

	catalog, cleanup, err := ToolsCatalog(nil, config.AgentConfig{}, config.ModelScopeConfig{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("ToolsCatalog() error = %v", err)
	}
	defer cleanup()
	if !modelScopeCalled {
		t.Fatal("newModelScopeMCPTools was not called")
	}
	if len(catalog) != 9 {
		t.Fatalf("len(catalog) = %d, want 9 base tools", len(catalog))
	}
	if countToolsByName(t, catalog, GenUIToolName) != 1 {
		t.Fatalf("%s should be registered exactly once", GenUIToolName)
	}
	if countToolsByName(t, catalog, JSONOutputToolName) != 1 {
		t.Fatalf("%s should be registered exactly once", JSONOutputToolName)
	}
}

func TestNewModelScopeMCPToolsSkipsWhenTokenEmpty(t *testing.T) {
	mcpTools, cleanup, err := NewModelScopeMCPTools(context.Background(), config.ModelScopeConfig{
		RollingGoHotelMCPURL:  "https://example.com/rollinggo/mcp",
		RollingGoFlightMCPURL: "https://example.com/rollinggo/flight",
		VariFlightMCPURL:      "https://example.com/variflight/mcp",
		AmapMCPURL:            "https://example.com/amap/mcp",
		MCPTimeoutSeconds:     1,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("NewModelScopeMCPTools() error = %v", err)
	}
	if cleanup == nil {
		t.Fatal("cleanup is nil")
	}
	defer cleanup()
	if len(mcpTools) != 0 {
		t.Fatalf("len(mcpTools) = %d, want 0", len(mcpTools))
	}
}

func TestNewModelScopeMCPToolsSkipsRollingGoWhenKeyEmpty(t *testing.T) {
	mcpTools, cleanup, err := NewModelScopeMCPTools(context.Background(), config.ModelScopeConfig{
		Token:                 "modelscope-token",
		RollingGoHotelMCPURL:  "https://mcp.rollinggo.cn/mcp",
		RollingGoFlightMCPURL: "https://mcp.rollinggo.cn/mcp/flight",
		VariFlightMCPURL:      "",
		AmapMCPURL:            "",
		MCPTimeoutSeconds:     1,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("NewModelScopeMCPTools() error = %v", err)
	}
	if cleanup == nil {
		t.Fatal("cleanup is nil")
	}
	defer cleanup()
	if len(mcpTools) != 0 {
		t.Fatalf("len(mcpTools) = %d, want 0", len(mcpTools))
	}
}

func TestGenUIToolValidatesA2UIMessage(t *testing.T) {
	baseTool, err := NewGenUITool()
	if err != nil {
		t.Fatalf("NewGenUITool() error = %v", err)
	}
	result, err := baseTool.InvokableRun(context.Background(), `{"version":"v0.9","createSurface":{"surfaceId":"route","catalogId":"com.1ztrip.travel_catalog"}}`)
	if err != nil {
		t.Fatalf("InvokableRun() error = %v", err)
	}
	if !strings.Contains(result, `"rendered":true`) {
		t.Fatalf("result missing rendered flag: %s", result)
	}
	if _, err := baseTool.InvokableRun(context.Background(), `{"version":"v0.9"}`); err == nil {
		t.Fatal("InvokableRun() error is nil for missing A2UI action")
	}
}

func countToolsByName(t *testing.T, catalog []tool.BaseTool, name string) int {
	t.Helper()
	count := 0
	for _, baseTool := range catalog {
		info, err := baseTool.Info(context.Background())
		if err == nil && info != nil && info.Name == name {
			count++
		}
	}
	return count
}

func TestToolsCatalogAppendsModelScopeTools(t *testing.T) {
	original12306 := new12306MCPTools
	originalModelScope := newModelScopeMCPTools
	new12306MCPTools = func(context.Context) ([]tool.BaseTool, func(), error) {
		return nil, func() {}, nil
	}
	newModelScopeMCPTools = func(context.Context, config.ModelScopeConfig, *slog.Logger) ([]tool.BaseTool, func(), error) {
		return []tool.BaseTool{catalogFakeTool{name: "modelscope-tool"}}, func() {}, nil
	}
	defer func() {
		new12306MCPTools = original12306
		newModelScopeMCPTools = originalModelScope
	}()

	catalog, cleanup, err := ToolsCatalog(nil, config.AgentConfig{}, config.ModelScopeConfig{Token: "test-token"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("ToolsCatalog() error = %v", err)
	}
	defer cleanup()

	found := false
	for _, baseTool := range catalog {
		info, err := baseTool.Info(context.Background())
		if err != nil || info == nil || info.Name != "modelscope-tool" {
			continue
		}
		found = true
		invokable, ok := baseTool.(tool.InvokableTool)
		if !ok {
			t.Fatal("modelscope tool does not implement InvokableTool after wrapping")
		}
		result, err := invokable.InvokableRun(context.Background(), `{}`)
		if err != nil {
			t.Fatalf("InvokableRun() error = %v", err)
		}
		if result != `{"ok":true}` {
			t.Fatalf("InvokableRun() result = %q", result)
		}
	}
	if !found {
		t.Fatal("modelscope tool was not registered")
	}
}

func TestToolsCatalogSkipsDuplicateToolNames(t *testing.T) {
	original12306 := new12306MCPTools
	originalModelScope := newModelScopeMCPTools
	new12306MCPTools = func(context.Context) ([]tool.BaseTool, func(), error) {
		return []tool.BaseTool{catalogFakeTool{name: "shared-tool"}}, func() {}, nil
	}
	newModelScopeMCPTools = func(context.Context, config.ModelScopeConfig, *slog.Logger) ([]tool.BaseTool, func(), error) {
		return []tool.BaseTool{catalogFakeTool{name: "shared-tool"}}, func() {}, nil
	}
	defer func() {
		new12306MCPTools = original12306
		newModelScopeMCPTools = originalModelScope
	}()

	catalog, cleanup, err := ToolsCatalog(nil, config.AgentConfig{}, config.ModelScopeConfig{Token: "test-token"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("ToolsCatalog() error = %v", err)
	}
	defer cleanup()

	count := 0
	for _, baseTool := range catalog {
		info, err := baseTool.Info(context.Background())
		if err == nil && info != nil && info.Name == "shared-tool" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("shared-tool count = %d, want 1", count)
	}
}
