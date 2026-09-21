package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/asyncjob"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/aimmetal-tech/1ztrip/server/internal/testutil"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

func TestAsyncChatCompletionLifecycle(t *testing.T) {
	gin.SetMode(gin.TestMode)

	asyncID := "00000000-0000-0000-0000-000000000001"
	service := fakeChatService{
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			chunks := make(chan agent.ChatChunk, 2)
			errs := make(chan error)
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeTool, Content: "calling tool", ToolName: "planner"}
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "plan ready"}
			close(chunks)
			close(errs)
			return agent.ChatStream{Chunks: chunks, Errors: errs}
		},
	}
	handler := newAsyncTestHandler(service, asyncID)
	router := newAsyncTestRouter(handler, "1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/agent/v1/chat/completions/async", strings.NewReader(`{"messages":[{"role":"user","content":"make a plan"}]}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusAccepted, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"async_id":"`+asyncID+`"`) {
		t.Fatalf("body missing async id: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"plan_type":"async_plan"`) {
		t.Fatalf("body missing async plan type: %s", rec.Body.String())
	}

	body := waitForAsyncStatus(t, router, "/async/"+asyncID, "succeeded")
	if body.Data.Result != "plan ready" {
		t.Fatalf("result = %q, want plan ready", body.Data.Result)
	}
	if len(body.Data.Chunks) != 2 {
		t.Fatalf("chunks len = %d, want 2; body = %+v", len(body.Data.Chunks), body.Data)
	}
	if body.Data.Graph.Version != "v1" {
		t.Fatalf("graph version = %q, want v1", body.Data.Graph.Version)
	}
	if len(body.Data.Graph.PhaseNodes) == 0 {
		t.Fatal("graph should include phase nodes")
	}
}

func TestAsyncChatCompletionStoresGenUIChunksOutsideResult(t *testing.T) {
	gin.SetMode(gin.TestMode)

	asyncID := "00000000-0000-0000-0000-000000000005"
	service := fakeChatService{
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			chunks := make(chan agent.ChatChunk, 3)
			errs := make(chan error)
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "文本计划"}
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeGenUI, ToolName: "genui_tool", Content: `{"version":"v0.9","createSurface":{"surfaceId":"route","catalogId":"com.1ztrip.travel_catalog"}}`}
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "完成"}
			close(chunks)
			close(errs)
			return agent.ChatStream{Chunks: chunks, Errors: errs}
		},
	}
	handler := newAsyncTestHandler(service, asyncID)
	router := newAsyncTestRouter(handler, "1")

	submitAsyncTestRequest(t, router)
	body := waitForAsyncStatus(t, router, "/async/"+asyncID, "succeeded")
	if body.Data.Result != "文本计划完成" {
		t.Fatalf("result = %q, want text-only plan", body.Data.Result)
	}
	if len(body.Data.Chunks) != 3 {
		t.Fatalf("chunks len = %d, want 3", len(body.Data.Chunks))
	}
	if body.Data.Chunks[1].Type != agent.ChunkTypeGenUI {
		t.Fatalf("chunk type = %q, want genui", body.Data.Chunks[1].Type)
	}
	if len(body.Data.Graph.PhaseNodes) == 0 {
		t.Fatal("graph should still render phase nodes")
	}
}

func TestAsyncChatCompletionReturnsPresentation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	asyncID := "00000000-0000-0000-0000-000000000006"
	service := fakeChatService{
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			chunks := make(chan agent.ChatChunk, 1)
			errs := make(chan error)
			chunks <- agent.ChatChunk{Type: agent.ChunkTypeText, Content: "```json plan_presentation\n" + `{
  "presentation_schema_version": "async_plan_v1",
  "plan_type": "ticket_plan",
  "title": "北京到大连",
  "summary": "推荐经南京南中转。",
  "notices": [],
  "ticket_options": [{
    "id": "plan_a",
    "label": "方案 A：经南京南中转",
    "route_summary": "北京南 -> 南京南 -> 大连北",
    "transfer_count": 1
  }],
  "timeline_sections": []
}` + "\n```"}
			close(chunks)
			close(errs)
			return agent.ChatStream{Chunks: chunks, Errors: errs}
		},
	}
	handler := newAsyncTestHandler(service, asyncID)
	router := newAsyncTestRouter(handler, "1")

	submitAsyncTestRequest(t, router)
	body := waitForAsyncStatus(t, router, "/async/"+asyncID, "succeeded")
	if body.Data.Presentation == nil {
		t.Fatal("presentation should be returned")
	}
	if len(body.Data.Presentation.TicketOptions) != 1 {
		t.Fatalf("ticket options len = %d, want 1", len(body.Data.Presentation.TicketOptions))
	}
	if strings.Contains(body.Data.Result, "plan_presentation") {
		t.Fatalf("result should not expose presentation JSON: %q", body.Data.Result)
	}
}

func TestAsyncQueryByIDParameter(t *testing.T) {
	gin.SetMode(gin.TestMode)

	asyncID := "00000000-0000-0000-0000-000000000002"
	service := fakeChatService{
		streamFunc: func(context.Context, []*schema.Message) agent.ChatStream {
			chunks := make(chan agent.ChatChunk)
			errs := make(chan error)
			close(chunks)
			close(errs)
			return agent.ChatStream{Chunks: chunks, Errors: errs}
		},
	}
	handler := newAsyncTestHandler(service, asyncID)
	router := newAsyncTestRouter(handler, "1")

	submitAsyncTestRequest(t, router)
	body := waitForAsyncStatus(t, router, "/async?id="+asyncID, "succeeded")
	if body.Data.AsyncID != asyncID {
		t.Fatalf("async_id = %q, want %q", body.Data.AsyncID, asyncID)
	}
}

func TestAsyncQueryRejectsInvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := newAsyncTestHandler(fakeChatService{}, "00000000-0000-0000-0000-000000000003")
	router := newAsyncTestRouter(handler, "1")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/async/not-a-uuid", nil)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"errcode":30004`) {
		t.Fatalf("body missing invalid uuid errcode: %s", rec.Body.String())
	}
}

func TestAsyncQueryRejectsOtherUsersTask(t *testing.T) {
	gin.SetMode(gin.TestMode)

	asyncID := "00000000-0000-0000-0000-000000000004"
	handler := newAsyncTestHandler(fakeChatService{}, asyncID)
	router := newAsyncTestRouter(handler, "1")
	submitAsyncTestRequest(t, router)

	otherUserRouter := newAsyncTestRouter(handler, "2")
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/async/"+asyncID, nil)
	otherUserRouter.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusForbidden, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"errcode":20003`) {
		t.Fatalf("body missing permission denied errcode: %s", rec.Body.String())
	}
}

func TestAsyncPersistedTaskCanBeRestoredFromStore(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.AsyncPlanTask{})
	user := model.User{Username: "async-user-restore", PasswordHash: "hashed"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	asyncID := "00000000-0000-0000-0000-000000000101"
	store := asyncjob.NewGormStore(db)
	snapshot := asyncjob.Snapshot{
		AsyncID:   asyncID,
		Status:    asyncjob.StatusSucceeded,
		UserID:    user.ID,
		Title:     "杭州两日游",
		Prompt:    "杭州两日游",
		Chunks:    []agent.ChatChunk{{Type: agent.ChunkTypeText, Content: "plan"}},
		Result:    "plan",
		CreatedAt: time.Now().Add(-time.Hour),
		UpdatedAt: time.Now(),
	}
	if err := store.Create(context.Background(), snapshot, snapshot.Title, snapshot.Prompt, []byte(`{}`), "async_plan"); err != nil {
		t.Fatalf("create async task: %v", err)
	}
	if err := store.UpdateSucceeded(context.Background(), asyncID, "plan", time.Now()); err != nil {
		t.Fatalf("mark succeeded: %v", err)
	}
	if err := store.UpdatePhaseSummaries(context.Background(), asyncID, []asyncjob.PhaseSummary{{
		PhaseID:   "phase_result",
		Title:     "最终摘要",
		Summary:   "杭州两日游摘要",
		Status:    asyncjob.GraphNodeSucceeded,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}}, "杭州两日游摘要", time.Now()); err != nil {
		t.Fatalf("update phase summaries: %v", err)
	}
	manager := asyncjob.NewManager(fakeChatService{}, nil, asyncjob.WithStore(store))
	handler := NewAsyncHandler(NewChatHandler(fakeChatService{}), manager)
	router := newAsyncTestRouter(handler, fmt.Sprint(user.ID))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/async/"+asyncID, nil)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"result":"plan"`) || !strings.Contains(rec.Body.String(), `"title":"杭州两日游"`) || !strings.Contains(rec.Body.String(), `"plan_type":"async_plan"`) || !strings.Contains(rec.Body.String(), `"current_summary":"杭州两日游摘要"`) {
		t.Fatalf("body missing persisted task data: %s", rec.Body.String())
	}
}

func TestAsyncTaskListDeleteAndRecovery(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := testutil.OpenPostgresTx(t, &model.User{}, &model.Conversation{}, &model.AsyncPlanTask{})
	user := model.User{Username: "async-user-list", PasswordHash: "hashed"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	otherUser := model.User{Username: "async-user-other", PasswordHash: "hashed"}
	if err := db.Create(&otherUser).Error; err != nil {
		t.Fatalf("create other user: %v", err)
	}
	store := asyncjob.NewGormStore(db)
	now := time.Now()
	rows := []asyncjob.Snapshot{
		{AsyncID: "00000000-0000-0000-0000-000000000201", Status: asyncjob.StatusSucceeded, UserID: user.ID, Title: "旧任务", Prompt: "旧任务", Result: "old", CreatedAt: now.Add(-2 * time.Hour), UpdatedAt: now.Add(-2 * time.Hour)},
		{AsyncID: "00000000-0000-0000-0000-000000000202", PlanType: "async_plan", Status: asyncjob.StatusPending, UserID: user.ID, Title: "新任务", Prompt: "新任务", CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-time.Hour)},
		{AsyncID: "00000000-0000-0000-0000-000000000203", Status: asyncjob.StatusSucceeded, UserID: otherUser.ID, Title: "他人任务", Prompt: "他人任务", CreatedAt: now, UpdatedAt: now},
	}
	planTypes := []string{"ticket_async_plan", rows[1].PlanType, "async_plan"}
	for index, row := range rows {
		if err := store.Create(context.Background(), row, row.Title, row.Prompt, []byte(`{}`), planTypes[index]); err != nil {
			t.Fatalf("create task %s: %v", row.AsyncID, err)
		}
	}
	manager := asyncjob.NewManager(fakeChatService{}, nil, asyncjob.WithStore(store), asyncjob.WithNow(func() time.Time { return now }))
	if err := manager.MarkInterrupted(context.Background()); err != nil {
		t.Fatalf("mark interrupted: %v", err)
	}
	handler := NewAsyncHandler(NewChatHandler(fakeChatService{}), manager)
	router := newAsyncTestRouter(handler, fmt.Sprint(user.ID))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/async/tasks?page=1&page_size=10", nil)
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var listBody struct {
		Data struct {
			Tasks      []asyncjob.Snapshot `json:"tasks"`
			Pagination struct {
				Total int64 `json:"total"`
			} `json:"pagination"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listBody); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if listBody.Data.Pagination.Total != 2 || len(listBody.Data.Tasks) != 2 {
		t.Fatalf("list returned total=%d len=%d, want 2", listBody.Data.Pagination.Total, len(listBody.Data.Tasks))
	}
	if listBody.Data.Tasks[0].AsyncID != "00000000-0000-0000-0000-000000000202" {
		t.Fatalf("first task = %s, want newest task", listBody.Data.Tasks[0].AsyncID)
	}
	if listBody.Data.Tasks[0].Status != asyncjob.StatusFailed || listBody.Data.Tasks[0].Error == nil {
		t.Fatalf("pending task should be failed after recovery: %+v", listBody.Data.Tasks[0])
	}
	if listBody.Data.Tasks[0].PlanType != "async_plan" || listBody.Data.Tasks[1].PlanType != "ticket_async_plan" {
		t.Fatalf("list returned plan types = %q, %q", listBody.Data.Tasks[0].PlanType, listBody.Data.Tasks[1].PlanType)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/async/00000000-0000-0000-0000-000000000201", nil)
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/async/00000000-0000-0000-0000-000000000201", nil)
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get deleted status = %d, want %d; body = %s", rec.Code, http.StatusNotFound, rec.Body.String())
	}

	otherRouter := newAsyncTestRouter(handler, fmt.Sprint(otherUser.ID))
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/async/00000000-0000-0000-0000-000000000202", nil)
	otherRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete other user status = %d, want %d; body = %s", rec.Code, http.StatusNotFound, rec.Body.String())
	}
}

func newAsyncTestHandler(service fakeChatService, asyncID string) *AsyncHandler {
	manager := asyncjob.NewManager(
		service,
		nil,
		asyncjob.WithIDGenerator(func() string { return asyncID }),
		asyncjob.WithTimeout(time.Second),
	)
	return NewAsyncHandler(NewChatHandler(service), manager)
}

func newAsyncTestRouter(handler *AsyncHandler, userID string) *gin.Engine {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, userID)
		c.Next()
	})
	router.POST("/agent/v1/chat/completions/async", handler.CreateChatCompletion)
	router.GET("/async", handler.Get)
	router.GET("/async/tasks", handler.List)
	router.GET("/async/:async_id", handler.Get)
	router.DELETE("/async/:async_id", handler.Delete)
	return router
}

func submitAsyncTestRequest(t *testing.T, router *gin.Engine) {
	t.Helper()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/agent/v1/chat/completions/async", strings.NewReader(`{"messages":[{"role":"user","content":"make a plan"}]}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("submit status = %d, want %d; body = %s", rec.Code, http.StatusAccepted, rec.Body.String())
	}
}

func waitForAsyncStatus(t *testing.T, router *gin.Engine, path string, want string) struct {
	ErrCode int `json:"errcode"`
	Data    struct {
		AsyncID        string                          `json:"async_id"`
		Status         string                          `json:"status"`
		Chunks         []agent.ChatChunk               `json:"chunks"`
		Result         string                          `json:"result"`
		Graph          asyncjob.AsyncGraph             `json:"graph"`
		PhaseSummaries []asyncjob.PhaseSummary         `json:"phase_summaries"`
		CurrentSummary string                          `json:"current_summary"`
		Presentation   *asyncjob.AsyncPlanPresentation `json:"presentation"`
	} `json:"data"`
} {
	t.Helper()

	var body struct {
		ErrCode int `json:"errcode"`
		Data    struct {
			AsyncID        string                          `json:"async_id"`
			Status         string                          `json:"status"`
			Chunks         []agent.ChatChunk               `json:"chunks"`
			Result         string                          `json:"result"`
			Graph          asyncjob.AsyncGraph             `json:"graph"`
			PhaseSummaries []asyncjob.PhaseSummary         `json:"phase_summaries"`
			CurrentSummary string                          `json:"current_summary"`
			Presentation   *asyncjob.AsyncPlanPresentation `json:"presentation"`
		} `json:"data"`
	}
	deadline := time.Now().Add(time.Second)
	for {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("query status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("response is not JSON: %v", err)
		}
		if body.ErrCode != 0 {
			t.Fatalf("errcode = %d, want 0; body = %s", body.ErrCode, rec.Body.String())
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
