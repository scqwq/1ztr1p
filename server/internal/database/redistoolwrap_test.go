package database

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type fakeToolResultCache struct {
	result      *CachedToolCallResult
	saveCalls   int
	lookupCalls int
	lastTTL     time.Duration
}

func (f *fakeToolResultCache) Save(_ context.Context, result CachedToolCallResult) error {
	return f.SaveWithTTL(context.Background(), result, 0)
}

func (f *fakeToolResultCache) SaveWithTTL(_ context.Context, result CachedToolCallResult, ttl time.Duration) error {
	f.saveCalls++
	f.lastTTL = ttl
	copied := result
	f.result = &copied
	return nil
}

func (f *fakeToolResultCache) GetByConversationToolAndArguments(_ context.Context, _ string, _ string, _ string) (*CachedToolCallResult, error) {
	f.lookupCalls++
	return f.result, nil
}

type fakeInvokableTool struct {
	runCalls      int
	runErr        error
	blockUntilCtx bool
}

func (f *fakeInvokableTool) Info(context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{Name: "fake-tool", Desc: "test tool"}, nil
}

func (f *fakeInvokableTool) InvokableRun(ctx context.Context, arguments string, opts ...tool.Option) (string, error) {
	f.runCalls++
	if f.blockUntilCtx {
		<-ctx.Done()
		return "", ctx.Err()
	}
	if f.runErr != nil {
		return "", f.runErr
	}
	return `{"fresh":true}`, nil
}

func TestWrapToolResultCachedToolsWorksWithoutRedis(t *testing.T) {
	for _, tc := range []struct {
		name         string
		waitForLimit bool
		wantResult   string
		wantRuns     int
	}{
		{name: "returns result", wantResult: `{"fresh":true}`, wantRuns: 1},
		{name: "retains timeout and retry", waitForLimit: true, wantResult: `"ok":false`, wantRuns: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			baseTool := &fakeInvokableTool{blockUntilCtx: tc.waitForLimit}
			cache := NewRedisToolResultCache(nil, time.Minute)
			wrapped := WrapToolResultCachedTools([]tool.BaseTool{baseTool}, cache, nil, func(context.Context) (string, bool) {
				return "conv-without-redis", true
			}, ToolRuntimePolicy{MaxAttempts: 2, TimeoutPerCall: 10 * time.Millisecond})
			result, err := wrapped[0].(tool.InvokableTool).InvokableRun(ctx, `{}`)
			if err != nil || !strings.Contains(result, tc.wantResult) {
				t.Fatalf("InvokableRun() = (%q, %v), want %q", result, err, tc.wantResult)
			}
			if baseTool.runCalls != tc.wantRuns {
				t.Fatalf("tool runCalls = %d, want %d", baseTool.runCalls, tc.wantRuns)
			}
		})
	}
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
	}, ToolRuntimePolicy{})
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
	}, ToolRuntimePolicy{})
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
	if !cache.result.OK {
		t.Fatal("saved result should be marked as success")
	}
}

func TestWrapToolResultCachedToolsCachesFailureObservationAfterRetries(t *testing.T) {
	cache := &fakeToolResultCache{}
	baseTool := &fakeInvokableTool{runErr: context.DeadlineExceeded}
	wrapped := WrapToolResultCachedTools([]tool.BaseTool{baseTool}, cache, nil, func(context.Context) (string, bool) {
		return "conv-3", true
	}, ToolRuntimePolicy{MaxAttempts: 3, TimeoutPerCall: 5 * time.Second})
	invokable, ok := wrapped[0].(tool.InvokableTool)
	if !ok {
		t.Fatal("wrapped tool does not implement InvokableTool")
	}

	result, err := invokable.InvokableRun(context.Background(), `{"city":"beijing"}`)
	if err != nil {
		t.Fatalf("InvokableRun() error = %v, want nil", err)
	}
	if baseTool.runCalls != 3 {
		t.Fatalf("tool runCalls = %d, want %d", baseTool.runCalls, 3)
	}
	if cache.saveCalls != 1 || cache.result == nil {
		t.Fatalf("cache saveCalls = %d, want 1 with saved failure result", cache.saveCalls)
	}
	if cache.result.OK {
		t.Fatal("cached failure should be marked as not ok")
	}
	if cache.result.ErrorType != "tool_call_failed" {
		t.Fatalf("cached error_type = %q, want tool_call_failed", cache.result.ErrorType)
	}
	if cache.result.AttemptCount != 3 {
		t.Fatalf("cached attempt_count = %d, want %d", cache.result.AttemptCount, 3)
	}
	if cache.lastTTL != 0 {
		t.Fatalf("failure ttl override = %s, want 0 so cache default TTL is used", cache.lastTTL)
	}
	if !strings.Contains(result, `"ok":false`) {
		t.Fatalf("failure result = %q, want error observation JSON", result)
	}
}

func TestWrapToolResultCachedToolsTimesOutEachAttempt(t *testing.T) {
	cache := &fakeToolResultCache{}
	baseTool := &fakeInvokableTool{blockUntilCtx: true}
	wrapped := WrapToolResultCachedTools([]tool.BaseTool{baseTool}, cache, nil, func(context.Context) (string, bool) {
		return "conv-timeout", true
	}, ToolRuntimePolicy{MaxAttempts: 2, TimeoutPerCall: 10 * time.Millisecond})
	invokable, ok := wrapped[0].(tool.InvokableTool)
	if !ok {
		t.Fatal("wrapped tool does not implement InvokableTool")
	}

	start := time.Now()
	result, err := invokable.InvokableRun(context.Background(), `{"city":"beijing"}`)
	if err != nil {
		t.Fatalf("InvokableRun() error = %v, want nil", err)
	}
	if baseTool.runCalls != 2 {
		t.Fatalf("tool runCalls = %d, want 2", baseTool.runCalls)
	}
	if time.Since(start) > 200*time.Millisecond {
		t.Fatalf("InvokableRun() took too long: %s", time.Since(start))
	}
	if !strings.Contains(result, "context deadline exceeded") {
		t.Fatalf("timeout result = %q, want timeout observation", result)
	}
}

func TestWrapToolResultCachedToolsReturnsCachedFailureObservation(t *testing.T) {
	cache := &fakeToolResultCache{
		result: &CachedToolCallResult{
			ConversationID: "conv-4",
			ToolName:       "fake-tool",
			ToolArguments:  `{"city":"beijing"}`,
			CallResult:     `{"ok":false,"error_type":"tool_call_failed","message":"cached fail","retryable":true}`,
			OK:             false,
			ErrorType:      "tool_call_failed",
			Retryable:      true,
			AttemptCount:   3,
			CreatedAt:      time.Now(),
		},
	}
	baseTool := &fakeInvokableTool{}
	wrapped := WrapToolResultCachedTools([]tool.BaseTool{baseTool}, cache, nil, func(context.Context) (string, bool) {
		return "conv-4", true
	}, ToolRuntimePolicy{})
	invokable, ok := wrapped[0].(tool.InvokableTool)
	if !ok {
		t.Fatal("wrapped tool does not implement InvokableTool")
	}

	result, err := invokable.InvokableRun(context.Background(), `{"city":"beijing"}`)
	if err != nil {
		t.Fatalf("InvokableRun() error = %v", err)
	}
	if result != cache.result.CallResult {
		t.Fatalf("InvokableRun() result = %q, want cached failure result", result)
	}
	if baseTool.runCalls != 0 {
		t.Fatalf("tool runCalls = %d, want 0 on cached failure hit", baseTool.runCalls)
	}
}
