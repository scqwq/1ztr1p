package tools

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

// Tag remote tools before flattening the registry. Provider identity comes from
// server configuration and cannot be selected through function arguments.
type providerTool struct {
	tool.InvokableTool
	source string
}
type compactTool struct{ tool.InvokableTool }

func (t compactTool) InvokableRun(ctx context.Context, args string, opts ...tool.Option) (string, error) {
	raw, err := t.InvokableTool.InvokableRun(ctx, args, opts...)
	if err != nil || len(raw) <= 6000 {
		return raw, err
	}
	var envelope struct{ Content []struct{ Text string } }
	if json.Unmarshal([]byte(raw), &envelope) == nil && len(envelope.Content) > 0 {
		raw = envelope.Content[0].Text
	}
	if len(raw) > 6000 {
		raw = raw[:6000]
		for !utf8.ValidString(raw) {
			raw = raw[:len(raw)-1]
		}
	}
	return raw + "\n[结果已截取，仅使用完整记录]", nil
}

var hotelQueries = []string{"getHotelDetail", "getHotelSearchTags", "getHotelStaticInfo", "searchHotels"}
var attractionQueries = []string{"searchTicketProducts", "searchTicketDestinations", "getTicketProductDetail", "getTicketPriceCalendar", "getTicketPackageDetail", "getTicketExtraInfoRules"}
var aviationQueries = []string{"searchFlightsByDepArr", "searchFlightsByNumber", "getFlightTransferInfo", "flightHappinessIndex", "getRealtimeLocationByAnum", "getTodayDate", "getFutureWeatherByAirport", "searchFlightItineraries", "getFlightPriceByCities"}

func allowedTool(role string, t tool.BaseTool) bool {
	name := toolInfoName(context.Background(), t)
	general := role == "chat" || role == "workspace" || role == "json"
	if remote, ok := t.(*providerTool); ok {
		switch remote.source {
		case rollingGoHotelName:
			return (general || role == "city") && (slices.Contains(hotelQueries, name) || slices.Contains(attractionQueries, name))
		case variFlightName:
			return general && slices.Contains(aviationQueries, name)
		case amapName:
			if !general && role != "city" && role != "route" {
				return false
			}
			return slices.Contains([]string{"maps_direction_bicycling", "maps_direction_driving", "maps_direction_transit_integrated", "maps_direction_walking", "maps_distance", "maps_geo", "maps_regeocode", "maps_around_search", "maps_search_detail", "maps_text_search", "maps_weather"}, name) && (role != "route" || name != "maps_weather")
		}
		return false
	}
	if general {
		if slices.Contains(attractionQueries, name) || slices.Contains(hotelQueries, name) || slices.Contains(aviationQueries, name) {
			return false
		}
		switch name {
		case GenUIToolName:
			return role == "chat"
		case JSONOutputToolName:
			return role == "json"
		case "propose_journey":
			return role == "workspace"
		}
		return true
	}
	if role != "city" && role != "route" {
		return false
	}
	switch name {
	case "city-search", "get-weather", "weather-forecast":
		return true
	case "write_plan", "search_direct_tickets", "find_split_ticket_plans", "validate_ticket_plan":
		return role == "route"
	}
	return false
}
func ForRole(role string, catalog []tool.BaseTool) ([]tool.BaseTool, error) {
	var selected []tool.BaseTool
	for _, t := range catalog {
		if !allowedTool(role, t) {
			continue
		}
		if inv, ok := t.(tool.InvokableTool); ok {
			if _, remote := t.(*providerTool); remote || strings.HasPrefix(toolInfoName(context.Background(), t), "get-") {
				t = compactTool{inv}
			}
		}
		selected = append(selected, t)
	}
	if role == "city" {
		local, err := newVisitTool()
		if err != nil {
			return nil, err
		}
		estimate, err := utils.InferTool("estimate_local_travel", "Estimate city travel time from verified WGS84 endpoints. Never invent coordinates.", estimateTravel)
		if err != nil {
			return nil, err
		}
		selected = append(selected, local, estimate)
	}
	return selected, nil
}

type pointPair struct {
	From model.GeoPoint `json:"from"`
	To   model.GeoPoint `json:"to"`
}

func estimateTravel(_ context.Context, input pointPair) (map[string]any, error) {
	minutes := journey.TravelEstimate(&input.From, &input.To)
	if minutes == 0 {
		return nil, errors.New("缺少可核实的地点坐标")
	}
	return map[string]any{"minutes": minutes, "estimated": true}, nil
}

type visitChanges struct {
	journey.VisitPlanPatch
	Hotel       *string       `json:"hotel,omitempty" jsonschema_description:"Unconfirmed lodging suggestion or area. Omit for an existing confirmed location."`
	Budget      *int          `json:"budget,omitempty" jsonschema_description:"City budget in CNY. Set only when the user changes this preference."`
	Interests   *string       `json:"interests,omitempty"`
	Pace        *string       `json:"pace,omitempty" jsonschema_description:"slow, normal, fast, or empty"`
	EarliestOut *string       `json:"earliest_out,omitempty" jsonschema_description:"Earliest daily outing in HH:MM"`
	LateStart   *bool         `json:"late_start,omitempty"`
	HotelCost   *int          `json:"hotel_cost,omitempty" jsonschema_description:"Total accommodation estimate in CNY. Omit when unknown."`
	LocalCost   *int          `json:"local_cost,omitempty" jsonschema_description:"Total local transportation estimate in CNY"`
	Days        []journey.Day `json:"days,omitempty" jsonschema_description:"Only changed days. Include times in HH:MM, known coordinates and addresses, and short activity notes when useful."`
}

func newVisitTool() (tool.InvokableTool, error) {
	return utils.InferTool("propose_visit_changes", "Preview changes to lodging and daily activities for this visit only. Preserve all other days.", func(ctx context.Context, in visitChanges) (string, error) {
		t := journey.DraftFrom(ctx)
		if t == nil || t.City == nil {
			return "", errors.New("缺少当前停留")
		}
		t.Lock()
		defer t.Unlock()
		v := t.City.Visit
		if t.Visit != nil {
			v = *t.Visit
		}
		editable := func(key string) bool { return !slices.Contains(t.CityLocked, key) }
		if in.Hotel != nil && v.Lodgings == nil && strings.TrimSpace(*in.Hotel) != v.Hotel && editable("hotel") && !v.FixedLodging() {
			v.Hotel = strings.TrimSpace(*in.Hotel)
			v.HotelPoint = nil
			v.LodgingMode, v.HotelAddress, v.HotelPOI = "", "", ""
			if editable("hotel_cost") {
				v.HotelCost = 0
			}
			v.AccessMinutes = 0
			v.ArrivalMinutes = 0
		}
		if in.Budget != nil && editable("budget") {
			v.Budget = *in.Budget
		}
		if in.Interests != nil && editable("interests") {
			v.Interests = *in.Interests
		}
		if in.Pace != nil && editable("pace") {
			v.Pace = *in.Pace
		}
		if in.EarliestOut != nil && editable("earliest_out") {
			v.EarliestOut = *in.EarliestOut
		}
		if in.LateStart != nil && editable("late_start") {
			v.LateStart = *in.LateStart
		}
		if in.HotelCost != nil && v.Lodgings == nil && editable("hotel_cost") {
			v.HotelCost = *in.HotelCost
		}
		if in.LocalCost != nil && editable("local_cost") {
			v.LocalCost = *in.LocalCost
		}
		v.Days = mergeDays(v.Days, in.Days)
		if err := v.ApplyPlan(in.VisitPlanPatch, t.CityLocked); err != nil {
			return "", err
		}
		t.Visit = &v
		conditions, _ := json.Marshal(v.Conditions())
		return "已生成待校验草稿。实际采用的条件：" + string(conditions), nil
	})
}

func mergeDays(current, updates []journey.Day) []journey.Day {
	if len(updates) == 0 {
		return current
	}
	current = slices.Clone(current)
	for _, d := range updates {
		i := slices.IndexFunc(current, func(old journey.Day) bool { return old.Date == d.Date })
		if i < 0 {
			current = append(current, d)
		} else {
			current[i] = d
		}
	}
	slices.SortFunc(current, func(a, b journey.Day) int { return strings.Compare(a.Date, b.Date) })
	return current
}
