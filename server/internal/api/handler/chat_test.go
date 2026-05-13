package handler

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/internal/agent"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

type fakeChatService struct {
	messages  []*schema.Message
	result    agent.ChatResult
	err       error
	chunks    []agent.ChatChunk
	streamErr error
}

func (f *fakeChatService) Chat(_ context.Context, messages []*schema.Message) (agent.ChatResult, error) {
	f.messages = messages
	return f.result, f.err
}

func (f *fakeChatService) Stream(_ context.Context, messages []*schema.Message) agent.ChatStream {
	f.messages = messages

	chunks := make(chan agent.ChatChunk, len(f.chunks))
	errs := make(chan error, 1)
	for _, chunk := range f.chunks {
		chunks <- chunk
	}
	close(chunks)
	if f.streamErr != nil {
		errs <- f.streamErr
	}
	close(errs)

	return agent.ChatStream{Chunks: chunks, Errors: errs}
}

func TestCreateCompletionText(t *testing.T) {
	service := &fakeChatService{result: agent.ChatResult{Content: "hello"}}
	router := testRouter(service)

	body := `{"model":"gpt-demo","messages":[{"role":"user","content":"Hi"}]}`
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `"object":"chat.completion"`) {
		t.Fatalf("expected chat completion response, got %s", recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `"content":"hello"`) {
		t.Fatalf("expected assistant content, got %s", recorder.Body.String())
	}
	if len(service.messages) != 1 || service.messages[0].Content != "Hi" {
		t.Fatalf("messages not converted correctly: %#v", service.messages)
	}
}

func TestCreateCompletionImageDataURL(t *testing.T) {
	service := &fakeChatService{result: agent.ChatResult{Content: "image noted"}}
	router := testRouter(service)

	body := `{
		"model":"gpt-demo",
		"messages":[{
			"role":"user",
			"content":[
				{"type":"text","text":"What is this?"},
				{"type":"image_url","image_url":{"url":"data:image/png;base64,abc123","detail":"high"}}
			]
		}]
	}`
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	parts := service.messages[0].UserInputMultiContent
	if len(parts) != 2 {
		t.Fatalf("expected 2 multimodal parts, got %d", len(parts))
	}
	if parts[0].Text != "What is this?" {
		t.Fatalf("text part = %q", parts[0].Text)
	}
	if parts[1].Image == nil || parts[1].Image.MIMEType != "image/png" {
		t.Fatalf("image part not converted: %#v", parts[1].Image)
	}
	if parts[1].Image.Base64Data == nil || *parts[1].Image.Base64Data != "abc123" {
		t.Fatalf("base64 data not converted: %#v", parts[1].Image)
	}
	if parts[1].Image.Detail != schema.ImageURLDetailHigh {
		t.Fatalf("detail = %q", parts[1].Image.Detail)
	}
}

func TestCreateCompletionStream(t *testing.T) {
	service := &fakeChatService{
		chunks: []agent.ChatChunk{{Content: "hel"}, {Content: "lo"}},
	}
	router := testRouter(service)

	body := `{"model":"gpt-demo","stream":true,"messages":[{"role":"user","content":"Hi"}]}`
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	response := recorder.Body.String()
	if !strings.Contains(response, "data: [DONE]") {
		t.Fatalf("missing DONE marker: %s", response)
	}
	if !strings.Contains(response, `"content":"hel"`) || !strings.Contains(response, `"content":"lo"`) {
		t.Fatalf("missing stream chunks: %s", response)
	}
}

func TestCreateCompletionRejectsUnsupportedContentPart(t *testing.T) {
	router := testRouter(&fakeChatService{})

	body := `{"messages":[{"role":"user","content":[{"type":"audio_url"}]}]}`
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "not supported") {
		t.Fatalf("expected unsupported error, got %s", recorder.Body.String())
	}
}

func TestCreateCompletionUpstreamError(t *testing.T) {
	router := testRouter(&fakeChatService{err: errors.New("provider failed")})

	body := `{"messages":[{"role":"user","content":"Hi"}]}`
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func testRouter(service agent.ChatService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	chatHandler := NewChatHandler(service)
	chatHandler.now = func() time.Time { return time.Unix(100, 0) }
	chatHandler.id = func() string { return "chatcmpl-test" }
	router.POST("/v1/chat/completions", chatHandler.CreateCompletion)
	return router
}
