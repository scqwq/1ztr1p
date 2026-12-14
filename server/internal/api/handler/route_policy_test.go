package handler

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/agent/tools"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

type routeOffers struct{}

func (routeOffers) Simulated() bool { return true }
func (routeOffers) Search(ctx context.Context, q journey.QuoteQuery) ([]journey.Leg, error) {
	dep := q.Date.Add(7 * time.Hour)
	service := "G1"
	if q.Origin.ID == "nanjing" {
		dep = dep.Add(3 * time.Hour)
		service = "G2"
	}
	return []journey.Leg{{ID: service, Mode: journey.Rail, Seat: "二等座", FareFen: 12350,
		From:    journey.Terminal{ID: q.Origin.ID, Name: q.Origin.Name, City: q.Origin.ID},
		To:      journey.Terminal{ID: q.Destination.ID, Name: q.Destination.Name, City: q.Destination.ID},
		Departs: dep, Arrives: dep.Add(2 * time.Hour)}}, nil
}

func TestAssistRouteUsesVerifiedSummaryAndOneSnapshot(t *testing.T) {
	for _, respect := range []bool{false, true} {
		planner := journey.NewPlanner(routeOffers{}, journey.LiveConnector{})
		chat := fakeChatService{chatFunc: func(ctx context.Context, messages []*schema.Message) (agent.ChatResult, error) {
			plan, err := tools.NewWritePlanTool()
			if err != nil {
				t.Fatal(err)
			}
			_, err = plan.InvokableRun(ctx, `{"goal":"改到4日经南京","constraints":{"travel_date":"2027-02-04","via":"南京","max_budget_cny":800}}`)
			if err != nil {
				t.Fatal(err)
			}
			output, err := tools.FindSplitTicketPlans(ctx, tools.FindSplitTicketPlansParams{})
			if err != nil {
				t.Fatal(err)
			}
			plans := output["plans"].([]tools.TicketPlan)
			if len(plans) == 0 {
				t.Fatal(output)
			}
			return agent.ChatResult{Content: "tp_badbeef0 不可信价格 ¥9999 " + plans[0].PlanID}, nil
		}}
		h := WorkspaceHandler{Chat: chat, Planner: planner}
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest("POST", "/", nil)
		w := journey.Workspace{Origin: "beijing", Visits: []journey.Visit{{ID: "a", City: "shanghai"}}}
		pref := journey.SegmentPrefs{Date: "2027-02-03", Preferences: journey.Preferences{BudgetFen: 50000}, ExplicitFields: []string{"transfer", "budget_fen", "date"}}
		h.assistRoute(c, 7, journey.Record{Workspace: w}, AssistInput{SegmentID: "a", Preferences: &pref, RespectForm: respect, Message: "改到4日经南京，预算800元"})
		var body struct{ Data PlanningReply }
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Data.Search == nil {
			t.Fatal(rec.Body.String(), err)
		}
		result := body.Data.Search
		summary := body.Data.Message
		if strings.Contains(summary, "9999") || strings.Contains(summary, "tp_") || !strings.Contains(summary, "G1 · 二等座") || result.Snapshot == "" {
			t.Fatal(summary)
		}
		if respect {
			if result.Applied.Mode != journey.ModeDirect || result.Applied.Dates[0] != "2027-02-03" || result.Applied.BudgetFen != 50000 || strings.Contains(summary, "G2") {
				t.Fatal(result.Applied, summary)
			}
		} else {
			if result.Applied.Via != "nanjing" || result.Applied.Dates[0] != "2027-02-04" || result.Applied.BudgetFen != 80000 || !strings.Contains(summary, "G2") || !strings.Contains(summary, "¥247") {
				t.Fatal(result.Applied, summary)
			}
			page, err := planner.Page(7, journey.PageRequest{Snapshot: result.Snapshot, Category: "rail_transfer", Page: 1})
			if err != nil || page.Total != 1 || page.Options[0].FareFen != 24700 {
				t.Fatal(page, err)
			}
		}
		if pref.Transfer || pref.Date != "2027-02-03" || pref.BudgetFen != 50000 {
			t.Fatal("search edited the form")
		}
	}
}
