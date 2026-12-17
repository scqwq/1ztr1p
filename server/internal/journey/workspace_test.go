package journey

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/aimmetal-tech/1ztrip/server/internal/testutil"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestProposalReplacementAndIsolation(t *testing.T) {
	var p Proposals
	id := uuid.New()
	r := Record{ID: id, Revision: 7, Workspace: Workspace{Title: "原计划", Visits: []Visit{{City: "hangzhou", ID: "visit-1"}}}}
	first, err := p.Stage(11, r, uuid.Nil, Workspace{Title: "第一稿"})
	if err != nil {
		t.Fatal(err)
	}
	next, err := p.Stage(11, r, first.Token, Workspace{Title: "第二稿"})
	if err != nil {
		t.Fatal(err)
	}
	if p.Get(12, id) != nil || p.Get(11, uuid.New()) != nil || p.Get(11, id).Token != next.Token {
		t.Fatal("proposal escaped scope")
	}
	if _, err = p.Confirm(context.Background(), nil, 11, id, first.Token); !errors.Is(err, ErrStale) {
		t.Fatalf("stale confirmation = %v", err)
	}
	if _, err = p.Stage(11, r, first.Token, Workspace{Title: "迟到的结果"}); !errors.Is(err, ErrStale) {
		t.Fatalf("late result = %v", err)
	}
}
func TestConfirmedWriteWindowAcrossJourneys(t *testing.T) {
	db := testutil.OpenPostgresTx(t, &model.User{}, &model.SavedJourney{}, &model.JourneyWrite{})
	owner := model.User{Username: uuid.NewString(), PasswordHash: "test"}
	if err := db.Create(&owner).Error; err != nil {
		t.Fatal(err)
	}
	s := NewStore(db)
	ctx := context.Background()
	var p Proposals
	var last Record
	for i := range 5 {
		preview, err := p.Stage(owner.ID, Record{}, uuid.Nil, Workspace{Title: fmt.Sprint("行程", i)})
		if err != nil {
			t.Fatal(err)
		}
		last, err = p.Confirm(ctx, s, owner.ID, uuid.Nil, preview.Token)
		if err != nil {
			t.Fatal(err)
		}
		again, err := p.Confirm(ctx, s, owner.ID, uuid.Nil, preview.Token)
		if err != nil || again.ID != last.ID {
			t.Fatalf("duplicate confirmation %v", err)
		}
	}
	if _, err := s.Read(ctx, owner.ID+1, last.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatal("unexpected access", err)
	}
	if _, err := s.Commit(ctx, owner.ID, last.ID, last.Revision, last.Workspace, true); err != nil {
		t.Fatal("no-op consumed quota", err)
	}
	preview, err := p.Stage(owner.ID, last, uuid.Nil, Workspace{Title: "待确认"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = p.Confirm(ctx, s, owner.ID, last.ID, preview.Token)
	var limit LimitError
	if !errors.As(err, &limit) || limit.Wait < 1 || limit.Wait > 120 {
		t.Fatalf("sixth confirmation = %v", err)
	}
	if p.Get(owner.ID, last.ID) == nil {
		t.Fatal("limited draft lost")
	}
	if _, err = s.Commit(ctx, owner.ID, last.ID, last.Revision, Workspace{Title: "手动保存"}, false); err != nil {
		t.Fatal(err)
	}
	if _, err = p.Confirm(ctx, s, owner.ID, last.ID, preview.Token); !errors.Is(err, ErrStale) {
		t.Fatalf("manual change overwritten: %v", err)
	}
	if err = db.Model(&model.JourneyWrite{}).Where("user_id = ?", owner.ID).Update("created_at", time.Now().Add(-121*time.Second)).Error; err != nil {
		t.Fatal(err)
	}
	if _, err = s.Commit(ctx, owner.ID, uuid.Nil, 0, Workspace{Title: "下一次"}, true); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceMinuteTimesAndCityBoundaries(t *testing.T) {
	w := Workspace{
		Origin: "beijing", DepartAt: "2027-01-10T08:35",
		Return: true, ReturnBy: "arrive", ReturnAt: "2027-01-12T18:25",
		Visits: []Visit{{ID: "stop", City: "guangzhou", Arrive: "2027-01-10T14:47", Leave: "2027-01-12T09:15"}},
		Routes: map[string]SegmentPrefs{"stop": {Transfer: true, Boundaries: []string{"wuhan", "shanghai"}}},
	}
	if err := w.Normalize(); err != nil {
		t.Fatal(err)
	}
	if w.DepartAt != "2027-01-10T08:35" || w.Visits[0].Arrive != "2027-01-10T14:47" || w.ReturnAt != "2027-01-12T18:25" {
		t.Fatalf("minute values changed: %+v", w)
	}
	req := w.routeRequest()
	route, err := validate(req, false)
	if err != nil || len(route.area) != 4 {
		t.Fatalf("route=%+v, err=%v", route, err)
	}
	req.Boundaries = []string{"shanghai", "shanghai"}
	if _, err := validate(req, false); err == nil {
		t.Fatal("invalid boundary cities accepted")
	}
	w.Visits[0].Arrive = "2027-01-10T08:34"
	if err := w.Normalize(); err == nil {
		t.Fatal("minute before earliest departure accepted")
	}
}

func TestLegacyRouteRetainsSearchLimits(t *testing.T) {
	req := Request{
		Origin: "beijing", Destination: "shanghai", Dates: []string{"2027-01-10"}, Mode: ModeDirect,
		Earliest: "2027-01-10T09:00", Latest: "2027-01-10T15:30", Transport: Rail, HourValue: 65,
	}
	w := legacyWorkspace(req)
	rc, err := w.RouteContext(w.Visits[0].ID, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, got := range []Request{rc.Request, w.routeRequest()} {
		if got.Earliest != req.Earliest || got.Latest != req.Latest || got.Transport != req.Transport || got.HourValue != req.HourValue {
			t.Fatalf("legacy fields lost: %+v", got)
		}
	}
}
