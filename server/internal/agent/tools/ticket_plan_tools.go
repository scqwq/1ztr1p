package tools

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

const (
	defaultMinTransferMinutes = 20
	defaultMaxTransferMinutes = 240
	defaultTicketPlanLimit    = 8
)

type TicketPlanConstraints struct {
	Origin             string   `json:"origin,omitempty" jsonschema_description:"Departure station or city"`
	Destination        string   `json:"destination,omitempty" jsonschema_description:"Arrival station or city"`
	TravelDate         string   `json:"travel_date,omitempty" jsonschema_description:"Travel date in YYYY-MM-DD format"`
	EarliestDeparture  string   `json:"earliest_departure,omitempty" jsonschema_description:"Earliest acceptable departure time"`
	LatestArrival      string   `json:"latest_arrival,omitempty" jsonschema_description:"Latest acceptable arrival time"`
	SeatTypes          []string `json:"seat_types,omitempty" jsonschema_description:"Acceptable seat types"`
	MaxTransfers       int      `json:"max_transfers,omitempty" jsonschema_description:"Maximum allowed transfer count"`
	MaxBudgetCNY       float64  `json:"max_budget_cny,omitempty" jsonschema_description:"Maximum total ticket budget in CNY"`
	MinTransferMinutes int      `json:"min_transfer_minutes,omitempty" jsonschema_description:"Minimum safe transfer window in minutes"`
	MaxTransferMinutes int      `json:"max_transfer_minutes,omitempty" jsonschema_description:"Maximum acceptable transfer wait in minutes"`
	PreferDirect       bool     `json:"prefer_direct,omitempty" jsonschema_description:"Whether direct trains should be preferred when feasible"`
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
	ID              string  `json:"id,omitempty" jsonschema_description:"Stable candidate ID from provider or planner"`
	TrainNo         string  `json:"train_no,omitempty"`
	From            string  `json:"from" jsonschema:"required"`
	To              string  `json:"to" jsonschema:"required"`
	DepartAt        string  `json:"depart_at" jsonschema:"required" jsonschema_description:"Departure time, preferably RFC3339 or YYYY-MM-DD HH:mm"`
	ArriveAt        string  `json:"arrive_at" jsonschema:"required" jsonschema_description:"Arrival time, preferably RFC3339 or YYYY-MM-DD HH:mm"`
	SeatType        string  `json:"seat_type,omitempty"`
	PriceCNY        float64 `json:"price_cny" jsonschema:"required"`
	Available       bool    `json:"available"`
	Remaining       int     `json:"remaining,omitempty"`
	DurationMinutes int     `json:"duration_minutes,omitempty"`
	Source          string  `json:"source,omitempty"`
}

type SearchDirectTicketsParams struct {
	Origin           string         `json:"origin" jsonschema:"required"`
	Destination      string         `json:"destination" jsonschema:"required"`
	TravelDate       string         `json:"travel_date" jsonschema:"required" jsonschema_description:"YYYY-MM-DD"`
	SeatTypes        []string       `json:"seat_types,omitempty"`
	MaxPriceCNY      float64        `json:"max_price_cny,omitempty"`
	LatestArrival    string         `json:"latest_arrival,omitempty"`
	CandidateTickets []TicketOption `json:"candidate_tickets,omitempty" jsonschema_description:"Normalized tickets from 12306 MCP or another provider. If omitted, the tool returns a source-required observation."`
	Limit            int            `json:"limit,omitempty"`
}

type FindSplitTicketPlansParams struct {
	Origin           string                `json:"origin" jsonschema:"required"`
	Destination      string                `json:"destination" jsonschema:"required"`
	TravelDate       string                `json:"travel_date" jsonschema:"required"`
	Constraints      TicketPlanConstraints `json:"constraints,omitempty"`
	CandidateTickets []TicketOption        `json:"candidate_tickets" jsonschema:"required" jsonschema_description:"Normalized leg candidates from direct or transfer searches"`
	MaxTransfers     int                   `json:"max_transfers,omitempty"`
	Limit            int                   `json:"limit,omitempty"`
}

type TicketPlan struct {
	PlanID          string         `json:"plan_id,omitempty"`
	Legs            []TicketOption `json:"legs" jsonschema:"required"`
	TotalPriceCNY   float64        `json:"total_price_cny,omitempty"`
	TotalMinutes    int            `json:"total_minutes,omitempty"`
	TransferCount   int            `json:"transfer_count,omitempty"`
	ParetoOptimal   bool           `json:"pareto_optimal,omitempty"`
	OptimizationTag string         `json:"optimization_tag,omitempty"`
}

type ValidateTicketPlanParams struct {
	Plan        TicketPlan            `json:"plan" jsonschema:"required"`
	Constraints TicketPlanConstraints `json:"constraints,omitempty"`
}

type ticketPlanIssue struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Leg     int    `json:"leg,omitempty"`
}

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
	return map[string]any{
		"ok":          true,
		"plan_id":     stableTicketID(goal),
		"goal":        goal,
		"constraints": normalizeConstraints(params.Constraints),
		"steps":       steps,
		"policy":      "Call validate_ticket_plan before presenting a final ticket plan to the user.",
	}, nil
}

func SearchDirectTickets(ctx context.Context, params SearchDirectTicketsParams) (map[string]any, error) {
	if strings.TrimSpace(params.Origin) == "" || strings.TrimSpace(params.Destination) == "" || strings.TrimSpace(params.TravelDate) == "" {
		return nil, errors.New("origin, destination, and travel_date are required")
	}
	if len(params.CandidateTickets) == 0 {
		return map[string]any{
			"ok":        false,
			"code":      "ticket_source_required",
			"message":   "No candidate tickets were provided. Call an available 12306 MCP ticket search tool first, then pass normalized candidates back into search_direct_tickets.",
			"retryable": true,
			"recommended_mcp_keywords": []string{
				"12306", "ticket", "train", "transfer", "leftTicket", "余票", "中转",
			},
			"normalized_request": map[string]any{
				"origin":      params.Origin,
				"destination": params.Destination,
				"travel_date": params.TravelDate,
				"seat_types":  params.SeatTypes,
			},
		}, nil
	}

	constraints := normalizeConstraints(TicketPlanConstraints{
		Origin:        params.Origin,
		Destination:   params.Destination,
		TravelDate:    params.TravelDate,
		SeatTypes:     params.SeatTypes,
		MaxBudgetCNY:  params.MaxPriceCNY,
		LatestArrival: params.LatestArrival,
		MaxTransfers:  0,
	})
	candidates := filterTickets(params.CandidateTickets, constraints, true)
	plans := make([]TicketPlan, 0, len(candidates))
	for _, candidate := range candidates {
		plans = append(plans, summarizePlan(TicketPlan{Legs: []TicketOption{candidate}}, constraints.TravelDate))
	}
	plans = paretoPlans(plans)
	sortTicketPlans(plans)
	return map[string]any{
		"ok":          true,
		"plans":       limitPlans(plans, normalizeLimit(params.Limit)),
		"solver":      solverSummary("direct_ticket_milp", constraints, len(params.CandidateTickets), len(plans)),
		"constraints": constraints,
	}, nil
}

func FindSplitTicketPlans(ctx context.Context, params FindSplitTicketPlansParams) (map[string]any, error) {
	if strings.TrimSpace(params.Origin) == "" || strings.TrimSpace(params.Destination) == "" || strings.TrimSpace(params.TravelDate) == "" {
		return nil, errors.New("origin, destination, and travel_date are required")
	}
	if len(params.CandidateTickets) == 0 {
		return nil, errors.New("candidate_tickets are required")
	}
	constraints := normalizeConstraints(params.Constraints)
	constraints.Origin = firstNonEmpty(constraints.Origin, params.Origin)
	constraints.Destination = firstNonEmpty(constraints.Destination, params.Destination)
	constraints.TravelDate = firstNonEmpty(constraints.TravelDate, params.TravelDate)
	if params.MaxTransfers > 0 {
		constraints.MaxTransfers = params.MaxTransfers
	}
	if constraints.MaxTransfers < 1 {
		constraints.MaxTransfers = 2
	}

	candidates := filterTickets(params.CandidateTickets, constraints, false)
	plans := enumerateSplitPlans(candidates, constraints)
	plans = paretoPlans(plans)
	sortTicketPlans(plans)
	return map[string]any{
		"ok":          true,
		"plans":       limitPlans(plans, normalizeLimit(params.Limit)),
		"solver":      solverSummary("split_ticket_symbolic_milp_pareto", constraints, len(params.CandidateTickets), len(plans)),
		"constraints": constraints,
	}, nil
}

func ValidateTicketPlan(ctx context.Context, params ValidateTicketPlanParams) (map[string]any, error) {
	constraints := normalizeConstraints(params.Constraints)
	plan := summarizePlan(params.Plan, constraints.TravelDate)
	issues := validatePlan(plan, constraints)
	return map[string]any{
		"ok":              len(issues) == 0,
		"valid":           len(issues) == 0,
		"issues":          issues,
		"plan":            plan,
		"constraint_note": "Hard constraints must pass before the assistant recommends the plan. Soft tradeoffs should be disclosed to the user.",
	}, nil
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
		"Filter and rank direct train tickets from normalized provider candidates; asks for 12306 MCP candidates when none are supplied.",
		SearchDirectTickets,
	)
}

func NewFindSplitTicketPlansTool() (tool.InvokableTool, error) {
	return utils.InferTool(
		"find_split_ticket_plans",
		"Build split-ticket or transfer plans with symbolic constraints, MILP-style path selection, and Pareto ranking.",
		FindSplitTicketPlans,
	)
}

func NewValidateTicketPlanTool() (tool.InvokableTool, error) {
	return utils.InferTool(
		"validate_ticket_plan",
		"Validate ticket plans against time, transfer, budget, availability, and continuity constraints before final recommendation.",
		ValidateTicketPlan,
	)
}

func defaultTicketPlanSteps(constraints TicketPlanConstraints) []TicketPlanStep {
	steps := []TicketPlanStep{
		{Action: "Extract origin, destination, date, passenger preferences, budget, latest arrival, and transfer tolerance.", Tool: "write_plan"},
		{Action: "Search direct ticket candidates from 12306 MCP, then normalize them for ranking.", Tool: "search_direct_tickets", DependsOn: []string{"step_01"}},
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

func filterTickets(candidates []TicketOption, constraints TicketPlanConstraints, directOnly bool) []TicketOption {
	out := make([]TicketOption, 0, len(candidates))
	for _, candidate := range candidates {
		candidate = normalizeTicket(candidate)
		if directOnly && (!sameStation(candidate.From, constraints.Origin) || !sameStation(candidate.To, constraints.Destination)) {
			continue
		}
		if !candidate.Available {
			continue
		}
		if constraints.MaxBudgetCNY > 0 && candidate.PriceCNY > constraints.MaxBudgetCNY {
			continue
		}
		if len(constraints.SeatTypes) > 0 && !containsFold(constraints.SeatTypes, candidate.SeatType) {
			continue
		}
		if !timeWithinBounds(candidate, constraints) {
			continue
		}
		out = append(out, candidate)
	}
	return out
}

func enumerateSplitPlans(candidates []TicketOption, constraints TicketPlanConstraints) []TicketPlan {
	byFrom := map[string][]TicketOption{}
	for _, candidate := range candidates {
		key := normalizeStation(candidate.From)
		byFrom[key] = append(byFrom[key], candidate)
	}
	for key := range byFrom {
		sort.SliceStable(byFrom[key], func(i, j int) bool {
			return byFrom[key][i].DepartAt < byFrom[key][j].DepartAt
		})
	}

	maxLegs := constraints.MaxTransfers + 1
	plans := make([]TicketPlan, 0)
	var walk func(current string, legs []TicketOption, visited map[string]bool)
	walk = func(current string, legs []TicketOption, visited map[string]bool) {
		if len(legs) > maxLegs {
			return
		}
		if sameStation(current, constraints.Destination) && len(legs) > 0 {
			plan := summarizePlan(TicketPlan{Legs: append([]TicketOption(nil), legs...)}, constraints.TravelDate)
			if len(validatePlan(plan, constraints)) == 0 {
				plans = append(plans, plan)
			}
			return
		}
		if len(legs) == maxLegs {
			return
		}
		for _, next := range byFrom[normalizeStation(current)] {
			if visited[normalizeStation(next.To)] {
				continue
			}
			if len(legs) > 0 && !transferWindowOK(legs[len(legs)-1], next, constraints) {
				continue
			}
			visited[normalizeStation(next.To)] = true
			walk(next.To, append(legs, next), visited)
			delete(visited, normalizeStation(next.To))
		}
	}

	visited := map[string]bool{normalizeStation(constraints.Origin): true}
	walk(constraints.Origin, nil, visited)
	return plans
}

func validatePlan(plan TicketPlan, constraints TicketPlanConstraints) []ticketPlanIssue {
	issues := make([]ticketPlanIssue, 0)
	if len(plan.Legs) == 0 {
		return append(issues, ticketPlanIssue{Code: "empty_plan", Message: "plan must contain at least one leg"})
	}
	if constraints.Origin != "" && !sameStation(plan.Legs[0].From, constraints.Origin) {
		issues = append(issues, ticketPlanIssue{Code: "origin_mismatch", Message: "first leg does not start from requested origin", Leg: 1})
	}
	if constraints.Destination != "" && !sameStation(plan.Legs[len(plan.Legs)-1].To, constraints.Destination) {
		issues = append(issues, ticketPlanIssue{Code: "destination_mismatch", Message: "last leg does not arrive at requested destination", Leg: len(plan.Legs)})
	}
	if constraints.MaxTransfers >= 0 && len(plan.Legs)-1 > constraints.MaxTransfers {
		issues = append(issues, ticketPlanIssue{Code: "too_many_transfers", Message: "plan exceeds maximum transfer count"})
	}
	if constraints.MaxBudgetCNY > 0 && plan.TotalPriceCNY > constraints.MaxBudgetCNY {
		issues = append(issues, ticketPlanIssue{Code: "budget_exceeded", Message: "total price exceeds budget"})
	}
	for i, leg := range plan.Legs {
		if !leg.Available {
			issues = append(issues, ticketPlanIssue{Code: "ticket_unavailable", Message: "leg is not available", Leg: i + 1})
		}
		if len(constraints.SeatTypes) > 0 && !containsFold(constraints.SeatTypes, leg.SeatType) {
			issues = append(issues, ticketPlanIssue{Code: "seat_type_not_allowed", Message: "leg seat type is outside requested seat types", Leg: i + 1})
		}
		if !timeWithinBounds(leg, constraints) {
			issues = append(issues, ticketPlanIssue{Code: "time_window_violation", Message: "leg violates requested departure or arrival time window", Leg: i + 1})
		}
		if i == 0 {
			continue
		}
		prev := plan.Legs[i-1]
		if !sameStation(prev.To, leg.From) {
			issues = append(issues, ticketPlanIssue{Code: "broken_continuity", Message: "transfer station does not match previous arrival station", Leg: i + 1})
		}
		if !transferWindowOK(prev, leg, constraints) {
			issues = append(issues, ticketPlanIssue{Code: "unsafe_transfer_window", Message: "transfer wait is outside safe bounds", Leg: i + 1})
		}
	}
	return issues
}

func summarizePlan(plan TicketPlan, travelDate string) TicketPlan {
	total := 0.0
	for i := range plan.Legs {
		plan.Legs[i] = normalizeTicket(plan.Legs[i])
		total += plan.Legs[i].PriceCNY
	}
	plan.TotalPriceCNY = math.Round(total*100) / 100
	plan.TransferCount = maxInt(0, len(plan.Legs)-1)
	plan.TotalMinutes = planDurationMinutes(plan.Legs, travelDate)
	if plan.PlanID == "" {
		plan.PlanID = stableTicketID(fmt.Sprintf("%s:%d:%f", legSignature(plan.Legs), plan.TotalMinutes, plan.TotalPriceCNY))
	}
	plan.OptimizationTag = "min_price_then_duration_then_transfers"
	return plan
}

func paretoPlans(plans []TicketPlan) []TicketPlan {
	out := make([]TicketPlan, 0, len(plans))
	for i, plan := range plans {
		dominated := false
		for j, other := range plans {
			if i == j {
				continue
			}
			if dominates(other, plan) {
				dominated = true
				break
			}
		}
		if !dominated {
			plan.ParetoOptimal = true
			out = append(out, plan)
		}
	}
	return out
}

func dominates(a, b TicketPlan) bool {
	return a.TotalPriceCNY <= b.TotalPriceCNY &&
		a.TotalMinutes <= b.TotalMinutes &&
		a.TransferCount <= b.TransferCount &&
		(a.TotalPriceCNY < b.TotalPriceCNY || a.TotalMinutes < b.TotalMinutes || a.TransferCount < b.TransferCount)
}

func solverSummary(method string, constraints TicketPlanConstraints, candidates int, pareto int) map[string]any {
	return map[string]any{
		"method":            method,
		"candidate_count":   candidates,
		"pareto_count":      pareto,
		"decision_variable": "x_leg_i_j in {0,1}; choose ordered legs that form a continuous path from origin to destination",
		"hard_constraints": []string{
			"path starts at origin and ends at destination",
			"leg arrival station equals next leg departure station",
			"departure times are increasing",
			"transfer wait is within min/max transfer minutes",
			"seat type, availability, budget, and time windows are respected",
		},
		"objective":    "lexicographic minimize(total_price_cny, total_minutes, transfer_count); return non-dominated Pareto frontier",
		"symbol_table": constraints,
	}
}

func sortTicketPlans(plans []TicketPlan) {
	sort.SliceStable(plans, func(i, j int) bool {
		if plans[i].TotalPriceCNY != plans[j].TotalPriceCNY {
			return plans[i].TotalPriceCNY < plans[j].TotalPriceCNY
		}
		if plans[i].TotalMinutes != plans[j].TotalMinutes {
			return plans[i].TotalMinutes < plans[j].TotalMinutes
		}
		return plans[i].TransferCount < plans[j].TransferCount
	})
}

func limitPlans(plans []TicketPlan, limit int) []TicketPlan {
	if limit >= len(plans) {
		return plans
	}
	return plans[:limit]
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return defaultTicketPlanLimit
	}
	if limit > 20 {
		return 20
	}
	return limit
}

func normalizeTicket(ticket TicketOption) TicketOption {
	ticket.From = strings.TrimSpace(ticket.From)
	ticket.To = strings.TrimSpace(ticket.To)
	ticket.TrainNo = strings.TrimSpace(ticket.TrainNo)
	ticket.SeatType = strings.TrimSpace(ticket.SeatType)
	ticket.DepartAt = strings.TrimSpace(ticket.DepartAt)
	ticket.ArriveAt = strings.TrimSpace(ticket.ArriveAt)
	if ticket.ID == "" {
		ticket.ID = stableTicketID(ticket.TrainNo + ticket.From + ticket.To + ticket.DepartAt + ticket.ArriveAt + ticket.SeatType)
	}
	if ticket.DurationMinutes <= 0 {
		if depart, arrive, ok := parseLegTimes(ticket, ""); ok {
			ticket.DurationMinutes = int(arrive.Sub(depart).Minutes())
		}
	}
	return ticket
}

func timeWithinBounds(ticket TicketOption, constraints TicketPlanConstraints) bool {
	depart, arrive, ok := parseLegTimes(ticket, constraints.TravelDate)
	if !ok {
		return true
	}
	if constraints.EarliestDeparture != "" {
		minDepart, ok := parseFlexibleTime(constraints.EarliestDeparture, constraints.TravelDate)
		if ok && depart.Before(minDepart) {
			return false
		}
	}
	if constraints.LatestArrival != "" {
		maxArrive, ok := parseFlexibleTime(constraints.LatestArrival, constraints.TravelDate)
		if ok && arrive.After(maxArrive) {
			return false
		}
	}
	return true
}

func transferWindowOK(prev TicketOption, next TicketOption, constraints TicketPlanConstraints) bool {
	_, prevArrive, prevOK := parseLegTimes(prev, constraints.TravelDate)
	nextDepart, _, nextOK := parseLegTimes(next, constraints.TravelDate)
	if !prevOK || !nextOK {
		return true
	}
	wait := int(nextDepart.Sub(prevArrive).Minutes())
	return wait >= constraints.MinTransferMinutes && wait <= constraints.MaxTransferMinutes
}

func planDurationMinutes(legs []TicketOption, travelDate string) int {
	if len(legs) == 0 {
		return 0
	}
	start, _, startOK := parseLegTimes(legs[0], travelDate)
	_, end, endOK := parseLegTimes(legs[len(legs)-1], travelDate)
	if startOK && endOK {
		return int(end.Sub(start).Minutes())
	}
	total := 0
	for _, leg := range legs {
		total += maxInt(0, leg.DurationMinutes)
	}
	return total
}

func parseLegTimes(ticket TicketOption, travelDate string) (time.Time, time.Time, bool) {
	depart, departOK := parseFlexibleTime(ticket.DepartAt, travelDate)
	arrive, arriveOK := parseFlexibleTime(ticket.ArriveAt, travelDate)
	if !departOK || !arriveOK {
		return time.Time{}, time.Time{}, false
	}
	if arrive.Before(depart) {
		arrive = arrive.Add(24 * time.Hour)
	}
	return depart, arrive, true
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
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed, true
		}
	}
	if travelDate != "" {
		if parsed, err := time.ParseInLocation("2006-01-02 15:04", travelDate+" "+value, time.Local); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

func legSignature(legs []TicketOption) string {
	parts := make([]string, 0, len(legs))
	for _, leg := range legs {
		parts = append(parts, leg.TrainNo+"|"+leg.From+"|"+leg.To+"|"+leg.DepartAt+"|"+leg.ArriveAt)
	}
	return strings.Join(parts, "->")
}

func stableTicketID(value string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(value))
	return fmt.Sprintf("tp_%08x", h.Sum32())
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func sameStation(a, b string) bool {
	return normalizeStation(a) == normalizeStation(b)
}

func normalizeStation(value string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), " ", ""))
}

func containsFold(values []string, needle string) bool {
	for _, value := range values {
		if strings.EqualFold(strings.TrimSpace(value), strings.TrimSpace(needle)) {
			return true
		}
	}
	return false
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
