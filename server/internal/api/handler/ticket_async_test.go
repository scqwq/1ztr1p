package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	agentmemory "github.com/aimmetal-tech/1ztrip/server/internal/agent/memory"
	"github.com/aimmetal-tech/1ztrip/server/internal/asyncjob"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

func TestBuildTicketAsyncPromptFillsTemplateFields(t *testing.T) {
	prompt, err := BuildTicketAsyncPrompt(model.TicketAsyncRequest{
		Dest:           "北京南",
		Arrival:        "大连北",
		TravelDate:     "2026-07-10",
		Preference:     "价格优先",
		AcceptTransfer: true,
	})
	if err != nil {
		t.Fatalf("BuildTicketAsyncPrompt() error = %v", err)
	}
	for _, want := range []string{"dest: 北京南", "arrival: 大连北", "travel_date: 2026-07-10", "write_plan", "ticket_choices", "segments", "\"from\"", "\"to\""} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q:\n%s", want, prompt)
		}
	}
	if strings.Contains(prompt, "{{.Dest}}") || strings.Contains(prompt, "{{.Arrival}}") {
		t.Fatalf("prompt still contains template placeholders:\n%s", prompt)
	}
}

func TestTicketAsyncCreateSubmitsRenderedPrompt(t *testing.T) {
	gin.SetMode(gin.TestMode)

	asyncID := "00000000-0000-0000-0000-000000000301"
	var preparedPrompt string
	service := fakeChatService{
		prepareFunc: func(ctx context.Context, messages []*schema.Message) ([]*schema.Message, *agentmemory.Session, error) {
			if len(messages) > 0 {
				preparedPrompt = messages[0].Content
			}
			return messages, nil, nil
		},
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			chunks := make(chan agent.ChatChunk, 1)
			errs := make(chan error)
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "```json ticket_choices\n" + `{
  "choices": [{
    "dest": "北京南",
    "arrival": "南京南",
    "time": "2026-07-10 08:20-12:10",
    "source": "12306 MCP",
    "segments": [
      {
        "from": "北京南",
        "to": "南京南",
        "train_number": "G123",
        "time": "2026-07-10 08:20-12:10"
      },
      {
        "from": "南京南",
        "to": "大连北",
        "train_number": "G456",
        "time": "2026-07-10 13:00-16:10"
      }
    ]
  }]
}` + "\n```"}
			close(chunks)
			close(errs)
			return agent.ChatStream{Chunks: chunks, Errors: errs}
		},
	}
	manager := asyncjob.NewManager(
		service,
		nil,
		asyncjob.WithIDGenerator(func() string { return asyncID }),
		asyncjob.WithTimeout(time.Second),
	)
	handler := NewTicketAsyncHandler(manager)
	router := newTicketAsyncTestRouter(handler, "1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/agent/tickets/async", strings.NewReader(`{
  "dest": "北京南",
  "arrival": "大连北",
  "travel_date": "2026-07-10",
  "preference": "价格优先",
  "accept_transfer": true
}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusAccepted, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"async_id":"`+asyncID+`"`) {
		t.Fatalf("body missing async id: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"plan_type":"ticket_async_plan"`) {
		t.Fatalf("body missing ticket plan type: %s", rec.Body.String())
	}

	body := waitForTicketAsyncStatus(t, router, "/async/"+asyncID, "succeeded")
	if body.Data.PlanType != "ticket_async_plan" {
		t.Fatalf("plan type = %q, want ticket_async_plan", body.Data.PlanType)
	}
	if !strings.Contains(preparedPrompt, "dest: 北京南") || !strings.Contains(preparedPrompt, "arrival: 大连北") {
		t.Fatalf("prepared prompt missing rendered fields:\n%s", preparedPrompt)
	}
	if body.Data.TicketChoices == nil || len(body.Data.TicketChoices.Choices) != 1 {
		t.Fatalf("ticket choices not parsed: %+v", body.Data.TicketChoices)
	}
	if segments := body.Data.TicketChoices.Choices[0].Segments; len(segments) != 2 || segments[1].To != "大连北" {
		t.Fatalf("ticket segments not parsed: %+v", segments)
	}
	if strings.Contains(body.Data.Result, "ticket_choices") {
		t.Fatalf("result should not expose ticket_choices block: %q", body.Data.Result)
	}
}

func TestTicketAsyncRepairsInvalidStructuredOutput(t *testing.T) {
	gin.SetMode(gin.TestMode)

	asyncID := "00000000-0000-0000-0000-000000000302"
	var streamCalls int
	var repairPrompt string
	service := fakeChatService{
		streamFunc: func(_ context.Context, messages []*schema.Message) agent.ChatStream {
			streamCalls++
			if len(messages) > 0 {
				repairPrompt = messages[len(messages)-1].Content
			}
			chunks := make(chan agent.ChatChunk, 1)
			errs := make(chan error)
			if streamCalls == 1 {
				chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "```json ticket_choices\n" + `{"choices":[{"dest":"北京南","arrival":"大连北","time":"08:20","extra":"bad"}]}` + "\n```"}
			} else {
				chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "```json ticket_choices\n" + `{
  "choices": [{
    "dest": "北京南",
    "arrival": "大连北",
    "time": "2026-07-10 08:20-12:10",
    "train_number": "G123",
    "price": "553元"
  }]
}` + "\n```"}
			}
			close(chunks)
			close(errs)
			return agent.ChatStream{Chunks: chunks, Errors: errs}
		},
	}
	manager := asyncjob.NewManager(
		service,
		nil,
		asyncjob.WithIDGenerator(func() string { return asyncID }),
		asyncjob.WithTimeout(time.Second),
	)
	handler := NewTicketAsyncHandler(manager)
	router := newTicketAsyncTestRouter(handler, "1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/agent/tickets/async", strings.NewReader(`{
  "dest": "北京南",
  "arrival": "大连北",
  "travel_date": "2026-07-10"
}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusAccepted, rec.Body.String())
	}

	body := waitForTicketAsyncStatus(t, router, "/async/"+asyncID, "succeeded")
	if streamCalls != 2 {
		t.Fatalf("stream calls = %d, want 2", streamCalls)
	}
	if !strings.Contains(repairPrompt, "校验错误") || !strings.Contains(repairPrompt, "extra") {
		t.Fatalf("repair prompt missing validation details:\n%s", repairPrompt)
	}
	if body.Data.TicketChoices == nil || body.Data.TicketChoices.Choices[0].Price != "553元" {
		t.Fatalf("ticket choices not repaired: %+v", body.Data.TicketChoices)
	}
	if body.Data.TicketChoicesError != nil {
		t.Fatalf("ticket choices error should be cleared: %+v", body.Data.TicketChoicesError)
	}
}

func TestTicketAsyncFailsAfterRepairExhausted(t *testing.T) {
	gin.SetMode(gin.TestMode)

	asyncID := "00000000-0000-0000-0000-000000000303"
	var streamCalls int
	service := fakeChatService{
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			streamCalls++
			chunks := make(chan agent.ChatChunk, 1)
			errs := make(chan error)
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "```json ticket_choices\n" + `{"choices":[]}` + "\n```"}
			close(chunks)
			close(errs)
			return agent.ChatStream{Chunks: chunks, Errors: errs}
		},
	}
	manager := asyncjob.NewManager(
		service,
		nil,
		asyncjob.WithIDGenerator(func() string { return asyncID }),
		asyncjob.WithTimeout(time.Second),
	)
	handler := NewTicketAsyncHandler(manager)
	router := newTicketAsyncTestRouter(handler, "1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/agent/tickets/async", strings.NewReader(`{
  "dest": "北京南",
  "arrival": "大连北",
  "travel_date": "2026-07-10"
}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusAccepted, rec.Body.String())
	}

	body := waitForTicketAsyncStatus(t, router, "/async/"+asyncID, "failed")
	if streamCalls != 3 {
		t.Fatalf("stream calls = %d, want initial + 2 repair attempts", streamCalls)
	}
	if body.Data.Error == nil || body.Data.Error.ErrMsg != "车票方案结构校验失败，请重试查询。" {
		t.Fatalf("task error = %+v", body.Data.Error)
	}
	if body.Data.TicketChoicesError == nil || body.Data.TicketChoicesError.Attempt != 2 {
		t.Fatalf("ticket choices error missing final validation detail: %+v", body.Data.TicketChoicesError)
	}
}

func TestTicketAsyncCreateRejectsInvalidRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewTicketAsyncHandler(asyncjob.NewManager(fakeChatService{}, nil))
	router := newTicketAsyncTestRouter(handler, "1")
	tests := []struct {
		name string
		body string
	}{
		{name: "missing dest", body: `{"arrival":"大连北","travel_date":"2026-07-10"}`},
		{name: "missing arrival", body: `{"dest":"北京南","travel_date":"2026-07-10"}`},
		{name: "invalid date", body: `{"dest":"北京南","arrival":"大连北","travel_date":"2026/07/10"}`},
		{name: "same route", body: `{"dest":"北京南","arrival":"北京南","travel_date":"2026-07-10"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/agent/tickets/async", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
		})
	}
}

func newTicketAsyncTestRouter(handler *TicketAsyncHandler, userID string) *gin.Engine {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, userID)
		c.Next()
	})
	router.POST("/agent/tickets/async", handler.Create)
	router.GET("/async/:async_id", func(c *gin.Context) {
		asyncID := c.Param("async_id")
		snapshot, ok := handler.manager.Get(asyncID)
		if !ok {
			c.Status(http.StatusNotFound)
			return
		}
		writeSuccess(c, http.StatusOK, snapshot)
	})
	return router
}

type ticketAsyncTestResponse struct {
	Data struct {
		PlanType           string                          `json:"plan_type"`
		Status             string                          `json:"status"`
		Result             string                          `json:"result"`
		TicketChoices      *asyncjob.TicketChoices         `json:"ticket_choices"`
		TicketChoicesError *asyncjob.StructuredResultError `json:"ticket_choices_error"`
		Error              *asyncjob.TaskError             `json:"error"`
	} `json:"data"`
}

func waitForTicketAsyncStatus(t *testing.T, router *gin.Engine, path string, want string) ticketAsyncTestResponse {
	t.Helper()

	deadline := time.Now().Add(time.Second)
	for {
		var body ticketAsyncTestResponse
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("query status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("response is not JSON: %v", err)
		}
		if body.Data.Status == want {
			return body
		}
		if time.Now().After(deadline) {
			t.Fatalf("status = %q, want %q; body = %s", body.Data.Status, want, rec.Body.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
}
