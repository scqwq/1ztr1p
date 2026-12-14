package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Explicit opt-in: exercise the actual role-specific Eino runners without persistence.
func TestLiveWorkspaceAgents(t *testing.T) {
	if os.Getenv("LIVE_WORKSPACE_AGENTS") != "1" {
		t.Skip("enable configured model and provider calls explicitly")
	}
	t.Chdir("../../..")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal("config failed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Second)
	defer cancel()
	svc, err := agent.NewEinoChatService(ctx, cfg.OpenAI, cfg.Database, cfg.Agent, cfg.DynamicSkillLoader, cfg.ExternalMCP, &gorm.DB{}, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal("cannot initialize agent runtimes")
	}
	defer svc.Close()
	date := time.Now().In(journey.Clock()).AddDate(0, 0, 2).Format(time.DateOnly)
	r := journey.Request{Origin: "beijing", Destination: "shanghai", Dates: []string{date}, Mode: journey.ModeDirect, Transport: journey.Rail}
	session := &journey.TicketSession{Bound: &r, Planner: journey.NewPlanner(svc.JourneyProvider(), journey.LiveConnector{})}
	routeCtx := agent.WithRole(journey.WithTickets(ctx, session), "route")
	_, err = svc.Chat(routeCtx, scopedMessages("请先调用 write_plan，再查直达车票，验证后比较", r, "北京到上海，预算上限 900 元，携带大件行李。"))
	if err != nil || session.Result == nil {
		t.Error("route agent did not search")
	} else {
		t.Log("route result count", len(session.Result.Options), "budget", r.BudgetFen, "luggage", r.Luggage, "warnings", session.Result.Warnings)
		if r.BudgetFen != 90000 || !r.Luggage {
			t.Error("missing pre-search constraints")
		}
	}
	h := WorkspaceHandler{Chat: svc}
	cc := journey.CityContext{Name: "杭州", Visit: journey.Visit{ID: "a", City: "hangzhou", Arrive: date + "T10:00", Leave: date + "T20:00", Budget: 800, Interests: "西湖、午餐"}}
	v, out, err := h.planVisit(ctx, cc, "请规划当天在西湖附近游玩和用餐，调用工具生成待确认的每日安排。")
	if err != nil || len(v.Visit.Days) == 0 {
		t.Error("missing draft")
	} else {
		t.Log("visit days", len(v.Visit.Days), "valid", out.Review.Valid, "replanned", out.Replanned, "issues", out.Review.Issues)
	}
}

func TestLiveRoutePriority(t *testing.T) {
	if os.Getenv("LIVE_ROUTE_PRIORITY") != "1" {
		t.Skip("enable configured model and provider calls explicitly")
	}
	t.Chdir("../../..")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal("config failed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Second)
	defer cancel()
	svc, err := agent.NewEinoChatService(ctx, cfg.OpenAI, cfg.Database, cfg.Agent, cfg.DynamicSkillLoader, cfg.ExternalMCP, &gorm.DB{}, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal("cannot initialize agent runtimes")
	}
	defer svc.Close()
	day := time.Now().In(journey.Clock()).AddDate(0, 0, 2)
	date := day.Format(time.DateOnly)
	next := day.AddDate(0, 0, 1).Format(time.DateOnly)
	h := WorkspaceHandler{Chat: svc, Planner: journey.NewPlanner(svc.JourneyProvider(), journey.LiveConnector{})}
	record := journey.Record{Workspace: journey.Workspace{Origin: "beijing", Visits: []journey.Visit{{ID: "a", City: "shanghai"}}}}
	pref := journey.SegmentPrefs{Date: date, Transport: journey.Rail, Preferences: journey.Preferences{BudgetFen: 50000}, ExplicitFields: []string{"date", "transport", "budget_fen", "transfer"}}
	for _, respect := range []bool{false, true} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequestWithContext(ctx, "POST", "/", nil)
		h.assistRoute(c, 1, record, AssistInput{SegmentID: "a", RespectForm: respect, Preferences: &pref, Message: next + "出发，火车飞机都可以，允许中转，必须经南京，预算上限改成800元。"})
		var body struct{ Data PlanningReply }
		if json.Unmarshal(rec.Body.Bytes(), &body) != nil || body.Data.Search == nil || body.Data.Search.Applied == nil {
			t.Fatalf("unexpected response %d", rec.Code)
		}
		r := body.Data.Search.Applied
		t.Logf("respect=%v applied=%+v categories=%v summary=%s", respect, r, body.Data.Search.Counts, body.Data.Message)
		if respect && (r.Mode != journey.ModeDirect || r.Transport != journey.Rail || r.BudgetFen != 50000 || r.Dates[0] != date) {
			t.Error("form did not win")
		}
		if !respect && (r.Mode != journey.ModeTransfer || r.Via != "nanjing" || r.BudgetFen != 80000 || r.Dates[0] != next || r.Transport != "") {
			t.Error("language did not win")
		}
	}
}
