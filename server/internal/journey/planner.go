package journey

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

const (
	maxTransferWait   = 6 * time.Hour
	maxPathExpansions = 50000
	maxQuotesPerPair  = 256
)

type Planner struct {
	provider  Provider
	connector Connector
}

func NewPlanner(provider Provider, connector Connector) *Planner {
	return &Planner{provider: provider, connector: connector}
}

type legSearch struct {
	provider         Provider
	connector        Connector
	cache            map[string][]Leg
	request          Request
	check            *Check
	attempts         int
	hourValue        int
	earliest, latest string
	order            string
}

func (p *Planner) Search(ctx context.Context, req Request) (Result, error) {
	resolved, err := validate(req, false)
	if err != nil {
		return Result{}, ValidationError{err}
	}
	s := &sourceState{seats: req.Seats, codes: map[string]string{}, transport: req.Transport}
	ctx = context.WithValue(ctx, sourceKey{}, s)
	var rejected Check
	q := legSearch{
		check: &rejected, request: req, earliest: req.Earliest, latest: req.Latest,
		hourValue: req.HourValue, provider: p.provider, connector: p.connector,
		cache: make(map[string][]Leg), order: req.Order,
	}
	result := Result{Simulated: p.provider.Simulated(), QueriedAt: time.Now().UTC()}
	if req.Mode == ModeTour {
		err = q.touring(ctx, resolved, &result)
		result.Options = result.Tour
		result.Check.Valid = len(result.Tour) > 0
		result.Warnings = s.warnings
		return result, err
	}

	first, last, day := resolved.stops[0], resolved.stops[1], resolved.days[0]
	days := []time.Time{day}
	if req.Latest != "" && (req.Earliest == "" || req.Earliest[:10] < day.Format(time.DateOnly)) && strings.HasPrefix(req.Latest, day.Format(time.DateOnly)) {
		days = append(days, day.AddDate(0, 0, -1))
	}
	for _, searchDay := range days {
		legs, err := q.quotes(ctx, first, last, searchDay)
		if errors.Is(err, context.DeadlineExceeded) {
			s.warn("部分票源查询超时，已保留返回的结果")
		} else if err != nil {
			return Result{}, err
		}
		for _, leg := range legs {
			direct := req
			direct.Mode = ModeDirect
			direct.Via = ""
			direct.Dates = []string{searchDay.Format(time.DateOnly)}
			q.accept(ctx, direct, nil, []Leg{leg}, &result.Direct)
		}

		if ctx.Err() != nil {
			break
		}
		if req.Mode == ModeTransfer {
			part := resolved
			part.days = []time.Time{searchDay}
			err = q.transfers(ctx, part, &result)
			if errors.Is(err, context.DeadlineExceeded) {
				s.warn("换乘查询超时，已保留返回的结果")
				err = nil
				break
			}
			if err != nil {
				return result, err
			}
		}
	}
	if len(result.Transfers) == 0 && req.Mode == ModeTransfer && req.Via == "" && (len(result.Direct) == 0 || len(resolved.area) > 0) && ctx.Err() == nil && s.calls < maxProviderCalls && len(result.CheckedCities) > 0 {
		extra := shortlist(first, last, resolved)
		if len(extra) > 4 && (s.calls > 0 || len(s.warnings) == 0) {
			result.Replanned = true
			if err := q.searchPaths(ctx, resolved, &result, extra[4:min(8, len(extra))]); err != nil && ctx.Err() == nil {
				return result, err
			}
		}
	}
	if q.attempts >= maxPathExpansions {
		s.warn("已达候选组合上限，仅显示已核实方案")
	}
	result.Direct = q.limitByKind(result.Direct, 10)
	result.Transfers = q.limitByKind(result.Transfers, 10)
	pool := append(slices.Clone(result.Direct), result.Transfers...)
	if req.Via != "" || len(resolved.area) != 0 {
		pool = result.Transfers
	}
	slices.SortStableFunc(pool, q.compare)
	markPareto(pool)
	result.Options = pool[:min(10, len(pool))]
	result.Check.Valid = len(result.Options) > 0
	if !result.Check.Valid {
		result.Check = rejected
		if len(result.Check.Issues) == 0 {
			result.Check.reject(Issue{Code: "no_offer", Message: "未查到满足全部条件的班次"})
		}
	}
	result.Warnings = s.warnings
	return result, err
}

func (q legSearch) quotes(ctx context.Context, from, to City, day time.Time) ([]Leg, error) {
	key := from.ID + ":" + to.ID + ":" + day.Format(time.DateOnly)
	if cached, ok := q.cache[key]; ok {
		return cached, nil
	}
	legs, err := q.provider.Search(ctx, QuoteQuery{Origin: from, Destination: to, Date: day})
	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return nil, fmt.Errorf("未能查询 %s 至 %s 的班次: %w", from.Name, to.Name, err)
	}
	unique := make(map[string]bool)
	valid := make([]Leg, 0, len(legs))
	for _, leg := range legs {
		if !usable(leg) || unique[leg.ID] || leg.From.City != from.ID || leg.To.City != to.ID ||
			leg.Departs.In(localTime).Format(time.DateOnly) != day.Format(time.DateOnly) {
			continue
		}
		if !q.request.allows(leg) {
			q.check.reject(Issue{Code: "outside_constraints", Message: "候选超出时间窗或不符合席别、交通方式"})
			continue
		}
		unique[leg.ID] = true
		valid = append(valid, leg)
	}
	slices.SortStableFunc(valid, func(a, b Leg) int { return a.Departs.Compare(b.Departs) })
	valid = valid[:min(maxQuotesPerPair, len(valid))]
	q.cache[key] = valid
	return valid, err
}

func (q *legSearch) transfers(ctx context.Context, resolved route, result *Result) error {
	first, last := resolved.stops[0], resolved.stops[1]
	hubs := shortlist(first, last, resolved)
	if len(hubs) == 0 && resolved.via.ID != "" {
		if state, ok := ctx.Value(sourceKey{}).(*sourceState); ok {
			state.warn("指定中转城市" + resolved.via.Name + "不在选区内")
		}
	}
	if supplied, ok := q.provider.(interface{ Hubs() []City }); ok && len(hubs) > 0 {
		hubs = supplied.Hubs()
	}
	return q.searchPaths(ctx, resolved, result, hubs[:min(4, len(hubs))])
}

// A bounded path search shares leg quotes across direct, one- and two-change options.
func (q *legSearch) searchPaths(ctx context.Context, resolved route, result *Result, hubs []City) error {
	first, last := resolved.stops[0], resolved.stops[1]
	day := resolved.days[0]
	req := q.request
	req.Dates = []string{day.Format(time.DateOnly)}
	for _, via := range hubs {
		if via.ID == first.ID || via.ID == last.ID {
			continue
		}
		if len(resolved.area) > 0 && !model.PointInTransferArea(resolved.area, via.point()) {
			continue
		}
		if !slices.Contains(result.CheckedCities, via.Name) {
			result.CheckedCities = append(result.CheckedCities, via.Name)
		}
		if err := q.follow(ctx, req, resolved.area, []City{first, via, last}, day, nil, &result.Transfers); err != nil {
			return err
		}
	}
	if req.transferLimit() < 2 {
		return nil
	}
	others := hubs
	if req.Via != "" {
		auto := resolved
		auto.via = City{}
		others = shortlist(first, last, auto)
		if supplied, ok := q.provider.(interface{ Hubs() []City }); ok {
			others = supplied.Hubs()
		}
		hubs = []City{resolved.via}
	}
	for _, a := range hubs {
		for _, b := range others[:min(4, len(others))] {
			if a.ID == b.ID || b.ID == first.ID || b.ID == last.ID || a.ID == first.ID || a.ID == last.ID {
				continue
			}
			if len(resolved.area) > 0 && (!model.PointInTransferArea(resolved.area, a.point()) || !model.PointInTransferArea(resolved.area, b.point())) {
				continue
			}
			if !slices.Contains(result.CheckedCities, b.Name) {
				result.CheckedCities = append(result.CheckedCities, b.Name)
			}
			if err := q.follow(ctx, req, resolved.area, []City{first, a, b, last}, day, nil, &result.Transfers); err != nil {
				return err
			}
			if req.Via != "" {
				if err := q.follow(ctx, req, resolved.area, []City{first, b, a, last}, day, nil, &result.Transfers); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
func (q *legSearch) follow(ctx context.Context, r Request, area []model.GeoPoint, path []City, day time.Time, prev []Leg, out *[]Option) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if q.attempts >= maxPathExpansions {
		return nil
	}
	legs, err := q.quotes(ctx, path[0], path[1], day)
	if err != nil {
		return err
	}
	for _, leg := range legs {
		if q.attempts >= maxPathExpansions || ctx.Err() != nil {
			return ctx.Err()
		}
		if len(prev) > 0 {
			wait := leg.Departs.Sub(prev[len(prev)-1].Arrives)
			if wait < 0 {
				continue
			}
			if wait > time.Duration(r.waitLimit())*time.Minute {
				break
			}
		}
		q.attempts++
		chain := append(slices.Clone(prev), leg)
		if len(path) == 2 {
			q.accept(ctx, r, area, chain, out)
			continue
		}
		end := startOfDay(leg.Arrives.Add(time.Duration(r.waitLimit()) * time.Minute))
		for next := startOfDay(leg.Arrives); !next.After(end); next = next.AddDate(0, 0, 1) {
			if err := q.follow(ctx, r, area, path[1:], next, chain, out); err != nil {
				return err
			}
		}
	}
	return nil
}
func (q legSearch) accept(ctx context.Context, r Request, area []model.GeoPoint, legs []Leg, out *[]Option) {
	o, check := checkLegs(ctx, q.connector, r, area, legs)
	if !check.Valid {
		for _, issue := range check.Issues {
			q.check.reject(issue)
		}
		return
	}
	*out = append(*out, o)
	if len(*out) >= 512 {
		*out = q.limitByKind(*out, 32)
	}
}

func shortlist(first, last City, resolved route) []City {
	if resolved.via.ID != "" {
		if len(resolved.area) != 0 && !model.PointInTransferArea(resolved.area, resolved.via.point()) {
			return nil
		}
		return []City{resolved.via}
	}
	direct := distance(first.point(), last.point())
	candidates := make([]City, 0, len(cities))
	for _, city := range cities {
		if city.ID == first.ID || city.ID == last.ID {
			continue
		}
		if len(resolved.area) != 0 && !model.PointInTransferArea(resolved.area, city.point()) {
			continue
		}
		detour := distance(first.point(), city.point()) + distance(city.point(), last.point()) - direct
		if len(resolved.area) == 0 && detour > math.Max(120, direct*.38) {
			continue
		}
		candidates = append(candidates, city)
	}
	score := func(city City) float64 {
		return distance(first.point(), city.point()) + distance(city.point(), last.point()) - math.Min(direct*.08, float64(city.hub*18))
	}
	slices.SortStableFunc(candidates, func(a, b City) int {
		if score(a) < score(b) {
			return -1
		}
		if score(a) > score(b) {
			return 1
		}
		return 0
	})
	return candidates
}

func startOfDay(t time.Time) time.Time {
	year, month, day := t.In(localTime).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, localTime)
}

// Legacy tour requests specify a travel date for each sightseeing leg. A stay
// separates two independent tickets and does not count toward time in transit.
func (q legSearch) touring(ctx context.Context, resolved route, result *Result) error {
	paths := []Option{{Kind: "tour"}}
	for i, day := range resolved.days {
		from, to := resolved.stops[i], resolved.stops[i+1]
		legs, err := q.quotes(ctx, from, to, day)
		if err != nil {
			return err
		}
		direct := q.request
		direct.Mode, direct.Origin, direct.Destination = ModeDirect, from.ID, to.ID
		direct.Dates = []string{day.Format(time.DateOnly)}
		next := make([]Option, 0, len(legs))
		for _, leg := range legs {
			part, check := checkLegs(ctx, q.connector, direct, nil, []Leg{leg})
			if !check.Valid {
				continue
			}
			var best Option
			for _, path := range paths {
				if len(path.Legs) > 0 && leg.Departs.Before(path.Legs[len(path.Legs)-1].Arrives) {
					continue
				}
				candidate := path
				candidate.FareFen += part.FareFen
				if direct.BudgetFen > 0 && candidate.FareFen > direct.BudgetFen {
					continue
				}
				candidate.ElapsedMinutes += part.ElapsedMinutes
				candidate.RiskMinutes += part.RiskMinutes
				candidate.CostFen += part.CostFen
				candidate.Legs = append(slices.Clone(path.Legs), leg)
				if len(best.Legs) == 0 || q.compare(candidate, best) < 0 {
					best = candidate
				}
			}
			if len(best.Legs) > 0 {
				next = append(next, best)
			}
		}
		if len(next) == 0 {
			result.MissingSegments = append(result.MissingSegments, from.Name+" 至 "+to.Name)
			break
		}
		paths = next
	}
	if len(result.MissingSegments) == 0 {
		result.Tour = q.limitByKind(paths, 10)
	}
	return nil
}

func (q legSearch) compare(a, b Option) int {
	byPrice := a.FareFen - b.FareFen
	byTime := a.ElapsedMinutes - b.ElapsedMinutes
	if q.order == "value" {
		cost := byPrice*60 + (byTime+a.RiskMinutes-b.RiskMinutes)*q.hourValue*100
		if cost != 0 {
			return cost
		}
	}
	if q.order == "time" && byTime != 0 {
		return byTime
	}
	if byPrice != 0 {
		return byPrice
	}
	if byTime != 0 {
		return byTime
	}
	return a.RiskMinutes - b.RiskMinutes
}

func (q legSearch) limitByKind(options []Option, limit int) []Option {
	slices.SortStableFunc(options, q.compare)
	counts := make(map[string]int)
	kept := options[:0]
	for _, option := range options {
		departs := option.Legs[0].Departs.In(localTime).Format(wallTimeLayout)
		arrives := option.Legs[len(option.Legs)-1].Arrives.In(localTime).Format(wallTimeLayout)
		if q.earliest != "" && departs < q.earliest || q.latest != "" && arrives > q.latest {
			continue
		}
		kind := option.Kind
		if kind == "direct" {
			kind = string(option.Legs[0].Mode)
		}
		if counts[kind] < limit {
			kept = append(kept, option)
			counts[kind]++
		}
	}
	return kept
}
