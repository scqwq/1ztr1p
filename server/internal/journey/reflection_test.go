package journey

import (
	"context"
	"encoding/json"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"strings"
	"testing"
	"time"
)

func TestRepeatedVisitScopeAndEarlyDeparture(t *testing.T) {
	departure := time.Date(2027, 1, 12, 9, 0, 0, 0, localTime)
	w := Workspace{Origin: "beijing", Return: true, Visits: []Visit{{ID: "a", City: "hangzhou", Hotel: "other-private"}, {ID: "b", City: "shanghai", Hotel: "secret"}, {ID: "c", City: "hangzhou", Hotel: "西湖", EarliestOut: "08:00", AccessMinutes: 65}}, Tickets: map[string]Option{"return": {Legs: []Leg{{From: Terminal{Name: "杭州东"}, Mode: Rail, Departs: departure, FareFen: 888888}}}}}
	cc, err := w.CityContext("c")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(cc)
	if strings.Contains(string(raw), "secret") || strings.Contains(string(raw), "other-private") || strings.Contains(string(raw), "888888") {
		t.Fatal("unrelated visit or fare exposed")
	}
	review := cc.Review()
	if review.Valid || review.LatestCheckout != "2027-01-12T06:50" || review.Issues[0].Code != "early_checkout" {
		t.Fatal(review)
	}
	cc.Visit.EarliestOut = ""
	cc.Visit.LateStart = true
	if review = cc.Review(); !review.Valid || !strings.Contains(review.Summary(), "早起") {
		t.Fatal(review)
	}
	cc.Visit.AccessMinutes = 0
	if review = cc.Review(); review.LatestCheckout != "" || !strings.Contains(review.Summary(), "请确认住宿至车站或机场的用时") {
		t.Fatal(review)
	}
}
func TestSegmentsAndScope(t *testing.T) {
	w := Workspace{Title: "secret", Origin: "beijing", DepartAt: "2027-01-10T07:35", Visits: []Visit{{ID: "a", City: "changsha", Hotel: "private", Arrive: "2027-01-10T18:00", Leave: "2027-01-12T06:00"}, {ID: "b", City: "nanning"}}}
	a, err := w.RouteContext("a", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	b, err := w.RouteContext("b", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if a.Request.Latest != w.Visits[0].Arrive || b.Request.Earliest != w.Visits[0].Leave || b.Request.Dates[0] != "2027-01-12" {
		t.Fatal(a, b)
	}
	data, _ := json.Marshal(b)
	if strings.Contains(string(data), "private") || strings.Contains(string(data), "secret") || strings.Contains(string(data), "beijing") {
		t.Fatal(string(data))
	}
	result := NewPlanner(DemoProvider{}, DemoConnector{}).SearchItinerary(context.Background(), w)
	if !result.Complete || len(result.Segments) != 2 || result.TravelMinutes >= 36*60 {
		t.Fatalf("stay counted as transfer: %+v", result)
	}
}
func TestEveryTransferAndUnknownConnections(t *testing.T) {
	date := "2027-01-10"
	base := time.Date(2027, 1, 10, 8, 0, 0, 0, localTime)
	req := Request{Origin: "beijing", Destination: "guangzhou", Mode: ModeTransfer, Via: "wuhan", Dates: []string{date}, Preferences: Preferences{MaxTransfers: 2}, Boundaries: []string{"wuhan", "shanghai"}}
	leg := func(a, b string, h int) Leg {
		return Leg{ID: a + b, From: Terminal{City: a, ID: a}, To: Terminal{City: b, ID: b}, Mode: Rail, Departs: base.Add(time.Duration(h) * time.Hour), Arrives: base.Add(time.Duration(h+1) * time.Hour), FareFen: 10000}
	}
	p := NewPlanner(nil, LiveConnector{})
	legs := []Leg{leg("beijing", "wuhan", 0), leg("wuhan", "hefei", 2), leg("hefei", "guangzhou", 4)}
	if _, check := p.CheckOption(context.Background(), req, legs); !check.Valid {
		t.Fatal(check)
	}
	legs[1].To.City = "chengdu"
	legs[2].From.City = "chengdu"
	if _, check := p.CheckOption(context.Background(), req, legs); check.Valid || check.Issues[0].Code != "outside_area" {
		t.Fatal(check)
	}
	legs = []Leg{leg("beijing", "wuhan", 0), leg("wuhan", "guangzhou", 5)}
	legs[1].Mode = Flight
	legs[1].From.ID = "airport"
	if _, check := p.CheckOption(context.Background(), req, legs); check.Valid {
		t.Fatal("missing connection accepted")
	}
	legs[0].To.Point = &model.GeoPoint{Lng: 114, Lat: 30}
	legs[1].From.Point = &model.GeoPoint{Lng: 114.1, Lat: 30.1}
	if _, check := p.CheckOption(context.Background(), req, legs); !check.Valid {
		t.Fatal(check)
	}
	legs[0].Arrives = time.Time{}
	if _, check := p.CheckOption(context.Background(), req, legs); check.Valid {
		t.Fatal("invalid arrival accepted")
	}
}

// This fixture exposes a single three-leg path and no direct or two-leg service.
type chainProvider struct{ path []City }

func (chainProvider) Simulated() bool { return true }
func (p chainProvider) Hubs() []City  { return p.path[1 : len(p.path)-1] }
func (p chainProvider) Search(_ context.Context, q QuoteQuery) ([]Leg, error) {
	for i := 0; i < len(p.path)-1; i++ {
		if p.path[i].ID != q.Origin.ID || p.path[i+1].ID != q.Destination.ID {
			continue
		}
		dep := q.Date.Add(time.Duration(6+i*2) * time.Hour)
		return []Leg{{ID: q.Origin.ID, Mode: Rail, From: demoTerminal(q.Origin, Rail), To: demoTerminal(q.Destination, Rail), Departs: dep, Arrives: dep.Add(time.Hour), FareFen: 20000, Seat: "二等座"}}, nil
	}
	return nil, nil
}
func TestTwoTransferSearchAndLimits(t *testing.T) {
	var cities []City
	for _, id := range []string{"beijing", "hefei", "wuhan", "guangzhou"} {
		city, _ := findCity(id)
		cities = append(cities, city)
	}
	p := NewPlanner(chainProvider{cities}, LiveConnector{})
	req := Request{Mode: ModeTransfer, Origin: "beijing", Destination: "guangzhou", Via: "wuhan", Boundaries: []string{"wuhan", "shanghai"}, Dates: []string{"2027-02-03"}, Preferences: Preferences{MaxTransfers: 2, BudgetFen: 60000, Seats: []string{"二等座"}}}
	result, err := p.Search(context.Background(), req)
	if err != nil || len(result.Options) != 1 || len(result.Options[0].Connections) != 2 || result.Options[0].ElapsedMinutes != 300 {
		t.Fatalf("multi-connection search: %+v %v", result, err)
	}
	for _, change := range []func(*Request){
		func(r *Request) { r.MaxTransfers = 1 }, func(r *Request) { r.BudgetFen = 59999 }, func(r *Request) { r.Seats = []string{"一等座"} }, func(r *Request) { r.MaxWait = 59 },
	} {
		r := req
		change(&r)
		result, err = p.Search(context.Background(), r)
		if err != nil || len(result.Options) != 0 {
			t.Fatalf("hard limit bypassed: %+v, %v", result, err)
		}
	}
}
func TestNoProviderReturnsWarningsWithoutInventingOffers(t *testing.T) {
	p := NewPlanner(NewMCPProvider(nil), LiveConnector{})
	p.now = fixtureTime(directQuery().Dates[0])
	result, err := p.Search(context.Background(), Request{Mode: ModeDirect, Origin: "beijing", Destination: "shanghai", Dates: []string{"2027-02-03"}})
	if err != nil || result.Simulated || result.Check.Valid || len(result.Options) != 0 || len(result.Warnings) != 2 {
		t.Fatalf("unexpected fallback: %+v %v", result, err)
	}
}
