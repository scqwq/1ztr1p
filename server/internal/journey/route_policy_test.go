package journey

import (
	"context"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/tool"
)

func TestRoutePriority(t *testing.T) {
	base := Request{Origin: "beijing", Destination: "shanghai", Dates: []string{"2027-02-03"}, Mode: ModeDirect, Transport: Rail, Order: "price", HourValue: 40, Preferences: Preferences{BudgetFen: 50000, Luggage: true}}
	extra := Request{Origin: "dalian", Destination: "xian", Dates: []string{"2027-02-04"}, Via: "nanjing", Transport: Flight, Order: "time", Preferences: Preferences{BudgetFen: 80000, MaxTransfers: 2, AvoidEarly: true}}
	seg := Segment{DepartAfter: "2027-02-03T10:00", ArriveBy: "2027-02-05T12:00"}
	fields := SegmentPrefs{ExplicitFields: []string{"budget_fen", "date", "transport", "transfer", "avoid_early", "order"}}
	r, err := NewRoutePolicy(seg, fields, false).merge(base, extra, nil)
	if err != nil || r.Mode != ModeTransfer || r.Via != "nanjing" || r.BudgetFen != 80000 || r.Dates[0] != "2027-02-04" || r.Transport != Flight || !r.AvoidEarly || !r.Luggage || r.Order != "time" || r.MaxTransfers != 2 || r.Origin != base.Origin || r.Destination != base.Destination {
		t.Fatal(r, err)
	}
	r, err = NewRoutePolicy(seg, fields, true).merge(base, extra, nil)
	if err != nil || r.Mode != ModeDirect || r.Via != "" || r.BudgetFen != 50000 || r.Dates[0] != base.Dates[0] || r.Transport != Rail || r.AvoidEarly || r.Order != "price" {
		t.Fatal(r, err)
	}
	fields.ExplicitFields = []string{"budget_fen"}
	r, err = NewRoutePolicy(seg, fields, true).merge(base, extra, nil)
	if err != nil || r.Mode != ModeTransfer || r.Via != "nanjing" || r.BudgetFen != 50000 || r.Dates[0] != "2027-02-04" {
		t.Fatal(r, err)
	}
	r, err = NewRoutePolicy(seg, fields, false).merge(base, Request{Preferences: Preferences{PreferredVia: "xuzhou", PreferAirRail: true}}, []string{"luggage"})
	if err != nil || r.Transport != "" || !r.PreferAirRail || r.Mode != ModeTransfer || r.Via != "" || r.PreferredVia != "xuzhou" || r.Luggage || r.BudgetFen != 50000 {
		t.Fatal(r, err)
	}
	r, err = NewRoutePolicy(seg, fields, false).merge(r, Request{Mode: ModeDirect}, []string{"budget_fen"})
	if err != nil || r.Mode != ModeDirect || r.PreferredVia != "" || r.PreferAirRail || r.BudgetFen != 0 {
		t.Fatal(r, err)
	}
}

func TestOldSeatRestrictionDoesNotExcludeNewTravelMode(t *testing.T) {
	r := directQuery()
	r.Transport = Rail
	r.Seats = []string{"二等座"}
	r.MinWait = 90
	r.MaxWait = 180
	r.Mode = ModeTransfer
	p := NewRoutePolicy(Segment{}, SegmentPrefs{}, false)
	x := Request{Preferences: Preferences{PreferAirRail: true, MaxWait: 60}}
	got, err := p.merge(r, x, nil)
	if err != nil || got.Transport != "" || len(got.Seats) != 0 || len(got.PreferredSeats) != 1 || got.MinWait != 0 || got.MaxWait != 60 {
		t.Fatal(got, err)
	}
}

func TestRouteWindowAndInvalidChanges(t *testing.T) {
	p := NewRoutePolicy(Segment{DepartAfter: "2027-02-03T12:00", ArriveBy: "2027-02-04T20:00"}, SegmentPrefs{}, false)
	base := directQuery()
	r, e := p.merge(base, Request{Earliest: "2027-02-03T08:00", Latest: "2027-02-05T20:00"}, nil)
	if e != nil || r.Earliest != p.DepartAfter || r.Latest != p.ArriveBy {
		t.Fatal(r, e)
	}
	for _, x := range []Request{
		{Dates: []string{"2027-02-05"}}, {Via: "missing"}, {Preferences: Preferences{MaxTransfers: 3}}, {Preferences: Preferences{MaxWait: 361}},
	} {
		session := TicketSession{Bound: &base, Policy: p}
		if _, err := session.Refine(x); err == nil {
			t.Fatal(x)
		}
		if _, _, err := session.Finish(t.Context()); err == nil {
			t.Fatal("failed refinement fell back to old conditions")
		}
	}
}

type softHubProvider struct{}

func (softHubProvider) Simulated() bool { return true }
func (softHubProvider) Search(_ context.Context, q QuoteQuery) ([]Leg, error) {
	d := q.Date.Add(8 * time.Hour)
	if q.Origin.ID != "beijing" {
		d = d.Add(2 * time.Hour)
	}
	return []Leg{{ID: q.Origin.ID + "-" + q.Destination.ID, From: Terminal{ID: "A", City: q.Origin.ID}, To: Terminal{ID: "A", City: q.Destination.ID}, Mode: Rail, Departs: d, Arrives: d.Add(time.Hour), FareFen: 10000}}, nil
}
func TestPreferredHubPreservesOtherCandidates(t *testing.T) {
	r := directQuery()
	r.Mode = ModeTransfer
	r.PreferredVia = "xuzhou"
	res, err := NewPlanner(softHubProvider{}, LiveConnector{}).Search(t.Context(), r)
	if err != nil || len(res.Direct) == 0 || len(res.Transfers) < 2 || res.Options[0].Legs[0].To.City != "xuzhou" {
		t.Fatal(err, res.CheckedCities)
	}
}

func TestPreferredSeatFallsBackUnderBudget(t *testing.T) {
	r := directQuery()
	r.Transport = Rail
	r.PreferredSeats = []string{"硬卧"}
	p := NewPlanner(NewMCPProvider([]tool.BaseTool{
		fixtureTool{"get-station-code-of-citys", "{}"},
		fixtureTool{"get-tickets", `[{"start_train_code":"T1","from_station_telecode":"A","to_station_telecode":"B","start_time":"08:00","arrive_time":"09:00","lishi":"01:00","prices":[{"num":2,"price":80,"seat_name":"硬座"},{"num":1,"price":200,"seat_name":"硬卧"}]}]`},
	}), LiveConnector{})
	p.now = fixtureTime(r.Dates[0])
	for budget, want := range map[int]int{10000: 8000, 25000: 20000} {
		r.BudgetFen = budget
		res, err := p.Search(t.Context(), r)
		if err != nil || len(res.Options) != 1 || res.Options[0].FareFen != want || res.Options[0].Legs[0].FareFen != want {
			t.Fatal(err, res.Options)
		}
	}
}
