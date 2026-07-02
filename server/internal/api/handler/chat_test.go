package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	agentmemory "github.com/aimmetal-tech/1ztrip/server/internal/agent/memory"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

type fakeChatService struct {
	chatFunc    func(context.Context, []*schema.Message) (agent.ChatResult, error)
	streamFunc  func(context.Context, []*schema.Message) agent.ChatStream
	prepareFunc func(context.Context, []*schema.Message) ([]*schema.Message, *agentmemory.Session, error)
}

func (f fakeChatService) Chat(ctx context.Context, messages []*schema.Message) (agent.ChatResult, error) {
	if f.chatFunc != nil {
		return f.chatFunc(ctx, messages)
	}
	return agent.ChatResult{Content: "ok"}, nil
}

func (f fakeChatService) Stream(ctx context.Context, messages []*schema.Message) agent.ChatStream {
	if f.streamFunc != nil {
		return f.streamFunc(ctx, messages)
	}
	chunks := make(chan agent.ChatChunk)
	errs := make(chan error)
	close(chunks)
	close(errs)
	return agent.ChatStream{Chunks: chunks, Errors: errs}
}

func (f fakeChatService) Close() error {
	return nil
}

func (f fakeChatService) Prepare(ctx context.Context, messages []*schema.Message) ([]*schema.Message, *agentmemory.Session, error) {
	if f.prepareFunc != nil {
		return f.prepareFunc(ctx, messages)
	}
	return messages, nil, nil
}

func TestStreamCompletionWritesOpenAICompatibleChunks(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := fakeChatService{
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			chunks := make(chan agent.ChatChunk, 2)
			errs := make(chan error)
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "hello"}
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeTool, Content: "\n\n**<正在调用工具: city-search>**\n\n", ToolName: "city-search"}
			close(chunks)
			close(errs)
			return agent.ChatStream{Chunks: chunks, Errors: errs}
		},
	}
	h := NewChatHandler(service)
	h.id = func() string { return "chatcmpl-test" }
	h.now = func() time.Time { return time.Unix(10, 0) }

	rec := serveChatRequest(h, `{"model":"test-model","stream":true,"messages":[{"role":"user","content":"hello"}]}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`"role":"assistant"`,
		`"content":"hello"`,
		`正在调用工具: city-search`,
		`"finish_reason":"stop"`,
		`data: [DONE]`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q:\n%s", want, body)
		}
	}
	if got := rec.Header().Get("X-Accel-Buffering"); got != "no" {
		t.Fatalf("X-Accel-Buffering = %q, want no", got)
	}
}

func TestStreamCompletionExposesAndResumesProtectedStream(t *testing.T) {
	gin.SetMode(gin.TestMode)

	streamCalls := 0
	service := fakeChatService{
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			streamCalls++
			chunks := make(chan agent.ChatChunk, 1)
			errs := make(chan error)
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "cached hello"}
			close(chunks)
			close(errs)
			return agent.ChatStream{Chunks: chunks, Errors: errs}
		},
	}
	h := NewChatHandler(service)
	h.id = func() string { return "chatcmpl-test" }
	h.now = func() time.Time { return time.Unix(10, 0) }

	first := serveChatRequest(h, `{"model":"test-model","stream":true,"messages":[{"role":"user","content":"hello"}]}`)

	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d, want %d", first.Code, http.StatusOK)
	}
	streamID := first.Header().Get("X-Stream-Id")
	if streamID == "" {
		t.Fatalf("first response missing X-Stream-Id")
	}
	if !strings.Contains(first.Body.String(), `"content":"cached hello"`) {
		t.Fatalf("first response missing stream content:\n%s", first.Body.String())
	}

	resumeBody := `{"stream":true,"stream_resume_id":"` + streamID + `","stream_offset":0}`
	resumed := serveChatRequest(h, resumeBody)

	if resumed.Code != http.StatusOK {
		t.Fatalf("resume status = %d, want %d; body = %s", resumed.Code, http.StatusOK, resumed.Body.String())
	}
	if got := resumed.Header().Get("X-Stream-Id"); got != streamID {
		t.Fatalf("resume X-Stream-Id = %q, want %q", got, streamID)
	}
	if !strings.Contains(resumed.Body.String(), `"content":"cached hello"`) {
		t.Fatalf("resume response missing cached content:\n%s", resumed.Body.String())
	}
	if streamCalls != 1 {
		t.Fatalf("stream calls = %d, want 1", streamCalls)
	}
}

func TestStreamCompletionWritesGenUIChunksAsToolCalls(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := fakeChatService{
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			chunks := make(chan agent.ChatChunk, 2)
			errs := make(chan error)
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "我会展示路线。"}
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeGenUI, ToolName: "genui_tool", Content: `{"version":"v0.9","createSurface":{"surfaceId":"route","catalogId":"com.1ztrip.travel_catalog"}}`}
			close(chunks)
			close(errs)
			return agent.ChatStream{Chunks: chunks, Errors: errs}
		},
	}
	h := NewChatHandler(service)
	h.id = func() string { return "chatcmpl-test" }
	h.now = func() time.Time { return time.Unix(10, 0) }

	rec := serveChatRequest(h, `{"model":"test-model","stream":true,"messages":[{"role":"user","content":"做个路线"}]}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`"content":"我会展示路线。"`,
		`"tool_calls"`,
		`"name":"genui_tool"`,
		`createSurface`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q:\n%s", want, body)
		}
	}
}

func TestStreamCompletionWritesUpstreamErrorWithoutWaitingForChunks(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := fakeChatService{
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			chunks := make(chan agent.ChatChunk)
			errs := make(chan error, 1)
			errs <- errors.New("model failed")
			return agent.ChatStream{Chunks: chunks, Errors: errs}
		},
	}
	h := NewChatHandler(service)
	h.timeout = time.Second

	rec := serveChatRequest(h, `{"stream":true,"messages":[{"role":"user","content":"hello"}]}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"errcode":60001`) || !strings.Contains(body, `"errmsg":"llm service error"`) {
		t.Fatalf("body missing errcode stream error:\n%s", body)
	}
	if strings.Contains(body, "data: [DONE]") {
		t.Fatalf("error stream should not write done marker:\n%s", body)
	}
}

func TestStreamCompletionSendsHeartbeatAndTimeoutError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := fakeChatService{
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			return agent.ChatStream{
				Chunks: make(chan agent.ChatChunk),
				Errors: make(chan error),
			}
		},
	}
	h := NewChatHandler(service)
	h.timeout = 30 * time.Millisecond
	h.heartbeat = 5 * time.Millisecond

	rec := serveChatRequest(h, `{"stream":true,"messages":[{"role":"user","content":"hello"}]}`)

	body := rec.Body.String()
	if !strings.Contains(body, ": ping") {
		t.Fatalf("body missing heartbeat:\n%s", body)
	}
	if !strings.Contains(body, `"errcode":60002`) {
		t.Fatalf("body missing timeout error:\n%s", body)
	}
}

func TestStreamCompletionRejectsWhenStreamLimitIsFull(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewChatHandler(fakeChatService{})
	h.streamLimit = make(chan struct{}, 1)
	h.streamLimit <- struct{}{}

	rec := serveChatRequest(h, `{"stream":true,"messages":[{"role":"user","content":"hello"}]}`)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusTooManyRequests)
	}
	var body struct {
		ErrCode int `json:"errcode"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if body.ErrCode != 10005 {
		t.Fatalf("errcode = %d, want %d; body = %s", body.ErrCode, 10005, rec.Body.String())
	}
}

func TestCreateCompletionSuccessRemainsOpenAICompatible(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewChatHandler(fakeChatService{})
	h.id = func() string { return "chatcmpl-test" }
	h.now = func() time.Time { return time.Unix(10, 0) }

	rec := serveChatRequest(h, `{"model":"test-model","messages":[{"role":"user","content":"hello"}]}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{`"object":"chat.completion"`, `"content":"ok"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, `"errcode"`) {
		t.Fatalf("chat success should not be wrapped:\n%s", body)
	}
}

func TestCreateCompletionIncludesGenUIToolCalls(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewChatHandler(fakeChatService{
		chatFunc: func(context.Context, []*schema.Message) (agent.ChatResult, error) {
			return agent.ChatResult{
				Content: "这是 Markdown 兜底。",
				GenUIChunks: []agent.ChatChunk{
					{Type: agent.ChunkTypeGenUI, ToolName: "genui_tool", Content: `{"version":"v0.9","deleteSurface":{"surfaceId":"route"}}`},
				},
			}, nil
		},
	})
	h.id = func() string { return "chatcmpl-test" }
	h.now = func() time.Time { return time.Unix(10, 0) }

	rec := serveChatRequest(h, `{"model":"test-model","messages":[{"role":"user","content":"hello"}]}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{`"content":"这是 Markdown 兜底。"`, `"tool_calls"`, `"name":"genui_tool"`, `deleteSurface`} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q:\n%s", want, body)
		}
	}
}

func serveChatRequest(h *ChatHandler, body string) *httptest.ResponseRecorder {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, "1")
		c.Next()
	})
	router.POST("/v1/chat/completions", h.CreateCompletion)

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}
