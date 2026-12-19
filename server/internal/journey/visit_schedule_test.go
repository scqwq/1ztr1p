package journey

import (
	"slices"
	"testing"
	"time"
)

func TestIntermediateBaggageAndLodgingTransferUseTheDaySchedule(t *testing.T) {
	const day = "2027-01-11"
	visit := Visit{City: "hangzhou", Arrive: day + "T11:30", Leave: day + "T15:00",
		Lodgings: []LodgingStay{
			{ID: "a", From: day, To: day},
			{ID: "b", From: day, To: day, TransferMinutes: 45},
		},
		Baggage: []BaggageDay{{Date: day, Mode: "store", LodgingID: "a", DropAt: "12:15", PickupAt: "14:00", PickupMinutes: 30}},
		Days:    []Day{{Date: day, Stops: []Place{{Name: "博物馆", Start: "12:00", End: "13:50"}}}},
	}
	cc := CityContext{Visit: visit}
	bad := cc.Review()
	for _, code := range []string{"baggage_overlap", "lodging_transfer"} {
		if bad.Valid || !slices.ContainsFunc(bad.Issues, func(issue Issue) bool { return issue.Code == code && issue.Date == day }) {
			t.Fatalf("missing %s in %+v", code, bad)
		}
	}
	cc.Visit.Baggage[0].DropAt = "11:30"
	cc.Visit.Leave = day + "T16:30"
	if good := cc.Review(); !good.Valid {
		t.Fatalf("a free slot after pickup should work: %+v", good.Issues)
	}
}

func TestDepartureCanFollowAnActivityAfterPickup(t *testing.T) {
	const day = "2027-01-12"
	visit := Visit{City: "hangzhou", Arrive: day + "T09:00", Leave: day + "T18:00", AccessMinutes: 30,
		Lodgings: []LodgingStay{},
		Baggage:  []BaggageDay{{Date: day, Mode: "store", DropAt: "09:30", PickupAt: "12:30", PickupMinutes: 15}},
		Days:     []Day{{Date: day, Stops: []Place{{Name: "博物馆", Start: "13:30", End: "16:00"}}}},
	}
	cc := CityContext{Visit: visit, Departure: &Access{Mode: Rail, Time: time.Date(2027, 1, 12, 18, 0, 0, 0, localTime)}}
	report := cc.Review()
	if !report.Valid || report.PickupBy != "" || report.LeaveForTerminalBy != day+"T16:45" {
		t.Fatalf("departure from the last activity: %+v", report)
	}
	if point := visit.routeAccess(day, true); point == nil || point.Kind != "activity" || point.Name != "博物馆" {
		t.Fatalf("route departure anchor: %+v", point)
	}
}
