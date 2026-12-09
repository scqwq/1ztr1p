package journey

import (
	"context"
	"testing"
	"time"
)

func TestMandatoryTransferKeepsDirectAndFiltersTerminals(t *testing.T) {
	planner := NewPlanner(DemoProvider{}, DemoConnector{})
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
		if !insideTerminal(resolved.area, a.To) || !insideTerminal(resolved.area, b.From) {
			t.Fatalf("option uses out-of-area terminal: %+v", option)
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
	q := legSearch{connector: DemoConnector{}}
	if _, ok, err := q.connection(context.Background(), inbound, outbound, maxTransferWait); err != nil || ok {
		t.Fatalf("too-short connection: allowed=%t err=%v", ok, err)
	}
	outbound.Departs = inbound.Arrives.Add(3 * time.Hour)
	if _, ok, err := q.connection(context.Background(), inbound, outbound, maxTransferWait); err != nil || !ok {
		t.Fatalf("feasible air–rail connection: allowed=%t err=%v", ok, err)
	}
}
