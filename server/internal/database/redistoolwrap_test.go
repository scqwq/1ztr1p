package database

import (
	"context"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type fakeToolResultCache struct {
	result      *CachedToolCallResult
	saveCalls   int
	lookupCalls int
}

func (f *fakeToolResultCache) Save(_ context.Context, result CachedToolCallResult) error {
	f.saveCalls++
	copied := result
	f.result = &copied
	return nil
}

func (f *fakeToolResultCache) GetByConversationToolAndArguments(_ context.Context, _ string, _ string, _ string) (*CachedToolCallResult, error) {
	f.lookupCalls++
	return f.result, nil
}

type fakeInvokableTool struct {
	runCalls int
}

func (f *fakeInvokableTool) Info(context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{Name: "fake-tool", Desc: "test tool"}, nil
}

func (f *fakeInvokableTool) InvokableRun(context.Context, string, ...tool.Option) (string, error) {
	f.runCalls++
	return `{"fresh":true}`, nil
}

func TestWrapToolResultCachedToolsReturnsCachedResultWithoutRunningTool(t *testing.T) {
	cache := &fakeToolResultCache{
		result: &CachedToolCallResult{
			ConversationID: "conv-1",
			ToolName:       "fake-tool",
			ToolArguments:  `{"city":"beijing"}`,
			CallResult:     `{"cached":true}`,
			CreatedAt:      time.Now(),
		},
	}
	baseTool := &fakeInvokableTool{}
	wrapped := WrapToolResultCachedTools([]tool.BaseTool{baseTool}, cache, nil, func(context.Context) (string, bool) {
		return "conv-1", true
	})
	invokable, ok := wrapped[0].(tool.InvokableTool)
	if !ok {
		t.Fatal("wrapped tool does not implement InvokableTool")
	}

	result, err := invokable.InvokableRun(context.Background(), `{"city":"beijing"}`)
	if err != nil {
		t.Fatalf("InvokableRun() error = %v", err)
	}
	if result != `{"cached":true}` {
		t.Fatalf("InvokableRun() result = %q, want cached result", result)
	}
	if baseTool.runCalls != 0 {
		t.Fatalf("tool runCalls = %d, want 0 on cache hit", baseTool.runCalls)
	}
	if cache.lookupCalls != 1 {
		t.Fatalf("cache lookupCalls = %d, want 1", cache.lookupCalls)
	}
}

func TestWrapToolResultCachedToolsSavesResultAfterToolRun(t *testing.T) {
	cache := &fakeToolResultCache{}
	baseTool := &fakeInvokableTool{}
	wrapped := WrapToolResultCachedTools([]tool.BaseTool{baseTool}, cache, nil, func(context.Context) (string, bool) {
		return "conv-2", true
	})
	invokable, ok := wrapped[0].(tool.InvokableTool)
	if !ok {
		t.Fatal("wrapped tool does not implement InvokableTool")
	}

	result, err := invokable.InvokableRun(context.Background(), "{\n  \"city\": \"beijing\"\n}")
	if err != nil {
		t.Fatalf("InvokableRun() error = %v", err)
	}
	if result != `{"fresh":true}` {
		t.Fatalf("InvokableRun() result = %q, want fresh result", result)
	}
	if baseTool.runCalls != 1 {
		t.Fatalf("tool runCalls = %d, want 1", baseTool.runCalls)
	}
	if cache.saveCalls != 1 || cache.result == nil {
		t.Fatalf("cache saveCalls = %d, want 1 with saved result", cache.saveCalls)
	}
	if cache.result.ConversationID != "conv-2" {
		t.Fatalf("saved conversation_id = %q, want conv-2", cache.result.ConversationID)
	}
	if cache.result.ToolArguments != `{"city":"beijing"}` {
		t.Fatalf("saved tool_arguments = %q, want normalized JSON", cache.result.ToolArguments)
	}
}
