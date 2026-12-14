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
	"github.com/aimmetal-tech/1ztrip/server/internal/asyncjob"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

func TestBuildTripAsyncPromptFillsTemplateFields(t *testing.T) {
	prompt, err := BuildTripAsyncPrompt(model.TripAsyncRequest{
		Dest:        "大连市",
		StartDate:   "2026-07-10",
		EndDate:     "2026-07-13",
		Preferences: []string{"经典必玩", "吃吃喝喝"},
		Notes:       "轻松一点",
	})
	if err != nil {
		t.Fatalf("BuildTripAsyncPrompt() error = %v", err)
	}
	for _, want := range []string{"dest: 大连市", "start_date: 2026-07-10", "preferences: 经典必玩、吃吃喝喝", "trip_route"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q:\n%s", want, prompt)
		}
	}
	if strings.Contains(prompt, "{{.Dest}}") {
		t.Fatalf("prompt still contains template placeholders:\n%s", prompt)
	}
}

func TestTripAsyncCreateSubmitsRenderedPrompt(t *testing.T) {
	gin.SetMode(gin.TestMode)

	asyncID := "00000000-0000-0000-0000-000000000401"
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
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "```json trip_route\n" + validTripAsyncRouteJSON() + "\n```"}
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
	handler := NewTripAsyncHandler(manager)
	router := newTripAsyncTestRouter(handler, "1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/agent/trips/async", strings.NewReader(`{
  "dest": "大连市",
  "start_date": "2026-07-10",
  "end_date": "2026-07-13",
  "preferences": ["经典必玩", "吃吃喝喝"],
  "notes": "轻松一点"
}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusAccepted, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"plan_type":"trip_async_plan"`) {
		t.Fatalf("body missing trip plan type: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"title":"大连市旅行规划"`) {
		t.Fatalf("body missing friendly title: %s", rec.Body.String())
	}

	body := waitForTripAsyncStatus(t, router, "/async/"+asyncID, "succeeded")
	if body.Data.PlanType != "trip_async_plan" {
		t.Fatalf("plan type = %q, want trip_async_plan", body.Data.PlanType)
	}
	if !strings.Contains(preparedPrompt, "dest: 大连市") || !strings.Contains(preparedPrompt, "trip_route") {
		t.Fatalf("prepared prompt missing rendered fields:\n%s", preparedPrompt)
	}
	if body.Data.TripRoute == nil || len(body.Data.TripRoute.Days) != 1 || len(body.Data.TripRoute.Days[0].Stops) != 1 {
		t.Fatalf("trip route not parsed: %+v", body.Data.TripRoute)
	}
	if body.Data.CurrentSummary != "围绕星海湾安排的轻量路线。" {
		t.Fatalf("current summary = %q", body.Data.CurrentSummary)
	}
	if strings.Contains(body.Data.Result, "trip_route") {
		t.Fatalf("result should not expose trip_route block: %q", body.Data.Result)
	}
}

func TestTripAsyncGeneratesPhaseSummaries(t *testing.T) {
	gin.SetMode(gin.TestMode)

	asyncID := "00000000-0000-0000-0000-000000000403"
	service := fakeChatService{
		chatFunc: func(context.Context, []*schema.Message) (agent.ChatResult, error) {
			return agent.ChatResult{Content: `{"title":"阶段摘要","summary":"已形成当前阶段的行程摘要。"}`}, nil
		},
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			chunks := make(chan agent.ChatChunk, 1)
			errs := make(chan error)
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "```json trip_route\n" + validTripAsyncRouteJSON() + "\n```"}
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
	handler := NewTripAsyncHandler(manager)
	router := newTripAsyncTestRouter(handler, "1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/agent/trips/async", strings.NewReader(`{"dest":"大连市"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusAccepted, rec.Body.String())
	}
	body := waitForTripAsyncStatus(t, router, "/async/"+asyncID, "succeeded")
	// Phase summaries are published independently of the terminal status.
	deadline := time.Now().Add(time.Second)
	for len(body.Data.PhaseSummaries) < 4 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		body = waitForTripAsyncStatus(t, router, "/async/"+asyncID, "succeeded")
	}
	if body.Data.CurrentSummary != "已形成当前阶段的行程摘要。" {
		t.Fatalf("current summary = %q", body.Data.CurrentSummary)
	}
	phaseIDs := map[string]bool{}
	for _, item := range body.Data.PhaseSummaries {
		phaseIDs[item.PhaseID] = true
	}
	for _, want := range []string{"phase_understand", "phase_plan", "phase_validate", "phase_result"} {
		if !phaseIDs[want] {
			t.Fatalf("phase summary %s missing: %+v", want, body.Data.PhaseSummaries)
		}
	}
}

func TestTripAsyncSummaryAgentFailureDoesNotBlockTask(t *testing.T) {
	gin.SetMode(gin.TestMode)

	asyncID := "00000000-0000-0000-0000-000000000404"
	service := fakeChatService{
		chatFunc: func(context.Context, []*schema.Message) (agent.ChatResult, error) {
			return agent.ChatResult{}, errors.New("summary failed")
		},
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			chunks := make(chan agent.ChatChunk, 1)
			errs := make(chan error)
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "```json trip_route\n" + validTripAsyncRouteJSON() + "\n```"}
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
	handler := NewTripAsyncHandler(manager)
	router := newTripAsyncTestRouter(handler, "1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/agent/trips/async", strings.NewReader(`{"dest":"大连市"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusAccepted, rec.Body.String())
	}
	body := waitForTripAsyncStatus(t, router, "/async/"+asyncID, "succeeded")
	if body.Data.TripRoute == nil {
		t.Fatal("trip route should still be parsed")
	}
	if len(body.Data.PhaseSummaries) != 0 {
		t.Fatalf("phase summaries should be empty after summary failure: %+v", body.Data.PhaseSummaries)
	}
	if body.Data.CurrentSummary != "围绕星海湾安排的轻量路线。" {
		t.Fatalf("current summary fallback = %q", body.Data.CurrentSummary)
	}
}

func TestTripAsyncRepairsInvalidStructuredOutput(t *testing.T) {
	gin.SetMode(gin.TestMode)

	asyncID := "00000000-0000-0000-0000-000000000402"
	var streamCalls int
	service := fakeChatService{
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			streamCalls++
			chunks := make(chan agent.ChatChunk, 1)
			errs := make(chan error)
			if streamCalls == 1 {
				chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "```json trip_route\n" + `{
  "destination": "大连市",
  "title": "大连路线",
  "summary": "轻量路线。",
  "days": [{
    "date": "2026-07-10",
    "label": "Day 1",
    "theme": "滨海慢游",
    "stops": [{
      "id": "day1_stop1",
      "index": 1,
      "name": "星海广场",
      "category": "地标",
      "start_time": "09:00",
      "end_time": "11:00",
      "duration": "2 小时",
      "description": "上午慢逛。",
      "lat": 0,
      "lng": 0
    }]
  }]
}` + "\n```"}
			} else {
				chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "```json trip_route\n" + validTripAsyncRouteJSON() + "\n```"}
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
	handler := NewTripAsyncHandler(manager)
	router := newTripAsyncTestRouter(handler, "1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/agent/trips/async", strings.NewReader(`{"dest":"大连市"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusAccepted, rec.Body.String())
	}
	body := waitForTripAsyncStatus(t, router, "/async/"+asyncID, "succeeded")
	if streamCalls != 2 {
		t.Fatalf("stream calls = %d, want 2", streamCalls)
	}
	if body.Data.TripRoute == nil || body.Data.TripRoute.Days[0].Stops[0].Name != "星海广场" {
		t.Fatalf("trip route not repaired: %+v", body.Data.TripRoute)
	}
}

func TestTripAsyncCreateRejectsInvalidRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewTripAsyncHandler(asyncjob.NewManager(fakeChatService{}, nil))
	router := newTripAsyncTestRouter(handler, "1")
	tests := []struct {
		name string
		body string
	}{
		{name: "missing dest", body: `{"start_date":"2026-07-10"}`},
		{name: "invalid start date", body: `{"dest":"大连市","start_date":"2026/07/10"}`},
		{name: "invalid range", body: `{"dest":"大连市","start_date":"2026-07-12","end_date":"2026-07-10"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/agent/trips/async", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
		})
	}
}

func newTripAsyncTestRouter(handler *TripAsyncHandler, userID string) *gin.Engine {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, userID)
		c.Next()
	})
	router.POST("/agent/trips/async", handler.Create)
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

type tripAsyncTestResponse struct {
	Data struct {
		PlanType         string                          `json:"plan_type"`
		Status           string                          `json:"status"`
		Result           string                          `json:"result"`
		TripChoices      *asyncjob.TripChoices           `json:"trip_choices"`
		TripChoicesError *asyncjob.StructuredResultError `json:"trip_choices_error"`
		TripRoute        *asyncjob.TripRoute             `json:"trip_route"`
		TripRouteError   *asyncjob.StructuredResultError `json:"trip_route_error"`
		PhaseSummaries   []asyncjob.PhaseSummary         `json:"phase_summaries"`
		CurrentSummary   string                          `json:"current_summary"`
		Error            *asyncjob.TaskError             `json:"error"`
	} `json:"data"`
}

func waitForTripAsyncStatus(t *testing.T, router *gin.Engine, path string, want string) tripAsyncTestResponse {
	t.Helper()

	deadline := time.Now().Add(time.Second)
	for {
		var body tripAsyncTestResponse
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

func validTripAsyncRouteJSON() string {
	return `{
  "destination": "大连市",
  "title": "大连 1 日滨海路线",
  "summary": "围绕星海湾安排的轻量路线。",
  "days": [
    {
      "date": "2026-07-10",
      "label": "Day 1",
      "theme": "星海湾沿海",
      "stops": [
        {
          "id": "day1_stop1",
          "index": 1,
          "name": "星海广场",
          "category": "城市地标",
          "start_time": "09:00",
          "end_time": "11:00",
          "duration": "2 小时",
          "description": "适合上午慢逛的滨海广场。",
          "lat": 38.880426,
          "lng": 121.588739,
          "poi_id": "amap:B019B13TYL"
        }
      ],
      "segments": []
    }
  ],
  "source_status": {
    "live_data_available": true,
    "description": "基于可用地点信息生成。"
  }
}`
}
