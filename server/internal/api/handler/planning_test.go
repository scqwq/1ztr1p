package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/aimmetal-tech/1ztrip/server/internal/agent"
	"github.com/aimmetal-tech/1ztrip/server/internal/agent/tools"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/aimmetal-tech/1ztrip/server/internal/testutil"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestCityRepairKeepsOnlyTheAffectedBaggageDay(t *testing.T) {
	const day = "2027-01-10"
	const other = "2027-01-11"
	old := journey.Visit{Baggage: []journey.BaggageDay{
		{Date: day, Mode: "store", DropAt: "09:00"},
		{Date: other, Mode: "carry"},
	}}
	next := journey.Visit{ArrivalMinutes: 30, Baggage: []journey.BaggageDay{
		{Date: day, Mode: "store", DropAt: "11:00"},
		{Date: other, Mode: "store", DropAt: "08:00"},
	}}
	r := journey.VisitReview{Check: journey.Check{Issues: []journey.Issue{{Code: "baggage_drop", Date: day}}}}
	fixed := localRepair(old, next, r)
	if fixed.BaggageOn(day).DropAt != "11:00" || fixed.BaggageOn(other).Mode != "carry" || fixed.ArrivalMinutes != 30 || old.BaggageOn(day).DropAt != "09:00" {
		t.Fatalf("repair scope: %+v", fixed)
	}
}

func TestManualCitySaveReturnsReviewAndAllowsAcknowledgedDraft(t *testing.T) {
	const day = "2027-01-10"
	input := WorkspaceInput{
		CitySave: &CitySaveOptions{VisitID: "one"},
		Workspace: journey.Workspace{Origin: "beijing", Visits: []journey.Visit{{ID: "one", City: "hangzhou",
			Arrive: day + "T09:00", Leave: day + "T16:00",
			Days: []journey.Day{{Date: day, Stops: []journey.Place{{Name: "游览", Start: "15:30", End: "16:30"}}}},
		}}},
	}
	makeContext := func() (*gin.Context, *httptest.ResponseRecorder) {
		body, _ := json.Marshal(input)
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPut, "/", bytes.NewReader(body))
		c.Params = gin.Params{{Key: "id", Value: "new"}}
		c.Set(middleware.ContextUserIDKey, "1")
		return c, recorder
	}
	h := WorkspaceHandler{}
	c, recorder := makeContext()
	h.Save(c)
	if recorder.Code != http.StatusUnprocessableEntity || !strings.Contains(recorder.Body.String(), "outside_visit") {
		t.Fatalf("manual save review: %d %s", recorder.Code, recorder.Body.String())
	}
	input.CitySave.AllowConflicts = true
	c, recorder = makeContext()
	if !h.reviewCitySave(c, 1, uuid.Nil, &input) {
		t.Fatalf("acknowledged draft: %d %s", recorder.Code, recorder.Body.String())
	}
	input.Revision++
	c, recorder = makeContext()
	if h.reviewCitySave(c, 1, uuid.Nil, &input) || recorder.Code != http.StatusConflict {
		t.Fatalf("acknowledged draft must keep the review revision: %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestLocalRepairBoundedAndNoDatabaseWrite(t *testing.T) {
	ctx := context.Background()
	selected, err := tools.ForRole("city", nil)
	if err != nil {
		t.Fatal(err)
	}
	var proposal tool.InvokableTool
	for _, base := range selected {
		info, _ := base.Info(ctx)
		if info.Name == "propose_visit_changes" {
			proposal = base.(tool.InvokableTool)
		}
	}
	for _, kind := range []string{"budget", "station", "closed", "ok"} {
		t.Run(kind, func(t *testing.T) {
			n := 0
			cc := journey.CityContext{Visit: journey.Visit{ID: "one", City: "hangzhou", Hotel: "stay", Budget: 500, Days: []journey.Day{{Date: "2027-01-10", Plan: "keep"}}}}
			if kind == "station" {
				cc.Visit.EarliestOut = "08:00"
				cc.Visit.AccessMinutes = 65
				cc.Departure = &journey.Access{Mode: journey.Rail, Time: time.Date(2027, 1, 12, 9, 0, 0, 0, journey.Clock())}
			}
			h := WorkspaceHandler{Chat: fakeChatService{chatFunc: func(ctx context.Context, msgs []*schema.Message) (agent.ChatResult, error) {
				n++
				if n == 2 && !strings.Contains(msgs[0].Content, "issues") {
					t.Fatal("repair missing issue")
				}
				cost := 300
				if kind == "budget" && n == 1 {
					cost = 800
				}
				body, _ := json.Marshal(map[string]any{"hotel_cost": cost, "days": []journey.Day{{Date: "2027-01-11", Plan: "museum", Stops: []journey.Place{{Name: "museum", Start: "10:00", End: "12:00", Closed: kind == "closed" && n == 1}}}}})
				_, err := proposal.InvokableRun(ctx, string(body))
				return agent.ChatResult{Content: "draft"}, err
			}}}
			next, out, err := h.planVisit(ctx, cc, "plan", nil)
			if err != nil || out.Review == nil || out.Proposal != nil || next.Visit.Days[0].Plan != "keep" {
				t.Fatal(out, err)
			}
			if kind == "ok" && n != 1 || kind != "ok" && (n != 2 || !out.Replanned) {
				t.Fatalf("rounds = %d", n)
			}
			if out.Review.Valid != (kind != "station") {
				t.Fatal(out.Review)
			}
		})
	}
}

func TestVisitProposalNeedsConfirmation(t *testing.T) {
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.SavedJourney{}, &model.JourneyWrite{})
	u := model.User{Username: uuid.NewString(), PasswordHash: "test"}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	store := journey.NewStore(db)
	w := journey.Workspace{Title: "private-trip", Origin: "beijing", Visits: []journey.Visit{{ID: "one", City: "hangzhou", Hotel: "private-first"}, {ID: "two", City: "shanghai"}, {ID: "three", City: "hangzhou", Hotel: "third"}}}
	saved, err := store.Commit(context.Background(), u.ID, uuid.Nil, 0, w, false)
	if err != nil {
		t.Fatal(err)
	}
	h := WorkspaceHandler{Store: store, Chat: fakeChatService{chatFunc: func(ctx context.Context, msgs []*schema.Message) (agent.ChatResult, error) {
		for _, m := range msgs {
			if strings.Contains(m.Content, "private-") {
				t.Fatalf("unrelated context: %s", m.Content)
			}
		}
		turn := journey.DraftFrom(ctx)
		if turn == nil || turn.City == nil || turn.City.Visit.ID != "three" {
			t.Fatal("scope missing")
		}
		v := turn.City.Visit
		v.Hotel = "updated"
		turn.Visit = &v
		return agent.ChatResult{Content: "preview"}, nil
	}}}
	input := AssistInput{Mode: "city", VisitID: "three", History: []TurnMessage{{Role: "user", Content: "private-other-chat"}}}
	body, _ := json.Marshal(input)
	run := func(owner uint) int {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		c.Set(middleware.ContextUserIDKey, strconv.Itoa(int(owner)))
		c.Params = gin.Params{{Key: "id", Value: saved.ID.String()}}
		h.Assist(c)
		return rec.Code
	}
	if status := run(u.ID + 1); status != 404 {
		t.Fatalf("other user status %d", status)
	}
	if status := run(u.ID); status != 200 {
		t.Fatalf("owner status %d", status)
	}
	current, err := store.Read(context.Background(), u.ID, saved.ID)
	if err != nil || current.Revision != saved.Revision || current.Workspace.Visits[2].Hotel != "third" {
		t.Fatalf("write without confirmation: %v, %v", current, err)
	}
	pending := h.Pending.Get(u.ID, saved.ID)
	if pending == nil || pending.After.Visits[0].Hotel != "private-first" || pending.After.Visits[2].Hotel != "updated" {
		t.Fatal("proposal crossed visits")
	}
	var count int64
	if err := db.Model(&model.JourneyWrite{}).Where("user_id = ?", u.ID).Count(&count).Error; err != nil || count != 0 {
		t.Fatal("staging consumed quota", err)
	}
}

func TestCityPlannerPreferencePriorityAndConfirmedLodging(t *testing.T) {
	ctx := t.Context()
	selected, err := tools.ForRole("city", nil)
	if err != nil {
		t.Fatal(err)
	}
	var proposal tool.InvokableTool
	for _, candidate := range selected {
		info, _ := candidate.Info(ctx)
		if info.Name == "propose_visit_changes" {
			proposal = candidate.(tool.InvokableTool)
		}
	}
	if proposal == nil {
		t.Fatal("city proposal tool missing")
	}
	visit := journey.Visit{
		ID: "one", City: "hangzhou", Arrive: "2027-01-10T08:00", Leave: "2027-01-11T17:00",
		Hotel: "已选分店", LodgingMode: "place", HotelAddress: "中山路 2 号", HotelPOI: "poi-2",
		HotelPoint: &model.GeoPoint{Lng: 120.15, Lat: 30.25},
		Budget:     600, EarliestOut: "08:00", ExplicitFields: []string{"budget", "earliest_out", "late_start"},
	}
	for _, tt := range []struct {
		name       string
		respect    bool
		wantBudget int
		wantOut    string
		wantLate   bool
	}{
		{"description", false, 800, "10:00", true},
		{"form", true, 600, "08:00", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			question := "预算 800，每天 10 点出门，想看博物馆"
			h := WorkspaceHandler{Chat: fakeChatService{chatFunc: func(ctx context.Context, msgs []*schema.Message) (agent.ChatResult, error) {
				if msgs[1].Content != question || !strings.Contains(msgs[0].Content, visit.HotelAddress) {
					t.Fatalf("wrong planning context: %v", msgs)
				}
				_, err := proposal.InvokableRun(ctx, `{"hotel":"同名的其他分店","budget":800,"earliest_out":"10:00","late_start":true,"interests":"博物馆"}`)
				return agent.ChatResult{Content: "preview"}, err
			}}}
			got, reply, err := h.planVisit(ctx, journey.CityContext{Visit: visit}, question, visit.CityLocks(tt.respect))
			if err != nil || reply.Review == nil || !reply.Review.Valid || reply.CityApplied == nil {
				t.Fatalf("planning failed: %+v %v", reply, err)
			}
			v := got.Visit
			if v.Budget != tt.wantBudget || v.EarliestOut != tt.wantOut || v.LateStart != tt.wantLate || v.Interests != "博物馆" {
				t.Fatalf("wrong effective preferences: %+v", v)
			}
			if v.Hotel != visit.Hotel || v.HotelAddress != visit.HotelAddress || v.HotelPoint != visit.HotelPoint || v.Arrive != visit.Arrive || v.Leave != visit.Leave {
				t.Fatalf("fixed lodging or stay changed: %+v", v)
			}
		})
	}
}
