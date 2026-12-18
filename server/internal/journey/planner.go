package journey

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

const (
	maxTransferWait   = 6 * time.Hour
	maxPathExpansions = 100000
	maxQuotesPerPair  = 512
	firstHubs         = 6
	expandedHubs      = 12
	maxPerCategory    = 512
	SearchTimeout     = 50 * time.Second
)

type Planner struct {
	logger    *slog.Logger
	pages     snapshots
	provider  Provider
	connector Connector
	now       func() time.Time
}

func NewPlanner(provider Provider, connector Connector) *Planner {
	return &Planner{provider: provider, connector: connector, now: time.Now}
}

// WithLogger is called once during router setup.
func (p *Planner) WithLogger(logger *slog.Logger) *Planner { p.logger = logger; return p }

type legSearch struct {
	provider         Provider
	connector        Connector
	cache            map[string][]Leg
	stats            *SearchStats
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
	s := &sourceState{origin: req.Origin, destination: req.Destination, seats: req.Seats, windows: req.LegWindows, preferredSeats: req.PreferredSeats, codes: map[string]string{}, transport: req.Transport}
	ctx = context.WithValue(withCallBudget(ctx), sourceKey{}, s)
	var rejected Check
	q := legSearch{
		stats: &s.stats, check: &rejected, request: req, earliest: req.Earliest, latest: req.Latest,
		hourValue: req.HourValue, provider: p.provider, connector: p.connector,
		cache: make(map[string][]Leg), order: req.Order,
	}
	result := Result{Simulated: p.provider.Simulated(), QueriedAt: p.now().UTC()}
	rail, _ := p.provider.(*MCPProvider)
	if rail != nil && req.Transport != Flight {
		s.railToday = startOfDay(result.QueriedAt.In(localTime))
	}
	if req.Mode == ModeTour {
		err = q.touring(ctx, resolved, &result)
		if !s.railToday.IsZero() {
			result.RailNotices = rail.railNotices(ctx, req, resolved, s)
		}
		result.Stats = s.stats
		result.AvailableSeats = s.seatAvailability()
		result.Options = result.Tour
		result.Check.Valid = len(result.Tour) > 0
		result.Warnings = s.warnings
		return result, err
	}

	first, last, day := resolved.stops[0], resolved.stops[1], resolved.days[0]
	days := []time.Time{day}
	if req.fixedRides() == 0 && req.Latest != "" && (req.Earliest == "" || req.Earliest[:10] < day.Format(time.DateOnly)) && strings.HasPrefix(req.Latest, day.Format(time.DateOnly)) {
		days = append(days, day.AddDate(0, 0, -1))
	}
	if req.Transport == Rail && !s.railToday.IsZero() && days[len(days)-1].After(s.railToday.AddDate(0, 0, railAdvanceDays)) {
		result.RailNotices = rail.railNotices(ctx, req, resolved, s)
		result.Stats = s.stats
		return result, nil
	}
	for _, searchDay := range days {
		if req.fixedRides() < 2 {
			legs, err := q.quotes(ctx, first, last, searchDay)
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
				s.stats.Limited = true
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
		}

		if ctx.Err() != nil {
			break
		}
		if req.Mode == ModeTransfer {
			part := resolved
			part.days = []time.Time{searchDay}
			err = q.transfers(ctx, part, &result)
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
				s.stats.Limited = true
				err = nil
				break
			}
			if err != nil {
				return result, err
			}
		}
	}
	if q.attempts >= maxPathExpansions || ctx.Err() != nil {
		s.stats.Limited = true
	}
	if !s.railToday.IsZero() {
		result.RailNotices = rail.railNotices(ctx, req, resolved, s)
	}
	result.Direct = q.limitByKind(result.Direct, maxPerCategory)
	result.Transfers = q.limitByKind(result.Transfers, maxPerCategory)
	if s.stats.Limited {
		s.warn("已达搜索上限或超时，仅显示已核实的部分方案")
	}
	s.stats.Unavailable = max(0, s.stats.RailRows+s.stats.FlightRows-s.stats.Unique-s.stats.Filtered-s.stats.Duplicates)
	result.Stats = s.stats
	result.AvailableSeats = s.seatAvailability()
	pool := append(slices.Clone(result.Direct), result.Transfers...)
	if req.Via != "" || len(resolved.area) != 0 {
		pool = result.Transfers
	}
	slices.SortStableFunc(pool, q.compare)
	// Soft preferences reorder recommendations without filtering the category pages.
	if req.PreferredVia != "" || req.PreferAirRail || len(req.PreferredSeats) > 0 {
		slices.SortStableFunc(pool, func(a, b Option) int { return req.preferenceScore(b) - req.preferenceScore(a) })
	}
	result.Options = slices.Clone(pool[:min(10, len(pool))])
	markPareto(result.Options)
	result.Check.Valid = len(result.Options) > 0
	if !result.Check.Valid {
		if s.stats.WaitFiltered > 0 && req.ExtendedStay {
			rejected.reject(Issue{Code: "stay_window", Message: "请核对停留时长和下一程出发时间"})
		}
		result.Check = rejected
		if len(result.Check.Issues) == 0 {
			result.Check.reject(Issue{Code: "no_offer", Message: "未查到满足全部条件的班次"})
		}
	}
	result.Warnings = s.warnings
	if p.logger != nil {
		rows := make([]int, 0, len(result.Stats.PairRows))
		for _, n := range result.Stats.PairRows {
			rows = append(rows, n)
		}
		slices.Sort(rows)
		stats := result.Stats
		stats.PairRows = nil
		p.logger.InfoContext(ctx, "journey_search", "effective", constraintSummary(req), "pair_row_counts", rows, "stats", stats, "expanded", result.Replanned, "direct", len(result.Direct), "transfers", len(result.Transfers))
	}
	return result, err
}

func (r Request) preferenceScore(o Option) int {
	score := 0
	if r.PreferAirRail && o.Category() == "air_rail" {
		score++
	}
	for _, leg := range o.Legs {
		if r.PreferredVia != "" && leg.To.City == r.PreferredVia {
			score++
		}
	}
	if len(r.PreferredSeats) > 0 && slices.ContainsFunc(o.Legs, func(l Leg) bool { return seatAllowed(r.PreferredSeats, l.Seat) }) {
		score++
	}
	return score
}

type segmentKey struct {
	mode               Transport
	number, from, to   string
	departure, arrival int64
}

func identity(l Leg) segmentKey {
	return segmentKey{l.Mode, strings.ToUpper(strings.TrimSpace(l.ID)), l.From.ID, l.To.ID, l.Departs.Unix(), l.Arrives.Unix()}
}
func pairKey(in QuoteQuery) string {
	return in.Origin.ID + ":" + in.Destination.ID + ":" + in.Date.Format(time.DateOnly)
}

// Apply seat and time constraints before choosing the cheapest matching quote.
func (q legSearch) normalize(in QuoteQuery, legs []Leg) []Leg {
	unique := make(map[segmentKey]int)
	valid := make([]Leg, 0, len(legs))
	w := windowForPair(q.request.LegWindows, q.request.Origin, q.request.Destination, in)
	for _, leg := range legs {
		if !usable(leg) || leg.From.City != in.Origin.ID || leg.To.City != in.Destination.ID || !startOfDay(leg.Departs).Equal(in.Date) {
			continue
		}
		timeOK := w.matchesTime(leg) && q.request.inWindow(leg)
		if !timeOK || !seatAllowed(w.Seats, leg.Seat) || !seatAllowed(q.request.Seats, leg.Seat) {
			q.stats.Filtered++
			if !timeOK {
				q.stats.TimeFiltered++
			} else {
				q.stats.SeatFiltered++
			}
			q.check.reject(Issue{Code: "leg_window", Message: "班次不符合分程时间、跨夜或席别要求"})
			continue
		}
		if q.request.Transport != "" && q.request.Transport != leg.Mode || q.request.BudgetFen > 0 && leg.FareFen > q.request.BudgetFen {
			q.stats.Filtered++
			q.check.reject(Issue{Code: "outside_constraints", Message: "班次不符合时间、预算、席别或交通方式要求"})
			continue
		}
		key := identity(leg)
		if i, ok := unique[key]; ok {
			q.stats.Duplicates++
			if leg.FareFen < valid[i].FareFen {
				valid[i] = leg
			}
			continue
		}
		unique[key] = len(valid)
		valid = append(valid, leg)
	}
	q.stats.Unique += len(valid)
	slices.SortStableFunc(valid, func(a, b Leg) int { return a.Departs.Compare(b.Departs) })
	if len(valid) > maxQuotesPerPair {
		q.stats.Limited = true
		return sampleDepartures(valid)
	}
	return valid
}

// Preserve both modes and their first and last departures even on dense routes.
func sampleDepartures(sorted []Leg) []Leg {
	byMode := map[Transport][]Leg{}
	for _, leg := range sorted {
		byMode[leg.Mode] = append(byMode[leg.Mode], leg)
	}
	rail, air := byMode[Rail], byMode[Flight]
	railLimit := min(len(rail), max(maxQuotesPerPair/2, maxQuotesPerPair-len(air)))
	sampled := make([]Leg, 0, maxQuotesPerPair)
	take := func(items []Leg, n int) {
		if len(items) <= n {
			sampled = append(sampled, items...)
			return
		}
		for i := range n {
			sampled = append(sampled, items[i*(len(items)-1)/(n-1)])
		}
	}
	take(rail, railLimit)
	take(air, maxQuotesPerPair-railLimit)
	slices.SortStableFunc(sampled, func(a, b Leg) int { return a.Departs.Compare(b.Departs) })
	return sampled
}
func (q legSearch) quotes(ctx context.Context, from, to City, day time.Time) ([]Leg, error) {
	in := QuoteQuery{Origin: from, Destination: to, Date: day}
	key := pairKey(in)
	if cached, ok := q.cache[key]; ok {
		return cached, nil
	}
	legs, err := q.provider.Search(ctx, in)
	if err != nil && ctx.Err() == nil && !errors.Is(err, context.DeadlineExceeded) {
		return nil, fmt.Errorf("未能查询 %s 至 %s 的班次: %w", from.Name, to.Name, err)
	}
	q.cache[key] = q.normalize(in, legs)
	return q.cache[key], err
}

// Fetch independent pairs in waves. Only the coordinator writes the cache,
// updates diagnostics and performs connection checks in deterministic hub order.
func (q legSearch) prefetch(ctx context.Context, pairs []QuoteQuery) error {
	for len(pairs) > 0 && ctx.Err() == nil {
		batch := pairs[:min(parallelCalls, len(pairs))]
		pairs = pairs[len(batch):]
		var wg sync.WaitGroup
		var quotes [parallelCalls][]Leg
		var errs [parallelCalls]error
		for i, in := range batch {
			if _, ok := q.cache[pairKey(in)]; ok {
				continue
			}
			wg.Go(func() { quotes[i], errs[i] = q.provider.Search(ctx, in) })
		}
		wg.Wait()
		for i, in := range batch {
			key := pairKey(in)
			if _, ok := q.cache[key]; ok {
				continue
			}
			if err := errs[i]; err != nil && ctx.Err() == nil && !errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			if errs[i] != nil {
				q.stats.Limited = true
			}
			q.cache[key] = q.normalize(in, quotes[i])
		}
	}
	return ctx.Err()
}

func (q *legSearch) transfers(ctx context.Context, resolved route, result *Result) error {
	first, last := resolved.stops[0], resolved.stops[1]
	hubs := shortlist(first, last, resolved)
	if city, ok := findCity(q.request.PreferredVia); ok && (len(resolved.area) == 0 || model.PointInTransferArea(resolved.area, city.point())) {
		hubs = slices.DeleteFunc(hubs, func(c City) bool { return c.ID == city.ID })
		hubs = append([]City{city}, hubs...)
	}
	if len(hubs) == 0 && resolved.via.ID != "" {
		if state, ok := ctx.Value(sourceKey{}).(*sourceState); ok {
			state.warn("指定中转城市" + resolved.via.Name + "不在选区内")
		}
	}
	if q.request.Transport == Flight {
		hubs = slices.DeleteFunc(hubs, func(c City) bool { return c.iata == "" })
	}
	if supplied, ok := q.provider.(interface{ Hubs() []City }); ok && len(hubs) > 0 && resolved.via.ID == "" {
		hubs = supplied.Hubs()
	}
	n := min(firstHubs, len(hubs))
	if err := q.searchPaths(ctx, resolved, result, hubs[:n]); err != nil {
		return err
	}
	if resolved.via.ID == "" && len(result.Transfers) < 10 && len(hubs) > n && !q.stats.Limited && ctx.Err() == nil && q.attempts < maxPathExpansions && (q.stats.Calls > 0 || q.stats.Failures == 0) {
		result.Replanned = true
		return q.searchPaths(ctx, resolved, result, hubs[n:min(expandedHubs, len(hubs))])
	}
	return nil
}

// A bounded path search shares leg quotes across direct, one- and two-change options.
func (q *legSearch) searchPaths(ctx context.Context, resolved route, result *Result, hubs []City) error {
	first, last := resolved.stops[0], resolved.stops[1]
	day := resolved.days[0]
	req := q.request
	req.Dates = []string{day.Format(time.DateOnly)}
	var outbound []QuoteQuery
	for _, via := range hubs {
		if via.ID != first.ID && via.ID != last.ID && (len(resolved.area) == 0 || model.PointInTransferArea(resolved.area, via.point())) && (req.Via == "" || via.ID == req.Via) {
			outbound = append(outbound, QuoteQuery{first, via, day})
		}
	}
	if err := q.prefetch(ctx, outbound); err != nil {
		return err
	}
	if req.fixedRides() != 3 {
		// Prioritize same-day onward travel, then reachable overnight departures.
		var onward, overnight []QuoteQuery
		seen := map[string]bool{}
		for _, in := range outbound {
			for _, leg := range q.cache[pairKey(in)] {
				end := startOfDay(leg.Arrives.Add(time.Duration(req.waitLimit()) * time.Minute))
				for d := startOfDay(leg.Arrives); !d.After(end); d = d.AddDate(0, 0, 1) {
					next := QuoteQuery{in.Destination, last, d}
					key := pairKey(next)
					if seen[key] || req.Latest != "" && d.Format(time.DateOnly) > req.Latest[:10] {
						continue
					}
					seen[key] = true
					if d.Equal(day) {
						onward = append(onward, next)
					} else {
						overnight = append(overnight, next)
					}
				}
			}
		}
		if err := q.prefetch(ctx, append(onward, overnight...)); err != nil {
			return err
		}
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
	}
	if req.fixedRides() == 2 || req.transferLimit() < 2 || len(hubs) == 0 {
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
		for _, b := range others[:min(firstHubs, len(others))] {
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
	if len(prev) > 0 {
		earliest := prev[len(prev)-1].Arrives.Add(time.Duration(r.MinWait) * time.Minute)
		i, _ := slices.BinarySearchFunc(legs, earliest, func(l Leg, t time.Time) int { return l.Departs.Compare(t) })
		q.stats.WaitFiltered += i
		legs = legs[i:]
	}
	for index, leg := range legs {
		if q.attempts >= maxPathExpansions || ctx.Err() != nil {
			return ctx.Err()
		}
		if len(prev) > 0 {
			wait := leg.Departs.Sub(prev[len(prev)-1].Arrives)
			if wait < time.Duration(r.MinWait)*time.Minute {
				continue
			}
			if wait > time.Duration(r.waitLimit())*time.Minute {
				q.stats.WaitFiltered += len(legs) - index
				break
			}
		}
		q.attempts++
		if r.BudgetFen > 0 {
			fare := leg.FareFen
			for _, l := range prev {
				fare += l.FareFen
			}
			if fare > r.BudgetFen {
				continue
			}
		}
		chain := append(prev, leg)
		if len(path) > 2 && len(prev) > 0 {
			a := prev[len(prev)-1]
			c, e := q.connector.Connect(ctx, a, leg)
			if e != nil || c.TravelMinutes < 0 || leg.Departs.Sub(a.Arrives) < time.Duration(c.BufferMinutes+c.TravelMinutes)*time.Minute {
				continue
			}
		}
		if len(path) == 2 {
			q.accept(ctx, r, area, chain, out)
			continue
		}
		end := startOfDay(leg.Arrives.Add(time.Duration(r.waitLimit()) * time.Minute))
		for next := startOfDay(leg.Arrives); !next.After(end); next = next.AddDate(0, 0, 1) {
			if r.Latest != "" && next.Format(time.DateOnly) > r.Latest[:10] {
				break
			}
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
	o.Legs = slices.Clone(legs)
	// Upgrade a quoted seat only if the complete itinerary still fits its budget.
	for i, l := range o.Legs {
		if l.preferred == nil {
			continue
		}
		delta := l.preferred.fareFen - l.FareFen
		if r.BudgetFen > 0 && o.FareFen+delta > r.BudgetFen {
			continue
		}
		o.Legs[i].Seat, o.Legs[i].FareFen = l.preferred.seat, l.preferred.fareFen
		o.FareFen += delta
		o.CostFen += delta
		if o.Legs[i].BaseFareFen != nil {
			base := *l.BaseFareFen + delta
			o.Legs[i].BaseFareFen = &base
		}
	}
	*out = append(*out, o)
	if len(*out) >= 4*maxPerCategory {
		*out = q.limitByKind(*out, maxPerCategory)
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
		kind := option.Category()
		if counts[kind] < limit {
			kept = append(kept, option)
			counts[kind]++
		} else if q.stats != nil {
			q.stats.Limited = true
		}
	}
	return kept
}
