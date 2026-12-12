package handler

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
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
