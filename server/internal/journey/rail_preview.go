package journey

import (
	"context"
	"slices"
	"strings"
	"time"
)

const railAdvanceDays = 14

type RailReference struct {
	Train        string   `json:"train"`
	From         string   `json:"from"`
	To           string   `json:"to"`
	Departs      string   `json:"departs"`
	Arrives      string   `json:"arrives"`
	ArrivalDays  int      `json:"arrival_days,omitempty"`
	ObservedOn   []string `json:"observed_on"`
	TargetListed bool     `json:"target_listed,omitempty"`
}

type RailNotice struct {
	Origin         string          `json:"origin"`
	Destination    string          `json:"destination"`
	TravelDate     string          `json:"travel_date"`
	ExpectedSaleOn string          `json:"expected_sale_on"`
	References     []RailReference `json:"references,omitempty"`
}

// Prefer the same weekday, then a nearby date of the same working-day class.
// The edge of the window can still be awaiting a station's sales time.
func railSampleDates(today, target time.Time) []time.Time {
	var days []time.Time
	weekend := func(t time.Time) bool { return t.Weekday() == time.Saturday || t.Weekday() == time.Sunday }
	for _, sameWeekday := range []bool{true, false} {
		for n := railAdvanceDays - 1; n > 0 && len(days) < 3; n-- {
			d := today.AddDate(0, 0, n)
			if (d.Weekday() == target.Weekday()) == sameWeekday && weekend(d) == weekend(target) {
				days = append(days, d)
			}
		}
	}
	return days
}

func (p *MCPProvider) railNotices(ctx context.Context, r Request, resolved route, state *sourceState) []RailNotice {
	var notices []RailNotice
	for i, day := range resolved.days {
		if !day.After(state.railToday.AddDate(0, 0, railAdvanceDays)) {
			continue
		}
		a, b := resolved.stops[i], resolved.stops[i+1]
		n := RailNotice{Origin: a.ID, Destination: b.ID, TravelDate: day.Format(time.DateOnly), ExpectedSaleOn: day.AddDate(0, 0, -railAdvanceDays).Format(time.DateOnly)}
		// Direct reference times cannot demonstrate a required connecting itinerary.
		if r.Via == "" && len(resolved.area) == 0 && r.fixedRides() < 2 && ctx.Err() == nil {
			n.References = p.railReferences(ctx, r, QuoteQuery{Origin: a, Destination: b, Date: day}, state)
		}
		notices = append(notices, n)
	}
	return notices
}

func (p *MCPProvider) railReferences(ctx context.Context, r Request, target QuoteQuery, state *sourceState) []RailReference {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	type sampleKey struct {
		train, from, to, dep, arr string
		arrivalDays               int
	}
	found := make(map[sampleKey]RailReference)
	for _, day := range railSampleDates(state.railToday, target.Date) {
		q := target
		q.Date = day
		rows, err := p.railRows(ctx, q, state)
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			continue
		}
		for _, row := range rows {
			if row.Train == "" || row.From == "" || row.To == "" || row.FromCode == "" || row.ToCode == "" {
				continue
			}
			leg, ok := row.schedule(target)
			if !ok || !referenceMatches(r, leg) || !referenceSeats(r, row) {
				continue
			}
			arrivalDays := int(startOfDay(leg.Arrives).Sub(target.Date) / (24 * time.Hour))
			key := sampleKey{row.Train, row.FromCode, row.ToCode, row.Start, row.End, arrivalDays}
			entry, exists := found[key]
			if !exists {
				entry = RailReference{Train: row.Train, From: row.From, To: row.To, Departs: row.Start, Arrives: row.End, ArrivalDays: arrivalDays}
			}
			stamp := day.Format(time.DateOnly)
			if !slices.Contains(entry.ObservedOn, stamp) {
				entry.ObservedOn = append(entry.ObservedOn, stamp)
			}
			found[key] = entry
		}
	}
	var result []RailReference
	for _, entry := range found {
		result = append(result, entry)
	}
	slices.SortFunc(result, func(a, b RailReference) int {
		if len(a.ObservedOn) != len(b.ObservedOn) {
			return len(b.ObservedOn) - len(a.ObservedOn)
		}
		return strings.Compare(a.Departs+a.Train+a.From+a.To+a.Arrives, b.Departs+b.Train+b.From+b.To+b.Arrives)
	})
	result = result[:min(6, len(result))]
	if p.tools["get-train-route-stations"] != nil {
		for i := range min(2, len(result)) {
			result[i].TargetListed = p.targetListsReference(ctx, target.Date, result[i])
		}
	}
	return result
}

func referenceMatches(r Request, leg Leg) bool {
	return leg.Departs.Format(wallTimeLayout) >= r.Earliest &&
		(r.Latest == "" || leg.Arrives.Format(wallTimeLayout) <= r.Latest) &&
		(len(r.LegWindows) == 0 || r.LegWindows[0].matchesTime(leg))
}

func referenceSeats(r Request, row railQuote) bool {
	var rideSeats []string
	if len(r.LegWindows) == 1 {
		rideSeats = r.LegWindows[0].Seats
	}
	if len(r.Seats)+len(rideSeats) == 0 {
		return true
	}
	for _, price := range row.Prices {
		if seatAllowed(r.Seats, price.SeatName) && seatAllowed(rideSeats, price.SeatName) {
			return true
		}
	}
	return false
}

func (p *MCPProvider) targetListsReference(ctx context.Context, day time.Time, ref RailReference) bool {
	if ref.ArrivalDays != 0 || ctx.Err() != nil {
		return false
	}
	var stops []struct {
		Name  string `json:"station_name"`
		Train string `json:"station_train_code"`
		Start string `json:"start_time"`
		End   string `json:"arrive_time"`
		Day   string `json:"arrive_day_str"`
	}
	if err := p.call(ctx, "get-train-route-stations", map[string]any{"trainCode": ref.Train, "departDate": day.Format(time.DateOnly), "format": "json"}, &stops); err != nil {
		return false
	}
	fromDay := ""
	for _, stop := range stops {
		if stop.Train != ref.Train {
			continue
		}
		if stop.Name == ref.To && stop.End == ref.Arrives && fromDay != "" && stop.Day == fromDay {
			return true
		}
		if stop.Name == ref.From && stop.Start == ref.Departs {
			fromDay = stop.Day
		}
	}
	return false
}
