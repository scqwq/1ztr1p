package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/cloudwego/eino/components/tool"
	"slices"
	"testing"
	"time"
)

func TestWorkspaceAndCityToolsPatchDatesAndPreserveLodging(t *testing.T) {
	visit := journey.Visit{ID: "one", City: "hangzhou", Arrive: "2027-01-10T10:00", Leave: "2027-01-12T18:00",
		Lodgings: []journey.LodgingStay{{ID: "a", From: "2027-01-10", To: "2027-01-12", Hotel: "已选门店", LodgingMode: "manual", HotelAddress: "中山路 2 号"}},
		Baggage:  []journey.BaggageDay{{Date: "2027-01-10", Mode: "carry"}},
	}
	base := journey.Workspace{Origin: "beijing", Title: "周末", Visits: []journey.Visit{visit}}
	workspace, err := NewJourneyProposalTool()
	if err != nil {
		t.Fatal(err)
	}
	city, err := newVisitTool()
	if err != nil {
		t.Fatal(err)
	}
	for _, inv := range []tool.InvokableTool{workspace, city} {
		info, err := inv.Info(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		shape, err := info.ParamsOneOf.ToJSONSchema()
		if err != nil {
			t.Fatal(err)
		}
		data, _ := json.Marshal(shape)
		if !bytes.Contains(data, []byte(`"lodging_changes"`)) || !bytes.Contains(data, []byte(`"baggage_changes"`)) {
			t.Fatalf("tool schema missing new patch fields: %s", data)
		}
	}
	draft := &journey.DraftTurn{Base: &base}
	_, err = workspace.InvokableRun(journey.WithDraftTurn(t.Context(), draft), `{"visit_updates":[{"visit_id":"one","days":[{"date":"2027-01-11","plan":"西湖"}]}]}`)
	if err != nil || draft.Next == nil || draft.Next.Visits[0].Lodgings[0].HotelAddress != "中山路 2 号" || len(draft.Next.Visits[0].Baggage) != 1 || len(base.Visits[0].Days) != 0 {
		t.Fatalf("workspace edit: %+v %v", draft.Next, err)
	}
	_, err = workspace.InvokableRun(journey.WithDraftTurn(t.Context(), draft), `{"visits":[{"id":"one","city":"杭州"}]}`)
	if err != nil || len(draft.Next.Visits[0].Lodgings) != 1 || draft.Next.Visits[0].Lodgings[0].HotelAddress != "中山路 2 号" || len(draft.Next.Visits[0].Days) != 1 {
		t.Fatalf("workspace city alias: %+v %v", draft.Next, err)
	}
	draft = &journey.DraftTurn{City: &journey.CityContext{Visit: visit}}
	_, err = city.InvokableRun(journey.WithDraftTurn(t.Context(), draft), `{"lodging_changes":[{"id":"a","hotel":"改到了别处"}],"baggage_changes":[{"date":"2027-01-12","mode":"store","lodging_id":"a","pickup_minutes":15}]}`)
	if err != nil || draft.Visit == nil || draft.Visit.Lodgings[0].Hotel != "已选门店" || draft.Visit.BaggageOn("2027-01-10").Mode != "carry" || draft.Visit.BaggageOn("2027-01-12").PickupMinutes != 15 {
		t.Fatalf("city edit: %+v %v", draft.Visit, err)
	}
}

func TestRuntimeToolPermissions(t *testing.T) {
	var catalog []tool.BaseTool
	for _, name := range []string{"city-search", "get-weather", "weather-forecast", "write_plan", "search_direct_tickets", "find_split_ticket_plans", "validate_ticket_plan", "propose_journey", "genui_tool", "json-output", "get-tickets"} {
		catalog = append(catalog, catalogFakeTool{name})
	}
	for _, pair := range [][2]string{{amapName, "maps_direction_walking"}, {amapName, "maps_ip_location"}, {rollingGoHotelName, "searchHotels"}, {rollingGoHotelName, "searchTicketProducts"}, {variFlightName, "getFlightPriceByCities"}, {rollingGoFlightName, "searchFlights"}} {
		catalog = append(catalog, &providerTool{catalogFakeTool{pair[1]}, pair[0]})
	}
	for _, role := range []string{"city", "route", "chat", "workspace", "json"} {
		selected, err := ForRole(role, catalog)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, item := range selected {
			names = append(names, toolInfoName(context.Background(), item))
		}
		var expected []string
		switch role {
		case "city":
			expected = []string{"city-search", "get-weather", "weather-forecast", "maps_direction_walking", "searchHotels", "searchTicketProducts", "propose_visit_changes", "estimate_local_travel"}
		case "route":
			expected = []string{"city-search", "get-weather", "weather-forecast", "write_plan", "search_direct_tickets", "find_split_ticket_plans", "validate_ticket_plan", "maps_direction_walking"}
		case "chat", "workspace", "json":
			required := map[string]string{"chat": GenUIToolName, "workspace": "propose_journey", "json": JSONOutputToolName}
			if len(selected) != len(catalog)-4 || slices.Contains(names, "searchFlights") || !slices.Contains(names, "searchTicketProducts") || !slices.Contains(names, required[role]) {
				t.Fatalf("%s tool set %v", role, names)
			}
			continue
		}
		if !slices.Equal(names, expected) {
			t.Fatalf("%s exposed %v", role, names)
		}
	}
}

func TestAttractionAndHotelPermissions(t *testing.T) {
	for _, name := range append(slices.Clone(hotelQueries), attractionQueries...) {
		for _, role := range []string{"chat", "workspace", "json", "city", "route"} {
			tool := &providerTool{catalogFakeTool{name}, rollingGoHotelName}
			if allowedTool(role, tool) != (role != "route") {
				t.Fatalf("%s: %s", role, name)
			}
			tool.source = variFlightName
			if allowedTool(role, tool) {
				t.Fatalf("%s allowed spoofed %s", role, name)
			}
		}
	}
	for _, name := range []string{"bookTicket", "get-tickets", "searchFlights", "getFlightPriceByCities"} {
		if allowedTool("chat", &providerTool{catalogFakeTool{name}, rollingGoHotelName}) {
			t.Fatal(name)
		}
	}
}

type oneTrain struct{}

func (oneTrain) Simulated() bool { return false }
func (oneTrain) Search(_ context.Context, q journey.QuoteQuery) ([]journey.Leg, error) {
	return []journey.Leg{{ID: "G1", Source: "fixture", Mode: journey.Rail, Seat: "二等座", From: journey.Terminal{ID: "A", Name: "北京南", City: q.Origin.ID}, To: journey.Terminal{ID: "B", Name: "上海虹桥", City: q.Destination.ID}, Departs: q.Date.Add(8 * time.Hour), Arrives: q.Date.Add(12 * time.Hour), FareFen: 40000}}, nil
}
func TestWebAndAgentSharePlanner(t *testing.T) {
	p := journey.NewPlanner(oneTrain{}, journey.LiveConnector{})
	date := "2027-01-10"
	r := journey.Request{Origin: "beijing", Destination: "shanghai", Mode: journey.ModeDirect, Dates: []string{date}}
	session := &journey.TicketSession{Planner: p, Bound: &r}
	ctx := journey.WithTickets(context.Background(), session)
	_, err := WritePlan(ctx, WritePlanParams{Goal: "二等座四百以内", Constraints: TicketPlanConstraints{MaxBudgetCNY: 400, SeatTypes: []string{"二等座"}}})
	if err != nil {
		t.Fatal(err)
	}
	web, err := p.Search(ctx, r)
	if err != nil || len(web.Options) != 1 {
		t.Fatal(web, err)
	}
	out, err := SearchDirectTickets(ctx, SearchDirectTicketsParams{Origin: "其他", Destination: "无关", TravelDate: date})
	if err != nil {
		t.Fatal(err)
	}
	plan := out["plans"].([]TicketPlan)[0]
	if plan.TotalPriceCNY*100 != float64(web.Options[0].FareFen) || r.BudgetFen != 40000 {
		t.Fatalf("different offers: %+v", out)
	}
	other := web.Options[0]
	other.Legs = slices.Clone(other.Legs)
	other.Legs[0].To.ID = "other"
	if asPlan(other).PlanID == plan.PlanID {
		t.Fatal("station-specific plans need distinct IDs")
	}
	check, err := ValidateTicketPlan(ctx, ValidateTicketPlanParams{Plan: plan})
	if err != nil || check["valid"] != true {
		t.Fatal(check, err)
	}
	plan.PlanID = "made-up"
	check, _ = ValidateTicketPlan(ctx, ValidateTicketPlanParams{Plan: plan})
	if check["valid"] != false {
		t.Fatal("unverified offer accepted")
	}
}
