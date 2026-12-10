package tools

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type panicTool struct {
	panicInfo bool
	panicRun  bool
	runErr    error
}

func (p panicTool) Info(context.Context) (*schema.ToolInfo, error) {
	if p.panicInfo {
		panic("info exploded")
	}
	return &schema.ToolInfo{Name: "panic-tool", Desc: "test panic tool"}, nil
}

func (p panicTool) InvokableRun(context.Context, string, ...tool.Option) (string, error) {
	if p.panicRun {
		panic("run exploded")
	}
	if p.runErr != nil {
		return "", p.runErr
	}
	return "ok", nil
}

func TestPanicSafeInvokableToolRecoversInfoPanic(t *testing.T) {
	wrapped := wrapPanicSafeTool(panicTool{panicInfo: true}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	_, err := wrapped.Info(context.Background())
	if err == nil {
		t.Fatal("Info() error is nil")
	}
	if !strings.Contains(err.Error(), "tool info failed") {
		t.Fatalf("Info() error = %q, want tool info failed", err.Error())
	}
	if strings.Contains(err.Error(), "info exploded") {
		t.Fatalf("panic detail leaked in error: %v", err)
	}
}

func TestPanicSafeInvokableToolRecoversRunPanic(t *testing.T) {
	wrapped := wrapPanicSafeTool(panicTool{panicRun: true}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	invokable, ok := wrapped.(tool.InvokableTool)
	if !ok {
		t.Fatal("wrapped tool does not implement InvokableTool")
	}

	_, err := invokable.InvokableRun(context.Background(), `{}`)
	if err == nil {
		t.Fatal("InvokableRun() error is nil")
	}
	if !strings.Contains(err.Error(), "tool invocation failed") {
		t.Fatalf("InvokableRun() error = %q, want tool invocation failed", err.Error())
	}
	if strings.Contains(err.Error(), "run exploded") {
		t.Fatalf("panic detail leaked in error: %v", err)
	}
}

func TestToolsCatalogFallsBackWhenMCPFails(t *testing.T) {
	original := new12306MCPTools
	new12306MCPTools = func(context.Context) ([]tool.BaseTool, func(), error) {
		return nil, nil, errors.New("mcp unavailable")
	}
	defer func() {
		new12306MCPTools = original
	}()

	catalog, cleanup, err := ToolsCatalog(nil, config.AgentConfig{}, config.ExternalMCPConfig{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("ToolsCatalog() error = %v", err)
	}
	if cleanup == nil {
		t.Fatal("cleanup is nil")
	}
	if len(catalog) != 9 {
		t.Fatalf("len(catalog) = %d, want 9 base tools", len(catalog))
	}
	for _, baseTool := range catalog {
		if _, ok := baseTool.(tool.InvokableTool); !ok {
			t.Fatalf("catalog tool %T does not implement InvokableTool", baseTool)
		}
	}
	cleanup()
}

func TestToolErrorRecordWrapperReturnsObservation(t *testing.T) {
	wrapped := wrapToolErrorRecordTool(panicTool{runErr: errors.New("bad arguments")}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	invokable, ok := wrapped.(tool.InvokableTool)
	if !ok {
		t.Fatal("wrapped tool does not implement InvokableTool")
	}

	result, err := invokable.InvokableRun(context.Background(), `{}`)
	if err != nil {
		t.Fatalf("InvokableRun() error = %v, want nil", err)
	}

	var record toolErrorRecord
	if err := json.Unmarshal([]byte(result), &record); err != nil {
		t.Fatalf("error record is not JSON: %v", err)
	}
	if record.OK {
		t.Fatal("record.OK = true, want false")
	}
	if !record.Retryable {
		t.Fatal("record.Retryable = false, want true")
	}
	if record.ErrorType != "tool_call_failed" {
		t.Fatalf("record.ErrorType = %q, want tool_call_failed", record.ErrorType)
	}
}
