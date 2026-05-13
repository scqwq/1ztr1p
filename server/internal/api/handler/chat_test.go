package handler

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/internal/agent"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

type fakeChatService struct {
	chatMessages   []*schema.Message
	streamMessages []*schema.Message
	chatResult     agent.ChatResult
	streamChunks   []agent.ChatChunk
	err            error
}

func (s *fakeChatService) Chat(_ context.Context, messages []*schema.Message) (agent.ChatResult, error) {
	s.chatMessages = messages
	if s.err != nil {
		return agent.ChatResult{}, s.err
	}
	if s.chatResult.Content == "" {
		return agent.ChatResult{Content: "ok"}, nil
	}
	return s.chatResult, nil
}

func (s *fakeChatService) Stream(_ context.Context, messages []*schema.Message) agent.ChatStream {
	s.streamMessages = messages

	chunks := make(chan agent.ChatChunk, len(s.streamChunks))
	errs := make(chan error, 1)
	for _, chunk := range s.streamChunks {
		chunks <- chunk
	}
	if s.err != nil {
		errs <- s.err
	}
	close(chunks)
	close(errs)

	return agent.ChatStream{Chunks: chunks, Errors: errs}
}

func TestCreateCompletionJSONTextRequest(t *testing.T) {
	service := &fakeChatService{chatResult: agent.ChatResult{Content: "hello"}}
	router := testRouter(service)

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{
		"model": "test-model",
		"messages": [{"role": "user", "content": "Hi"}]
	}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if len(service.chatMessages) != 1 {
		t.Fatalf("chat messages len = %d", len(service.chatMessages))
	}
	if got := service.chatMessages[0].Content; got != "Hi" {
		t.Fatalf("message content = %q", got)
	}
	if !strings.Contains(rec.Body.String(), `"content":"hello"`) {
		t.Fatalf("response body = %s", rec.Body.String())
	}
}

func TestCreateCompletionMultipartImageAppendsToLastUserMessage(t *testing.T) {
	service := &fakeChatService{}
	router := testRouter(service)
	image := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0x00}
	body, contentType := multipartBody(t, map[string]string{
		"model":    "vision-model",
		"messages": `[{"role":"system","content":"Be brief"},{"role":"user","content":"What is this?"}]`,
	}, []testUpload{
		{name: "photo.png", contentType: "image/png", data: image},
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	user := service.chatMessages[1]
	if user.Content != "" {
		t.Fatalf("user content should move into multimodal text part, got %q", user.Content)
	}
	if len(user.UserInputMultiContent) != 2 {
		t.Fatalf("multi content len = %d", len(user.UserInputMultiContent))
	}
	if got := user.UserInputMultiContent[0].Text; got != "What is this?" {
		t.Fatalf("text part = %q", got)
	}
	imagePart := user.UserInputMultiContent[1].Image
	if imagePart == nil {
		t.Fatal("image part is nil")
	}
	if got := imagePart.MIMEType; got != "image/png" {
		t.Fatalf("image MIME type = %q", got)
	}
	if imagePart.Base64Data == nil || *imagePart.Base64Data != base64.StdEncoding.EncodeToString(image) {
		t.Fatalf("base64 data = %v", imagePart.Base64Data)
	}
}

func TestCreateCompletionMultipartImagesPreserveOrder(t *testing.T) {
	service := &fakeChatService{}
	router := testRouter(service)
	first := []byte{0xff, 0xd8, 0xff, 0xdb}
	second := []byte{'G', 'I', 'F', '8', '9', 'a'}
	body, contentType := multipartBody(t, map[string]string{
		"messages": `[{"role":"user","content":[{"type":"text","text":"Compare these"}]}]`,
	}, []testUpload{
		{name: "first.jpg", contentType: "image/jpeg", data: first},
		{name: "second.gif", contentType: "image/gif", data: second},
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	parts := service.chatMessages[0].UserInputMultiContent
	if len(parts) != 3 {
		t.Fatalf("multi content len = %d", len(parts))
	}
	if *parts[1].Image.Base64Data != base64.StdEncoding.EncodeToString(first) {
		t.Fatal("first uploaded image was not preserved at index 1")
	}
	if *parts[2].Image.Base64Data != base64.StdEncoding.EncodeToString(second) {
		t.Fatal("second uploaded image was not preserved at index 2")
	}
}

func TestCreateCompletionMultipartStream(t *testing.T) {
	service := &fakeChatService{streamChunks: []agent.ChatChunk{{Content: "he"}, {Content: "llo"}}}
	router := testRouter(service)
	body, contentType := multipartBody(t, map[string]string{
		"stream":   "true",
		"messages": `[{"role":"user","content":"Hi"}]`,
	}, nil)

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("content type = %q", got)
	}
	if len(service.streamMessages) != 1 {
		t.Fatalf("stream messages len = %d", len(service.streamMessages))
	}
	bodyString := rec.Body.String()
	for _, want := range []string{`"role":"assistant"`, `"content":"he"`, `"content":"llo"`, "data: [DONE]"} {
		if !strings.Contains(bodyString, want) {
			t.Fatalf("stream body missing %q: %s", want, bodyString)
		}
	}
}

func TestCreateCompletionMultipartInvalidRequests(t *testing.T) {
	tests := []struct {
		name   string
		fields map[string]string
		files  []testUpload
	}{
		{
			name:   "missing messages",
			fields: map[string]string{},
		},
		{
			name: "malformed messages",
			fields: map[string]string{
				"messages": `not-json`,
			},
		},
		{
			name: "invalid stream",
			fields: map[string]string{
				"stream":   "sometimes",
				"messages": `[{"role":"user","content":"Hi"}]`,
			},
		},
		{
			name: "image without user message",
			fields: map[string]string{
				"messages": `[{"role":"system","content":"Hi"}]`,
			},
			files: []testUpload{{name: "photo.png", contentType: "image/png", data: []byte{0x89, 'P', 'N', 'G'}}},
		},
		{
			name: "non image file",
			fields: map[string]string{
				"messages": `[{"role":"user","content":"Hi"}]`,
			},
			files: []testUpload{{name: "note.txt", contentType: "text/plain", data: []byte("hello")}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := testRouter(&fakeChatService{err: errors.New("should not be called")})
			body, contentType := multipartBody(t, tt.fields, tt.files)
			req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", body)
			req.Header.Set("Content-Type", contentType)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
			}
			var payload map[string]map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				t.Fatalf("unmarshal error response: %v", err)
			}
			if got := payload["error"]["type"]; got != "invalid_request_error" {
				t.Fatalf("error type = %q", got)
			}
		})
	}
}

func testRouter(service *fakeChatService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	handler := NewChatHandler(service)
	handler.now = func() time.Time { return time.Unix(100, 0) }
	handler.id = func() string { return "chatcmpl-test" }

	router := gin.New()
	router.POST("/v1/chat/completions", handler.CreateCompletion)
	return router
}

type testUpload struct {
	name        string
	contentType string
	data        []byte
}

func multipartBody(t *testing.T, fields map[string]string, uploads []testUpload) (*bytes.Buffer, string) {
	t.Helper()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	for name, value := range fields {
		if err := writer.WriteField(name, value); err != nil {
			t.Fatalf("write field %s: %v", name, err)
		}
	}
	for _, upload := range uploads {
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", `form-data; name="images"; filename="`+upload.name+`"`)
		header.Set("Content-Type", upload.contentType)
		part, err := writer.CreatePart(header)
		if err != nil {
			t.Fatalf("create file part: %v", err)
		}
		if _, err := part.Write(upload.data); err != nil {
			t.Fatalf("write file part: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	return body, writer.FormDataContentType()
}
