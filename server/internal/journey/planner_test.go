package journey

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

type outOfAreaTerminalProvider struct{ DemoProvider }

func (p outOfAreaTerminalProvider) Search(ctx context.Context, q QuoteQuery) ([]Leg, error) {
	legs, err := p.DemoProvider.Search(ctx, q)
	outside := model.GeoPoint{Lng: 104, Lat: 30}
	for i := range legs {
		legs[i].From.Point = &outside
		legs[i].To.Point = &outside
	}
	return legs, err
}

func TestTransferAreaFiltersCitiesAndKeepsDirectOptions(t *testing.T) {
	planner := NewPlanner(outOfAreaTerminalProvider{}, DemoConnector{})
	req := Request{
		Mode: ModeTransfer, Origin: "beijing", Destination: "guangzhou", Via: "hefei",
		Boundaries: []string{"wuhan", "shanghai"}, Dates: []string{"2027-01-10"},
	}
	result, err := planner.Search(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Simulated || len(result.Direct) == 0 || len(result.Transfers) == 0 {
		t.Fatalf("want simulated direct and connecting options, got %+v", result)
	}
	resolved, err := validate(req, false)
	if err != nil {
		t.Fatal(err)
	}
	var mixed bool
	for _, option := range result.Transfers {
		a, b := option.Legs[0], option.Legs[1]
		connection := option.Connections[0]
		if a.To.City != req.Via || b.From.City != req.Via {
			t.Fatalf("option skipped required transfer: %+v", option)
		}
		via, _ := findCity(a.To.City)
		if !model.PointInTransferArea(resolved.area, via.point()) {
			t.Fatalf("option uses out-of-area city: %+v", option)
		}
		if model.PointInTransferArea(resolved.area, *a.To.Point) || model.PointInTransferArea(resolved.area, *b.From.Point) {
			t.Fatal("test fixture must have terminals outside the polygon")
		}
		if a.Mode != b.Mode {
			mixed = true
			if connection.TravelMinutes < 1 || connection.WaitMinutes < connection.TravelMinutes+connection.BufferMinutes ||
				option.FareFen != a.FareFen+b.FareFen+connection.FareFen {
				t.Fatalf("air–rail connection did not account for its ground leg: %+v", option)
			}
		}
	}
	if !mixed {
		t.Fatal("fixture should offer at least one air–rail connection")
	}
	req.Via = "chengdu"
	result, err = planner.Search(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Transfers) != 0 || len(result.Direct) == 0 {
		t.Fatalf("out-of-area city should leave only direct options: %+v", result)
	}
	if len(result.CheckedCities) != 0 || !slices.Contains(result.Warnings, "指定中转城市成都不在选区内") {
		t.Fatalf("out-of-area city reached provider: %+v", result)
	}
	req.Via = "wuhan"
	result, err = planner.Search(context.Background(), req)
	if err != nil || len(result.Transfers) == 0 {
		t.Fatalf("boundary city should be included: %+v, %v", result, err)
	}

	req.Via = ""
	result, err = planner.Search(context.Background(), req)
	if err != nil || len(result.CheckedCities) == 0 {
		t.Fatalf("expected automatic candidates: %+v, %v", result, err)
	}
	for _, name := range result.CheckedCities {
		city, ok := resolveCity(name)
		if !ok || !model.PointInTransferArea(resolved.area, city.point()) {
			t.Fatalf("automatic search used %s outside the polygon", name)
		}
	}

}

func TestTourUsesTheSelectedDepartureDateForEveryLeg(t *testing.T) {
	req := Request{
		Mode: ModeTour, Origin: "beijing", Destination: "nanning", Stopovers: []string{"changsha"},
		Dates: []string{"2027-01-10", "2027-01-12"},
	}
	result, err := NewPlanner(DemoProvider{}, DemoConnector{}).Search(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Tour) == 0 {
		t.Fatal("want at least one complete tour")
	}
	for _, option := range result.Tour {
		if len(option.Legs) != 2 || option.Legs[0].To.City != "changsha" || option.Legs[1].From.City != "changsha" {
			t.Fatalf("unexpected route: %+v", option)
		}
		for index, leg := range option.Legs {
			if day := leg.Departs.In(localTime).Format(time.DateOnly); day != req.Dates[index] {
				t.Fatalf("leg %d date = %s, want %s", index, day, req.Dates[index])
			}
		}
	}
}

func TestConnectionRejectsAFareThatLeavesBeforeTheGroundTransferFinishes(t *testing.T) {
	first, _ := findCity("beijing")
	via, _ := findCity("changsha")
	last, _ := findCity("nanning")
	base, _ := time.ParseInLocation(time.DateOnly, "2027-01-10", localTime)
	inbound := Leg{Mode: Flight, From: demoTerminal(first, Flight), To: demoTerminal(via, Flight), Arrives: base.Add(10 * time.Hour)}
	outbound := Leg{Mode: Rail, From: demoTerminal(via, Rail), To: demoTerminal(last, Rail), Departs: inbound.Arrives.Add(30 * time.Minute)}
	planner := NewPlanner(nil, DemoConnector{})
	req := Request{Origin: first.ID, Destination: last.ID, Dates: []string{"2027-01-10"}, Mode: ModeTransfer}
	inbound.ID = "flight"
	inbound.Departs = base.Add(8 * time.Hour)
	inbound.FareFen = 40000
	outbound.ID = "train"
	outbound.Arrives = base.Add(17 * time.Hour)
	outbound.FareFen = 15000
	if _, check := planner.CheckOption(context.Background(), req, []Leg{inbound, outbound}); check.Valid {
		t.Fatal("too-short connection passed")
	}
	outbound.Departs = inbound.Arrives.Add(3 * time.Hour)
	if _, check := planner.CheckOption(context.Background(), req, []Leg{inbound, outbound}); !check.Valid {
		t.Fatal(check)
	}
}
