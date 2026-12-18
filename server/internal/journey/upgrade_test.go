package journey

import (
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/components/tool"
)

func TestRailPresaleReferencesStayOutOfLiveOffers(t *testing.T) {
	p := NewPlanner(NewMCPProvider([]tool.BaseTool{
		fixtureTool{"get-station-code-of-citys", `{}`},
		fixtureTool{"get-tickets", `[{"start_train_code":"G1","from_station":"北京南","to_station":"上海虹桥","from_station_telecode":"VNP","to_station_telecode":"AOH","start_time":"08:00","arrive_time":"13:00","lishi":"05:00","prices":[{"num":"无","price":500,"seat_name":"二等座"}]}]`},
		fixtureTool{"get-train-route-stations", `[{"station_name":"北京南","station_train_code":"G1","start_time":"08:00","arrive_day_str":"当日"},{"station_name":"上海虹桥","station_train_code":"G1","arrive_time":"13:00","arrive_day_str":"当日"}]`},
	}), LiveConnector{})
	p.now = func() time.Time { return time.Date(2027, 1, 1, 13, 0, 0, 0, localTime) }
	req := Request{Mode: ModeDirect, Transport: Rail, Origin: "beijing", Destination: "shanghai", Dates: []string{"2027-01-16"}}
	result, err := p.Search(t.Context(), req)
	if err != nil || len(result.RailNotices) != 1 || result.RailNotices[0].ExpectedSaleOn != "2027-01-02" {
		t.Fatalf("presale notice: %+v %v", result.RailNotices, err)
	}
	refs := result.RailNotices[0].References
	if len(refs) != 1 || refs[0].Train != "G1" || len(refs[0].ObservedOn) < 2 || !refs[0].TargetListed {
		t.Fatalf("references: %+v", refs)
	}
	p.Publish(1, &result)
	if result.Snapshot != "" || len(result.Options)+len(result.Direct)+len(result.Transfers) != 0 || result.AvailableSeats != nil || result.Stats.Calls > 5 {
		t.Fatalf("reference escaped into live offers: %+v", result)
	}
	req.Dates[0] = "2027-01-15"
	result, err = p.Search(t.Context(), req)
	if err != nil || len(result.RailNotices) > 0 || len(result.Options) > 0 || result.Stats.RailRows != 1 {
		t.Fatalf("last presale day: %+v %v", result, err)
	}
}

func TestCityLodgingAndBaggageFollowDates(t *testing.T) {
	a := &model.GeoPoint{Lng: 120.15, Lat: 30.25}
	b := &model.GeoPoint{Lng: 120.19, Lat: 30.26}
	visit := Visit{ID: "one", City: "hangzhou", AccessMinutes: 30, Arrive: "2027-01-10T09:00", Leave: "2027-01-12T18:00",
		Lodgings: []LodgingStay{
			{ID: "a", From: "2027-01-10", To: "2027-01-11", Hotel: "A", LodgingMode: "manual", HotelPoint: a, Cost: 200},
			{ID: "b", From: "2027-01-11", To: "2027-01-12", Hotel: "B", LodgingMode: "manual", HotelPoint: b, Cost: 300, TransferMinutes: 25},
		}, Baggage: []BaggageDay{{Date: "2027-01-12", Mode: "carry"}}}
	cc := CityContext{Visit: visit, Departure: &Access{Time: time.Date(2027, 1, 12, 18, 0, 0, 0, localTime), Mode: Rail}}
	carry := cc.Review()
	if !carry.Valid || carry.KnownCost != 500 || carry.LeaveForTerminalBy != "2027-01-12T16:45" || carry.PickupBy != "" || carry.LatestCheckout != "" || len(carry.LodgingTransfers) != 1 || carry.LodgingTransfers[0].Minutes != 25 {
		t.Fatalf("carry: %+v", carry)
	}
	cc.Visit.Baggage = []BaggageDay{{Date: "2027-01-12", Mode: "store", LodgingID: "a", PickupMinutes: 20}}
	store := cc.Review()
	if !store.Valid || store.PickupBy != "2027-01-12T16:25" {
		t.Fatalf("store: %+v", store)
	}
	w := Workspace{Origin: "beijing", Return: true, Visits: []Visit{cc.Visit}}
	route, err := w.RouteContext("return", nil, true)
	if err != nil || route.FromAccess == nil || route.FromAccess.Point != a || route.FromHotel != "B" {
		t.Fatalf("route access: %+v %v", route, err)
	}
	route, err = w.RouteContext("return", nil, false)
	if err != nil || route.FromAccess != nil {
		t.Fatalf("explicit scope: %+v %v", route, err)
	}
	cc.Visit.Lodgings[1].From = "2027-01-10"
	if bad := cc.Review(); bad.Valid {
		t.Fatalf("overlap accepted: %+v", bad)
	}
}
