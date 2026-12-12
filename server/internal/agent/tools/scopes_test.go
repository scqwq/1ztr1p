package tools

import (
	"context"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/cloudwego/eino/components/tool"
	"slices"
	"testing"
	"time"
)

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
			expected = []string{"city-search", "get-weather", "weather-forecast", "maps_direction_walking", "searchHotels", "propose_visit_changes", "estimate_local_travel"}
		case "route":
			expected = []string{"city-search", "get-weather", "weather-forecast", "write_plan", "search_direct_tickets", "find_split_ticket_plans", "validate_ticket_plan", "maps_direction_walking"}
		case "chat", "workspace", "json":
			required := map[string]string{"chat": GenUIToolName, "workspace": "propose_journey", "json": JSONOutputToolName}
			if len(selected) != len(catalog)-2 || !slices.Contains(names, required[role]) {
				t.Fatalf("%s tool set %v", role, names)
			}
			continue
		}
		if !slices.Equal(names, expected) {
			t.Fatalf("%s exposed %v", role, names)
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
