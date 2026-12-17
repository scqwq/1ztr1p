package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/aimmetal-tech/1ztrip/server/internal/mapsearch"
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
	v, out, err := h.planVisit(ctx, cc, "请规划当天在西湖附近游玩和用餐，调用工具生成待确认的每日安排。", nil)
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

func TestLiveOvernightStay(t *testing.T) {
	date := os.Getenv("LIVE_OVERNIGHT_DATE")
	if date == "" {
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

	places := mapsearch.NewService(mapsearch.NewAMapClientProvider(cfg.Amap), mapsearch.NewCache(nil), slog.New(slog.NewTextHandler(io.Discard, nil)))
	h := WorkspaceHandler{Chat: svc, Planner: journey.NewPlanner(svc.JourneyProvider(), journey.LiveConnector{Places: places})}
	record := journey.Record{Workspace: journey.Workspace{Origin: "dalian", HourValue: 40, Visits: []journey.Visit{{ID: "a", City: "wuhan"}}}}
	pref := journey.SegmentPrefs{Date: date, Order: "value", ExplicitFields: []string{"date"}}
	for _, when := range []string{"下午四点之后", "晚上"} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequestWithContext(ctx, "POST", "/", nil)
		h.assistRoute(c, 1, record, AssistInput{SegmentID: "a", Preferences: &pref, Message: "我想的是，从大连出发，晚上睡卧铺到北京，到站正好是早上，然后在北京停留半天，然后" + when + "再从北京睡卧铺到武汉，到武汉的时候是早上，请帮我找找合适的路线"})
		var body struct {
			Data   PlanningReply
			ErrMsg string
		}
		if json.Unmarshal(rec.Body.Bytes(), &body) != nil || body.Data.Search == nil || body.Data.Search.Applied == nil {
			t.Fatalf("%s %d %s", when, rec.Code, body.ErrMsg)
		}
		sr := body.Data.Search
		r := sr.Applied
		t.Logf("%s applied=%+v categories=%v stats=%+v warnings=%v summary=%s", when, r, sr.Counts, sr.Stats, sr.Warnings, body.Data.Message)
		if !r.ExtendedStay || r.Via != "beijing" || r.Transport != journey.Rail || len(r.LegWindows) != 2 || r.Dates[0] != date || len(sr.Options) == 0 {
			t.Errorf("missing overnight offers for %s", when)
			continue
		}
		expected := "16:00"
		if when == "晚上" {
			expected = "18:00"
		}
		if r.LegWindows[1].DepartFrom != expected || r.MinWait != 240 || r.MaxWait != 720 {
			t.Errorf("unexpected departure or stay window for %s", when)
		}
		for _, o := range sr.Options {
			if len(o.Legs) != 2 || o.Legs[0].To.City != "beijing" || o.Legs[1].Departs.In(journey.Clock()).Format("15:04") < expected {
				t.Fatal("wrong leg sequence")
			}
			for _, leg := range o.Legs {
				hour := leg.Arrives.In(journey.Clock()).Hour()
				if hour < 6 || hour >= 10 || leg.Mode != journey.Rail || !strings.Contains(leg.Seat, "卧") {
					t.Fatal(leg)
				}
			}
		}
	}
}
