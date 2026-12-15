package journey

import (
	"errors"
	"slices"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

// RoutePolicy is created by the handler. The model cannot change the segment or its travel window.
type RoutePolicy struct {
	stay        *stopoverHint
	Locked      []string `json:"locked_fields"`
	DepartAfter string   `json:"depart_after,omitempty"`
	ArriveBy    string   `json:"arrive_by,omitempty"`
}

func earlierLimit(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return min(a, b)
}

func NewRoutePolicy(segment Segment, p SegmentPrefs, respect bool) *RoutePolicy {
	policy := &RoutePolicy{DepartAfter: segment.DepartAfter, ArriveBy: segment.ArriveBy}
	if !respect {
		return policy
	}
	policy.Locked = slices.Clone(p.ExplicitFields)
	// Older journeys predate touch tracking. Preserve stored non-default constraints.
	if p.ExplicitFields == nil {
		for field, set := range map[string]bool{
			"date": p.Date != "", "transport": p.Transport != "", "order": p.Order != "" && p.Order != "value",
			"transfer": p.Transfer, "via": p.Via != "" || p.PreferredVia != "", "area": len(p.Area)+len(p.Boundaries) > 0,
			"extended_stay": p.ExtendedStay, "leg_windows": len(p.LegWindows) > 0,
			"max_transfers": p.MaxTransfers > 1, "min_wait": p.MinWait > 0, "max_wait": p.MaxWait > 0,
			"budget_fen": p.BudgetFen > 0, "seats": len(p.Seats)+len(p.PreferredSeats) > 0,
			"luggage": p.Luggage, "prefer_direct": p.PreferDirect, "avoid_early": p.AvoidEarly,
			"earliest": p.Earliest != "", "latest": p.Latest != "", "prefer_air_rail": p.PreferAirRail,
		} {
			if set {
				policy.Locked = append(policy.Locked, field)
			}
		}
		slices.Sort(policy.Locked)
	}
	return policy
}

func (p *RoutePolicy) merge(r, x Request, clear []string) (Request, error) {
	if err := p.enforceStay(r, &x); err != nil {
		return r, err
	}
	free := func(field string) bool { return !p.locked(field) }
	reset := func(field string) bool { return slices.Contains(clear, field) }
	if free("date") && len(x.Dates) > 0 && x.Dates[0] != "" {
		if len(r.Dates) > 0 && r.Dates[0] != x.Dates[0] {
			// Discard only obsolete form windows, then reapply the immutable segment below.
			if free("earliest") && len(r.Earliest) >= 10 && x.Dates[0] < r.Earliest[:10] {
				r.Earliest = ""
			}
			if free("latest") && len(r.Latest) >= 10 && x.Dates[0] > r.Latest[:10] {
				r.Latest = ""
			}
		}
		r.Dates = []string{x.Dates[0]}
	}
	if free("order") && x.Order != "" {
		r.Order = x.Order
	}
	if free("hour_value") && (x.HourValue != 0 || reset("hour_value")) {
		r.HourValue = x.HourValue
	}
	if free("budget_fen") && (x.BudgetFen != 0 || reset("budget_fen")) {
		r.BudgetFen = x.BudgetFen
	}
	if free("transport") && (x.Transport != "" || reset("transport") || x.PreferAirRail) {
		if free("seats") && r.Transport != "" && r.Transport != x.Transport && len(r.Seats) > 0 {
			// An old rail-only seat must not remove every flight from a mixed search.
			r.PreferredSeats, r.Seats = r.Seats, nil
		}
		r.Transport = x.Transport
	}
	if free("seats") && (len(x.Seats)+len(x.PreferredSeats) > 0 || reset("seats")) {
		r.Seats = x.Seats
		r.PreferredSeats = x.PreferredSeats
	}
	if free("luggage") && (x.Luggage || reset("luggage")) {
		r.Luggage = x.Luggage
	}
	if free("prefer_direct") && (x.PreferDirect || reset("prefer_direct")) {
		r.PreferDirect = x.PreferDirect
	}
	if free("avoid_early") && (x.AvoidEarly || reset("avoid_early")) {
		r.AvoidEarly = x.AvoidEarly
	}
	if free("earliest") && (x.Earliest != "" || reset("earliest")) {
		r.Earliest = x.Earliest
	}
	if free("latest") && (x.Latest != "" || reset("latest")) {
		r.Latest = x.Latest
	}
	for _, v := range []string{r.Earliest, r.Latest} {
		if v != "" {
			if _, err := time.Parse(wallTimeLayout, v); err != nil {
				return r, errors.New("请核对出发或抵达时间")
			}
		}
	}
	r.Earliest = max(p.DepartAfter, r.Earliest)
	r.Latest = earlierLimit(p.ArriveBy, r.Latest)
	wantsTransfer := x.ExtendedStay || len(x.LegWindows) > 1 || x.Mode == ModeTransfer || x.Via != "" || x.PreferredVia != "" || x.PreferAirRail || len(x.Boundaries) > 0 || x.MaxTransfers > 0 || x.MinWait > 0 || x.MaxWait > 0
	if free("transfer") {
		switch {
		case x.Mode == ModeDirect:
			if (free("via") || r.Via == "" && r.PreferredVia == "") && (free("area") || len(r.Area)+len(r.Boundaries) == 0) {
				r.Mode = ModeDirect
			}
		case wantsTransfer:
			r.Mode = ModeTransfer
		}
	}
	if free("leg_windows") && (len(x.LegWindows) > 0 || reset("leg_windows")) {
		r.LegWindows = x.LegWindows
	}
	if r.Mode == ModeDirect {
		if len(r.LegWindows) > 1 {
			if !free("leg_windows") || len(x.LegWindows) > 1 {
				return r, errors.New("分程条件需要允许中转")
			}
			r.LegWindows = nil
		}
		r.ExtendedStay = false
		r.Via, r.PreferredVia = "", ""
		r.Area, r.Boundaries = nil, nil
		r.MinWait, r.MaxWait, r.MaxTransfers = 0, 0, 0
		r.PreferAirRail = false
	} else {
		if free("extended_stay") && (x.ExtendedStay || reset("extended_stay")) {
			r.ExtendedStay = x.ExtendedStay
			if !r.ExtendedStay && r.MaxWait > 360 && free("max_wait") {
				r.MaxWait = 0
			}
			if !r.ExtendedStay && r.MinWait > 360 && free("min_wait") {
				r.MinWait = 0
			}
		}
		if free("via") && (x.Via != "" || x.PreferredVia != "" || reset("via")) {
			r.Via, r.PreferredVia = x.Via, x.PreferredVia
		}
		if free("area") && (len(x.Boundaries) > 0 || reset("area")) {
			r.Area = nil
			r.Boundaries = x.Boundaries
		}
		if free("max_transfers") && (x.MaxTransfers != 0 || reset("max_transfers")) {
			r.MaxTransfers = x.MaxTransfers
		}
		if free("min_wait") && (x.MinWait != 0 || reset("min_wait")) {
			r.MinWait = x.MinWait
		}
		if free("max_wait") && (x.MaxWait != 0 || reset("max_wait")) {
			r.MaxWait = x.MaxWait
		}
		if free("prefer_air_rail") && (x.PreferAirRail || reset("prefer_air_rail")) {
			r.PreferAirRail = x.PreferAirRail
		}
		if r.ExtendedStay {
			r.MaxTransfers = 1
			if x.MinWait > 0 && x.MaxWait > 0 && x.MinWait > x.MaxWait {
				return r, errors.New("最短停留不能超过最长停留")
			}
			if r.MinWait > r.waitLimit() {
				return r, errors.New("停留时长与换乘限制冲突，请调整停留时长")
			}
		} else if len(r.LegWindows) >= 2 && free("max_transfers") {
			r.MaxTransfers = len(r.LegWindows) - 1
		}
		if r.MinWait > r.waitLimit() {
			if x.MinWait > 0 && x.MaxWait == 0 && free("max_wait") {
				r.MaxWait = 0
			}
			if x.MaxWait > 0 && x.MinWait == 0 && free("min_wait") {
				r.MinWait = 0
			}
		}
		if r.Transport != "" {
			r.PreferAirRail = false
		}
	}
	resolved, err := validate(r, false)
	if err != nil {
		return r, err
	}
	if len(resolved.area) > 0 && r.Via != "" && !model.PointInTransferArea(resolved.area, resolved.via.point()) {
		// A newly required city supersedes an old, unlocked search area.
		if x.Via == r.Via && free("area") && len(x.Boundaries) == 0 {
			r.Area, r.Boundaries = nil, nil
		} else {
			return r, errors.New("指定中转城市不在选区内，请调整中转条件")
		}
	}
	if r.Earliest != "" && r.Dates[0] < r.Earliest[:10] || r.Latest != "" && r.Dates[0] > r.Latest[:10] {
		return r, errors.New("查询日期超出当前交通段的到离时间，请调整日期")
	}
	return r, nil
}
