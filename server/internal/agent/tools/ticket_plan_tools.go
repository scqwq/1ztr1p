package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

const (
	defaultMinTransferMinutes = 25
	defaultMaxTransferMinutes = 360
	defaultTicketPlanLimit    = 8
)

type TicketPlanConstraints struct {
	ExtendedStay       bool                `json:"extended_stay,omitempty" jsonschema_description:"Only when the user wants a deliberate stay at the required via city, up to 24 hours. Half day means 240-720 minutes."`
	LegWindows         []journey.LegWindow `json:"leg_windows,omitempty" jsonschema_description:"One item per ride in order. Beijing time HH:MM depart_from, depart_to, arrive_from, arrive_to. overnight requires next-day arrival. Use seats [卧铺] for any sleeper."`
	AllowTransfer      bool                `json:"allow_transfer,omitempty" jsonschema_description:"User explicitly allows connections. Use direct_only for direct only."`
	PreferredVia       string              `json:"preferred_via,omitempty" jsonschema_description:"Optional transfer city for 最好 or 优先. Use via for a required city."`
	PreferredSeats     []string            `json:"preferred_seats,omitempty" jsonschema_description:"Preferred seat classes. Keep other classes as alternatives."`
	PreferAirRail      bool                `json:"prefer_air_rail,omitempty" jsonschema_description:"Prefer mixed rail and flight connections."`
	ClearFields        []string            `json:"clear_fields,omitempty" jsonschema_description:"Only fields explicitly removed in this message: transport, budget_fen, seats, via, area, max_transfers, min_wait, max_wait, luggage, avoid_early, prefer_direct, prefer_air_rail, earliest, latest, hour_value, extended_stay, leg_windows."`
	Via                string              `json:"via,omitempty"`
	Boundaries         []string            `json:"boundaries,omitempty"`
	Order              string              `json:"order,omitempty"`
	Transport          journey.Transport   `json:"transport,omitempty"`
	HourValue          int                 `json:"hour_value,omitempty"`
	Luggage            bool                `json:"luggage,omitempty"`
	AvoidEarly         bool                `json:"avoid_early,omitempty"`
	DirectOnly         bool                `json:"direct_only,omitempty"`
	Origin             string              `json:"origin,omitempty" jsonschema_description:"Departure station or city"`
	Destination        string              `json:"destination,omitempty" jsonschema_description:"Arrival station or city"`
	TravelDate         string              `json:"travel_date,omitempty" jsonschema_description:"Travel date in YYYY-MM-DD format"`
	EarliestDeparture  string              `json:"earliest_departure,omitempty" jsonschema_description:"Earliest acceptable departure time"`
	LatestArrival      string              `json:"latest_arrival,omitempty" jsonschema_description:"Latest acceptable arrival time"`
	SeatTypes          []string            `json:"seat_types,omitempty" jsonschema_description:"Acceptable seat types"`
	MaxTransfers       int                 `json:"max_transfers,omitempty" jsonschema_description:"Maximum allowed transfer count"`
	MaxBudgetCNY       float64             `json:"max_budget_cny,omitempty" jsonschema_description:"Maximum total ticket budget in CNY"`
	MinTransferMinutes int                 `json:"min_transfer_minutes,omitempty" jsonschema_description:"Minimum safe transfer window in minutes"`
	MaxTransferMinutes int                 `json:"max_transfer_minutes,omitempty" jsonschema_description:"Maximum acceptable transfer wait in minutes"`
	PreferDirect       bool                `json:"prefer_direct,omitempty" jsonschema_description:"Whether direct trains should be preferred when feasible"`
}

type TicketPlanStep struct {
	ID        string   `json:"id,omitempty"`
	Action    string   `json:"action" jsonschema:"required" jsonschema_description:"Planner action to perform"`
	Tool      string   `json:"tool,omitempty" jsonschema_description:"Tool expected to perform this step"`
	Status    string   `json:"status,omitempty" jsonschema_description:"pending, in_progress, completed, or blocked"`
	DependsOn []string `json:"depends_on,omitempty"`
	Notes     string   `json:"notes,omitempty"`
}

type WritePlanParams struct {
	Goal        string                `json:"goal" jsonschema:"required" jsonschema_description:"User travel goal"`
	Constraints TicketPlanConstraints `json:"constraints,omitempty" jsonschema_description:"Hard and soft constraints extracted from the user request"`
	Steps       []TicketPlanStep      `json:"steps,omitempty" jsonschema_description:"Structured tool-use plan. Leave empty to get the default cheap-ticket plan."`
}

type TicketOption struct {
	Mode            journey.Transport `json:"mode,omitempty"`
	FromCity        string            `json:"from_city,omitempty"`
	ToCity          string            `json:"to_city,omitempty"`
	ID              string            `json:"id,omitempty" jsonschema_description:"Stable candidate ID from provider or planner"`
	TrainNo         string            `json:"train_no,omitempty"`
	From            string            `json:"from" jsonschema:"required"`
	To              string            `json:"to" jsonschema:"required"`
	DepartAt        string            `json:"depart_at" jsonschema:"required" jsonschema_description:"Departure time, preferably RFC3339 or YYYY-MM-DD HH:mm"`
	ArriveAt        string            `json:"arrive_at" jsonschema:"required" jsonschema_description:"Arrival time, preferably RFC3339 or YYYY-MM-DD HH:mm"`
	SeatType        string            `json:"seat_type,omitempty"`
	PriceCNY        float64           `json:"price_cny" jsonschema:"required"`
	Available       bool              `json:"available"`
	Remaining       int               `json:"remaining,omitempty"`
	DurationMinutes int               `json:"duration_minutes,omitempty"`
	Source          string            `json:"source,omitempty"`
}

type SearchDirectTicketsParams struct {
	Constraints      TicketPlanConstraints `json:"constraints,omitempty"`
	Origin           string                `json:"origin" jsonschema:"required"`
	Destination      string                `json:"destination" jsonschema:"required"`
	TravelDate       string                `json:"travel_date" jsonschema:"required" jsonschema_description:"YYYY-MM-DD"`
	SeatTypes        []string              `json:"seat_types,omitempty"`
	MaxPriceCNY      float64               `json:"max_price_cny,omitempty"`
	LatestArrival    string                `json:"latest_arrival,omitempty"`
	CandidateTickets []TicketOption        `json:"candidate_tickets,omitempty" jsonschema_description:"Optional compatibility input. Live requests use the server provider."`
	Limit            int                   `json:"limit,omitempty"`
}

type FindSplitTicketPlansParams struct {
	Origin           string                `json:"origin" jsonschema:"required"`
	Destination      string                `json:"destination" jsonschema:"required"`
	TravelDate       string                `json:"travel_date" jsonschema:"required"`
	Constraints      TicketPlanConstraints `json:"constraints,omitempty"`
	CandidateTickets []TicketOption        `json:"candidate_tickets,omitempty" jsonschema_description:"Normalized leg candidates from direct or transfer searches"`
	MaxTransfers     int                   `json:"max_transfers,omitempty"`
	Limit            int                   `json:"limit,omitempty"`
}

type TicketPlan struct {
	Risk            []string             `json:"risk,omitempty"`
	CostFen         int                  `json:"cost_fen,omitempty"`
	Connections     []journey.Connection `json:"connections,omitempty"`
	PlanID          string               `json:"plan_id,omitempty"`
	Legs            []TicketOption       `json:"legs,omitempty"`
	TotalPriceCNY   float64              `json:"total_price_cny,omitempty"`
	TotalMinutes    int                  `json:"total_minutes,omitempty"`
	TransferCount   int                  `json:"transfer_count,omitempty"`
	ParetoOptimal   bool                 `json:"pareto_optimal,omitempty"`
	OptimizationTag string               `json:"optimization_tag,omitempty"`
}

type ValidateTicketPlanParams struct {
	Plan        TicketPlan            `json:"plan" jsonschema:"required"`
	Constraints TicketPlanConstraints `json:"constraints,omitempty"`
}

type ticketPlanIssue = journey.Issue

func WritePlan(ctx context.Context, params WritePlanParams) (map[string]any, error) {
	goal := strings.TrimSpace(params.Goal)
	if goal == "" {
		return nil, errors.New("goal is required")
	}
	steps := params.Steps
	if len(steps) == 0 {
		steps = defaultTicketPlanSteps(params.Constraints)
	}
	for i := range steps {
		if strings.TrimSpace(steps[i].ID) == "" {
			steps[i].ID = fmt.Sprintf("step_%02d", i+1)
		}
		if strings.TrimSpace(steps[i].Status) == "" {
			steps[i].Status = "pending"
		}
	}
	if session := journey.Tickets(ctx); session != nil && session.Bound != nil {
		if params.Constraints.TravelDate == "" {
			params.Constraints.TravelDate = session.Date()
		}
		req, err := session.Refine(params.Constraints.patch(), params.Constraints.ClearFields...)
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "request": req, "steps": steps}, nil
	}
	return map[string]any{
		"ok":          true,
		"plan_id":     stableTicketID(goal),
		"goal":        goal,
		"constraints": normalizeConstraints(params.Constraints),
		"steps":       steps,
		"policy":      "Call validate_ticket_plan before presenting a final ticket plan to the user.",
	}, nil
}

func SearchDirectTickets(ctx context.Context, p SearchDirectTicketsParams) (map[string]any, error) {
	c := p.Constraints
	c.Origin, c.Destination, c.TravelDate = p.Origin, p.Destination, p.TravelDate
	if len(p.SeatTypes) > 0 {
		c.SeatTypes = p.SeatTypes
	}
	if p.MaxPriceCNY > 0 {
		c.MaxBudgetCNY = p.MaxPriceCNY
	}
	if p.LatestArrival != "" {
		c.LatestArrival = p.LatestArrival
	}
	return searchTickets(ctx, c, journey.ModeDirect, p.CandidateTickets, p.Limit)
}
func FindSplitTicketPlans(ctx context.Context, p FindSplitTicketPlansParams) (map[string]any, error) {
	c := p.Constraints
	c.Origin, c.Destination, c.TravelDate = p.Origin, p.Destination, p.TravelDate
	if p.MaxTransfers > 0 {
		c.MaxTransfers = p.MaxTransfers
	}
	if c.ExtendedStay {
		c.MaxTransfers = 1
	} else if c.MaxTransfers == 0 {
		c.MaxTransfers = 2
	}
	return searchTickets(ctx, c, journey.ModeTransfer, p.CandidateTickets, p.Limit)
}

func NewWritePlanTool() (tool.InvokableTool, error) {
	return utils.InferTool(
		"write_plan",
		"Create or update a structured cheap-ticket planning checklist before searching tickets.",
		WritePlan,
	)
}

func NewSearchDirectTicketsTool() (tool.InvokableTool, error) {
	return utils.InferTool(
		"search_direct_tickets",
		"Fetch verified live direct rail or air offers and rank them using shared journey rules.",
		SearchDirectTickets,
	)
}

func NewFindSplitTicketPlansTool() (tool.InvokableTool, error) {
	return utils.InferTool(
		"find_split_ticket_plans",
		"Search live connecting rail and flight offers using the shared journey planner.",
		FindSplitTicketPlans,
	)
}

func NewValidateTicketPlanTool() (tool.InvokableTool, error) {
	return utils.InferTool(
		"validate_ticket_plan",
		"Validate a plan_id returned by a live search this turn. The server checks the original legs and constraints.",
		ValidateTicketPlan,
	)
}

func defaultTicketPlanSteps(constraints TicketPlanConstraints) []TicketPlanStep {
	steps := []TicketPlanStep{
		{Action: "Extract origin, destination, date, passenger preferences, budget, latest arrival, and transfer tolerance.", Tool: "write_plan"},
		{Action: "Search verified direct offers with the journey planner.", Tool: "search_direct_tickets", DependsOn: []string{"step_01"}},
		{Action: "If direct options are expensive or unavailable, search candidate legs and produce split-ticket plans.", Tool: "find_split_ticket_plans", DependsOn: []string{"step_02"}},
		{Action: "Validate the selected direct or split plan against hard constraints.", Tool: "validate_ticket_plan", DependsOn: []string{"step_03"}},
		{Action: "Explain Pareto tradeoffs and recommend the best plan with caveats.", DependsOn: []string{"step_04"}},
	}
	if constraints.PreferDirect {
		steps[2].Action = "Only search split-ticket plans if direct tickets violate budget, availability, or arrival constraints."
	}
	return steps
}

func normalizeConstraints(in TicketPlanConstraints) TicketPlanConstraints {
	in.Origin = strings.TrimSpace(in.Origin)
	in.Destination = strings.TrimSpace(in.Destination)
	in.TravelDate = strings.TrimSpace(in.TravelDate)
	in.EarliestDeparture = strings.TrimSpace(in.EarliestDeparture)
	in.LatestArrival = strings.TrimSpace(in.LatestArrival)
	if in.MaxTransfers < 0 {
		in.MaxTransfers = 0
	}
	if in.MinTransferMinutes <= 0 {
		in.MinTransferMinutes = defaultMinTransferMinutes
	}
	if in.MaxTransferMinutes <= 0 {
		in.MaxTransferMinutes = defaultMaxTransferMinutes
	}
	return in
}

func parseFlexibleTime(value string, travelDate string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, false
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04",
		"2006-01-02T15:04:05",
	}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, value, journey.Clock()); err == nil {
			return parsed, true
		}
	}
	if travelDate != "" {
		if parsed, err := time.ParseInLocation("2006-01-02 15:04", travelDate+" "+value, journey.Clock()); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

func stableTicketID(value string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(value))
	return fmt.Sprintf("tp_%08x", h.Sum32())
}

func ticketCity(name string) string {
	name = strings.TrimSuffix(strings.TrimSpace(name), "站")
	if c, ok := journey.CityByName(name); ok {
		return c.ID
	}
	return name
}
func wall(value, date string) string {
	if value == "" {
		return ""
	}
	t, ok := parseFlexibleTime(value, date)
	if !ok {
		return "invalid"
	}
	return t.In(journey.Clock()).Format("2006-01-02T15:04")
}
func (c TicketPlanConstraints) patch() journey.Request {
	req := journey.Request{Origin: ticketCity(c.Origin), Destination: ticketCity(c.Destination), Dates: []string{c.TravelDate}, Earliest: wall(c.EarliestDeparture, c.TravelDate), Latest: wall(c.LatestArrival, c.TravelDate), Order: c.Order, HourValue: c.HourValue, Transport: c.Transport, Via: ticketCity(c.Via)}
	req.Preferences = journey.Preferences{BudgetFen: int(math.Round(c.MaxBudgetCNY * 100)), Seats: c.SeatTypes, MaxTransfers: c.MaxTransfers, MinWait: c.MinTransferMinutes, MaxWait: c.MaxTransferMinutes, PreferDirect: c.PreferDirect, Luggage: c.Luggage, AvoidEarly: c.AvoidEarly}
	req.ExtendedStay = c.ExtendedStay
	req.LegWindows = c.LegWindows
	req.PreferredVia = ticketCity(c.PreferredVia)
	req.PreferAirRail = c.PreferAirRail
	req.PreferredSeats = c.PreferredSeats
	if c.AllowTransfer {
		req.Mode = journey.ModeTransfer
	}
	if c.DirectOnly {
		req.Mode = journey.ModeDirect
	}
	for _, city := range c.Boundaries {
		req.Boundaries = append(req.Boundaries, ticketCity(city))
	}
	return req
}

// Input quotes support legacy offline callers. Agent runs always use live providers.
type suppliedQuotes struct{ legs []journey.Leg }

func (q suppliedQuotes) Simulated() bool { return false }
func (q suppliedQuotes) Hubs() []journey.City {
	var hubs []journey.City
	for _, l := range q.legs {
		if c, ok := journey.CityByName(l.To.City); ok && !slices.Contains(hubs, c) {
			hubs = append(hubs, c)
		}
	}
	return hubs
}
func (q suppliedQuotes) Search(_ context.Context, in journey.QuoteQuery) ([]journey.Leg, error) {
	var out []journey.Leg
	for _, l := range q.legs {
		if l.From.City == in.Origin.ID && l.To.City == in.Destination.ID && l.Departs.In(journey.Clock()).Format(time.DateOnly) == in.Date.Format(time.DateOnly) {
			out = append(out, l)
		}
	}
	return out, nil
}
func asLegs(tickets []TicketOption, date string) []journey.Leg {
	var legs []journey.Leg
	for _, t := range tickets {
		dep, ok := parseFlexibleTime(t.DepartAt, date)
		arr, arrOK := parseFlexibleTime(t.ArriveAt, date)
		if !t.Available || !ok || !arrOK {
			continue
		}
		if len(t.ArriveAt) == 5 && arr.Before(dep) {
			arr = arr.Add(24 * time.Hour)
		}
		if t.Mode == "" {
			t.Mode = journey.Rail
		}
		if t.FromCity == "" {
			t.FromCity = t.From
		}
		if t.ToCity == "" {
			t.ToCity = t.To
		}
		if t.TrainNo == "" {
			t.TrainNo = t.ID
		}
		legs = append(legs, journey.Leg{ID: t.TrainNo, Mode: t.Mode, Seat: t.SeatType, Source: t.Source, FareFen: int(math.Round(t.PriceCNY * 100)),
			From: journey.Terminal{ID: strings.TrimSuffix(t.From, "站"), Name: t.From, City: ticketCity(t.FromCity)}, To: journey.Terminal{ID: strings.TrimSuffix(t.To, "站"), Name: t.To, City: ticketCity(t.ToCity)}, Departs: dep, Arrives: arr})
	}
	return legs
}
func asPlan(o journey.Option) TicketPlan {
	data, _ := json.Marshal(o.Legs)
	plan := TicketPlan{PlanID: stableTicketID(string(data)), TotalMinutes: o.ElapsedMinutes, TotalPriceCNY: float64(o.FareFen) / 100, TransferCount: max(0, len(o.Legs)-1), ParetoOptimal: o.Pareto, Risk: o.Reasons, CostFen: o.CostFen, Connections: o.Connections}
	for _, l := range o.Legs {
		plan.Legs = append(plan.Legs, TicketOption{TrainNo: l.ID, From: l.From.Name, To: l.To.Name, FromCity: l.From.City, ToCity: l.To.City, Mode: l.Mode, Source: l.Source, Available: true, SeatType: l.Seat, PriceCNY: float64(l.FareFen) / 100, DepartAt: l.Departs.Format(time.RFC3339), ArriveAt: l.Arrives.Format(time.RFC3339)})
	}
	return plan
}
func searchTickets(ctx context.Context, c TicketPlanConstraints, mode journey.Mode, tickets []TicketOption, limit int) (map[string]any, error) {
	session := journey.Tickets(ctx)
	if session == nil {
		if len(tickets) == 0 {
			return map[string]any{"ok": false, "code": "ticket_source_required"}, nil
		}
		session = &journey.TicketSession{Planner: journey.NewPlanner(suppliedQuotes{asLegs(tickets, c.TravelDate)}, journey.LiveConnector{})}
	}
	r := c.patch()
	r.Mode = mode
	if c.DirectOnly {
		r.Mode = journey.ModeDirect
	}
	result, err := session.Search(ctx, r)
	if err != nil {
		return nil, err
	}
	if limit < 1 {
		limit = defaultTicketPlanLimit
	}
	var plans []TicketPlan
	for _, o := range result.Options[:min(len(result.Options), limit)] {
		plan := asPlan(o)
		plans = append(plans, plan)
		session.Remember(plan.PlanID, o, *result.Applied)
	}
	return map[string]any{"ok": len(plans) > 0, "plans": plans, "warnings": result.Warnings, "issues": result.Check.Issues, "constraints": result.Applied, "rail_notices": result.RailNotices}, nil
}
func ValidateTicketPlan(ctx context.Context, p ValidateTicketPlanParams) (map[string]any, error) {
	c := p.Constraints
	r := c.patch()
	r.Mode = journey.ModeDirect
	if c.MaxTransfers > 0 || c.ExtendedStay || len(c.LegWindows) > 1 {
		r.Mode = journey.ModeTransfer
	}
	legs := asLegs(p.Plan.Legs, c.TravelDate)
	planner := journey.NewPlanner(nil, journey.LiveConnector{})
	if session := journey.Tickets(ctx); session != nil {
		offer, ok := session.Lookup(p.Plan.PlanID)
		if !ok {
			return map[string]any{"valid": false, "ok": false, "issues": []ticketPlanIssue{{Code: "unknown_offer", Message: "请先查询本轮真实报价并传入 plan_id"}}}, nil
		}
		legs = offer.Option.Legs
		planner = session.Planner
		r = offer.Request
	} else if len(legs) != len(p.Plan.Legs) {
		return map[string]any{"valid": false, "ok": false, "issues": []ticketPlanIssue{{Code: "invalid_leg", Message: "时间无效或无票"}}}, nil
	}
	option, check := planner.CheckOption(ctx, r, legs)
	return map[string]any{"ok": check.Valid, "valid": check.Valid, "issues": check.Issues, "plan": asPlan(option)}, nil
}
