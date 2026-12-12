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

const maxTransferWait = 6 * time.Hour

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
	hourValue        int
	earliest, latest string
	order            string
}

func (p *Planner) Search(ctx context.Context, req Request) (Result, error) {
	resolved, err := validate(req, false)
	if err != nil {
		return Result{}, ValidationError{err}
	}
	s := &sourceState{codes: map[string]string{}, transport: req.Transport}
	ctx = context.WithValue(ctx, sourceKey{}, s)
	q := legSearch{earliest: req.Earliest, latest: req.Latest, hourValue: req.HourValue, provider: p.provider, connector: p.connector, cache: make(map[string][]Leg), order: req.Order}
	result := Result{Simulated: p.provider.Simulated(), QueriedAt: time.Now().UTC()}
	if req.Mode == ModeTour {
		err = q.touring(ctx, resolved, &result)
		result.Options = result.Tour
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
			result.Direct = append(result.Direct, combine("direct", nil, leg, Connection{}))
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
	result.Direct = q.limitByKind(result.Direct, 10)
	result.Transfers = q.limitByKind(result.Transfers, 10)
	pool := append(slices.Clone(result.Direct), result.Transfers...)
	if req.Via != "" || len(resolved.area) != 0 {
		pool = result.Transfers
	}
	slices.SortStableFunc(pool, q.compare)
	result.Options = pool[:min(10, len(pool))]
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
		if leg.ID == "" || unique[leg.ID] || leg.From.City != from.ID || leg.To.City != to.ID ||
			leg.From.ID == "" || leg.To.ID == "" || !leg.Arrives.After(leg.Departs) ||
			leg.Departs.In(localTime).Format(time.DateOnly) != day.Format(time.DateOnly) ||
			leg.FareFen < 0 || (leg.Mode != Rail && leg.Mode != Flight) {
			continue
		}
		unique[leg.ID] = true
		valid = append(valid, leg)
	}
	q.cache[key] = valid
	return valid, err
}

func (q legSearch) transfers(ctx context.Context, resolved route, result *Result) error {
	first, last, day := resolved.stops[0], resolved.stops[1], resolved.days[0]
	hubs := shortlist(first, last, resolved)
	for index, via := range hubs {
		result.CheckedCities = append(result.CheckedCities, via.Name)
		connections, err := q.viaCity(ctx, first, via, last, day, resolved.area)
		if err != nil {
			return err
		}
		result.Transfers = append(result.Transfers, connections...)
		if index >= 4 && hasAirRail(result.Transfers) {
			break
		}
		if index == 7 {
			break
		}
	}

	return nil
}

func shortlist(first, last City, resolved route) []City {
	if resolved.via.ID != "" {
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
		return distance(first.point(), city.point()) + distance(city.point(), last.point()) - float64(city.hub*45)
	}
	slices.SortStableFunc(candidates, func(a, b City) int {
		if (a.hub > 0) != (b.hub > 0) {
			if a.hub > 0 {
				return -1
			}
			return 1
		}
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

func hasAirRail(options []Option) bool {
	for _, option := range options {
		if option.Kind == "air_rail" {
			return true
		}
	}
	return false
}

func (q legSearch) viaCity(ctx context.Context, first, via, last City, day time.Time, area []model.GeoPoint) ([]Option, error) {
	inbound, err := q.quotes(ctx, first, via, day)
	if err != nil {
		return nil, err
	}
	var options []Option
	for _, a := range inbound {
		earliestDay := startOfDay(a.Arrives)
		latestDay := startOfDay(a.Arrives.Add(maxTransferWait))
		for departureDay := earliestDay; !departureDay.After(latestDay); departureDay = departureDay.AddDate(0, 0, 1) {
			outbound, err := q.quotes(ctx, via, last, departureDay)
			if err != nil {
				return nil, err
			}
			for _, b := range outbound {
				if len(area) != 0 {
					if locator, ok := q.connector.(interface {
						Locate(context.Context, Terminal, Transport) Terminal
					}); ok {
						a.To = locator.Locate(ctx, a.To, a.Mode)
						b.From = locator.Locate(ctx, b.From, b.Mode)
						if a.To.Point == nil || b.From.Point == nil {
							if s, ok := ctx.Value(sourceKey{}).(*sourceState); ok {
								s.warn("部分站点坐标无法核实，已从选区结果中排除")
							}
						}
					}
				}
				if len(area) != 0 && (!insideTerminal(area, a.To) || !insideTerminal(area, b.From)) {
					continue
				}
				conn, ok, err := q.connection(ctx, a, b, maxTransferWait)
				if err != nil {
					return nil, err
				}
				if ok {
					kind := "rail_rail"
					if a.Mode != b.Mode {
						kind = "air_rail"
					} else if a.Mode == Flight {
						kind = "flight_flight"
					}
					options = append(options, combine(kind, []Leg{a}, b, conn))
				}
			}
		}
	}
	return options, nil
}

func startOfDay(t time.Time) time.Time {
	year, month, day := t.In(localTime).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, localTime)
}

func insideTerminal(area []model.GeoPoint, terminal Terminal) bool {
	return terminal.Point != nil && terminal.Point.Valid() && model.PointInTransferArea(area, *terminal.Point)
}

func (q legSearch) connection(ctx context.Context, a, b Leg, maximum time.Duration) (Connection, bool, error) {
	wait := b.Departs.Sub(a.Arrives)
	if a.To.City != b.From.City || wait < 0 || (maximum != 0 && wait > maximum) {
		return Connection{}, false, nil
	}
	schedule, err := q.connector.Connect(ctx, a, b)
	if err != nil {
		return Connection{}, false, err
	}
	schedule.WaitMinutes = int(wait / time.Minute)
	if schedule.TravelMinutes < 0 || schedule.BufferMinutes < 0 || schedule.FareFen < 0 ||
		schedule.WaitMinutes < schedule.TravelMinutes+schedule.BufferMinutes {
		return Connection{}, false, nil
	}
	return schedule, true, nil
}

func (q legSearch) touring(ctx context.Context, resolved route, result *Result) error {
	var paths []Option
	for i, day := range resolved.days {
		from, to := resolved.stops[i], resolved.stops[i+1]
		legs, err := q.quotes(ctx, from, to, day)
		if err != nil {
			return err
		}
		if len(legs) == 0 {
			result.MissingSegments = append(result.MissingSegments, from.Name+" 至 "+to.Name)
		}
		next := make([]Option, 0, len(legs))
		for _, leg := range legs {
			if i == 0 {
				next = append(next, combine("tour", nil, leg, Connection{}))
				continue
			}
			var best Option
			for _, path := range paths {
				previous := path.Legs[len(path.Legs)-1]
				conn, ok, err := q.connection(ctx, previous, leg, 0)
				if err != nil {
					return err
				}
				if !ok {
					continue
				}
				candidate := combine("tour", path.Legs, leg, conn)
				candidate.Connections = append(slices.Clone(path.Connections), conn)
				candidate.FareFen = path.FareFen + leg.FareFen + conn.FareFen
				if len(best.Legs) == 0 || q.compare(candidate, best) < 0 {
					best = candidate
				}
			}
			if len(best.Legs) > 0 {
				next = append(next, best)
			}
		}
		paths = next
	}
	result.Tour = q.limitByKind(paths, 10)
	return nil
}

func combine(kind string, previous []Leg, last Leg, conn Connection) Option {
	legs := append(slices.Clone(previous), last)
	option := Option{Kind: kind, Legs: legs}
	for _, leg := range legs {
		option.FareFen += leg.FareFen
	}
	if len(previous) != 0 {
		option.Connections = []Connection{conn}
		option.FareFen += conn.FareFen
	}
	option.ElapsedMinutes = int(last.Arrives.Sub(legs[0].Departs) / time.Minute)
	return option
}

func (q legSearch) compare(a, b Option) int {
	byPrice := a.FareFen - b.FareFen
	byTime := a.ElapsedMinutes - b.ElapsedMinutes
	if q.order == "value" {
		cost := byPrice*60 + byTime*q.hourValue*100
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
	return byTime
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
