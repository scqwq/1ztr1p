package journey

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

type Issue struct {
	Code             string `json:"code"`
	Message          string `json:"message"`
	Leg              int    `json:"leg,omitempty"`
	RequiredMinutes  int    `json:"required_minutes,omitempty"`
	AvailableMinutes int    `json:"available_minutes,omitempty"`
	Date             string `json:"date,omitempty"`
}
type Check struct {
	Valid    bool     `json:"valid"`
	Issues   []Issue  `json:"issues,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

func (c *Check) reject(issue Issue) {
	c.Valid = false
	for _, prev := range c.Issues {
		if prev.Code == issue.Code && prev.Date == issue.Date {
			return
		}
	}
	if len(c.Issues) < 12 {
		c.Issues = append(c.Issues, issue)
	}
}
func (c *Check) warn(msg string) {
	if !slices.Contains(c.Warnings, msg) {
		c.Warnings = append(c.Warnings, msg)
	}
}
func (p Preferences) Validate() error {
	if err := p.validateWindows(); err != nil {
		return err
	}
	if p.ExtendedStay && p.MaxWait > maxStayMinutes {
		return errors.New("长时间停留最多 24 小时，更长请设为旅行城市")
	}
	if !p.ExtendedStay && (p.MaxWait > 360 || p.MinWait > 360) {
		return errors.New("普通中转最多 6 小时，更长请启用长时间停留并指定城市")
	}
	if p.MinWait > p.waitLimit() {
		return errors.New("最短停留不能超过最长停留")
	}
	if p.BudgetFen < 0 || p.BudgetFen > 100000000 || p.MaxTransfers < 0 || p.MaxTransfers > 2 || p.MinWait < 0 || p.MaxWait < 0 || len(p.Seats) > 16 || len(p.PreferredSeats) > 16 {
		return errors.New("请检查票价、席别及中转次数（最多两次）")
	}
	for _, s := range slices.Concat(p.Seats, p.PreferredSeats) {
		if strings.TrimSpace(s) == "" || len(s) > 80 {
			return errors.New("席别无效")
		}
	}
	return nil
}
func (p Preferences) waitLimit() int {
	if p.MaxWait > 0 {
		return p.MaxWait
	}
	if p.ExtendedStay {
		return maxStayMinutes
	}
	return int(maxTransferWait / time.Minute)
}
func seatAllowed(seats []string, seat string) bool {
	if len(seats) == 0 {
		return true
	}
	for _, s := range seats {
		if strings.EqualFold(strings.TrimSpace(s), strings.TrimSpace(seat)) || strings.TrimSpace(s) == "卧铺" && isBerth(seat) {
			return true
		}
	}
	return false
}
func (r Request) transferLimit() int {
	if r.Mode != ModeTransfer {
		return 0
	}
	return max(1, r.MaxTransfers)
}
func (r Request) allows(l Leg) bool {
	return (r.Transport == "" || r.Transport == l.Mode) && seatAllowed(r.Seats, l.Seat) && r.inWindow(l)
}
func (r Request) inWindow(l Leg) bool {
	return (r.Earliest == "" || l.Departs.In(localTime).Format(wallTimeLayout) >= r.Earliest) &&
		(r.Latest == "" || l.Arrives.In(localTime).Format(wallTimeLayout) <= r.Latest)
}
func usable(l Leg) bool {
	return strings.TrimSpace(l.ID) != "" && l.From.ID != "" && l.To.ID != "" && l.From.City != "" && l.To.City != "" &&
		l.From.City != l.To.City && !l.Departs.IsZero() && l.Arrives.After(l.Departs) && l.Arrives.Sub(l.Departs) <= 7*24*time.Hour &&
		l.FareFen > 0 && l.FareFen <= 100000000 && (l.Mode == Rail || l.Mode == Flight)
}

// CheckOption rebuilds totals and connections from the legs. Callers supply available
// quotes only. A Visit ends a segment and starts a separate validation window.
func (p *Planner) CheckOption(ctx context.Context, req Request, legs []Leg) (Option, Check) {
	resolved, err := validate(req, false)
	if err != nil {
		return Option{}, Check{Issues: []Issue{{Code: "invalid_request", Message: err.Error()}}}
	}
	if req.fixedRides() == 0 && len(legs) > 0 && req.Latest != "" && strings.HasPrefix(req.Latest, req.Dates[0]) {
		prior := resolved.days[0].AddDate(0, 0, -1).Format(time.DateOnly)
		if legs[0].Departs.In(localTime).Format(time.DateOnly) == prior {
			req.Dates = []string{prior}
		}
	}
	return checkLegs(ctx, p.connector, req, resolved.area, legs)
}
func checkLegs(ctx context.Context, connector Connector, r Request, area []model.GeoPoint, legs []Leg) (Option, Check) {
	o := Option{Legs: legs, Kind: "direct"}
	check := Check{Valid: true}
	fail := func(code, message string, i int) (Option, Check) {
		check.reject(Issue{Code: code, Message: message, Leg: i + 1})
		return Option{}, check
	}
	if n := r.fixedRides(); n > 0 && len(legs) != n {
		return fail("leg_count", "班次数与分程要求不符", 0)
	}
	if len(legs) == 0 || len(legs) > r.transferLimit()+1 {
		return fail("leg_count", "乘车段数超出限制", 0)
	}
	first, last := legs[0], legs[len(legs)-1]
	if first.From.City != r.Origin || last.To.City != r.Destination {
		return fail("endpoint_mismatch", "起终点与查询不符", 0)
	}
	day := first.Departs.In(localTime).Format(time.DateOnly)
	if len(r.Dates) == 0 || day != r.Dates[0] {
		return fail("departure_date", "出发日期不符", 0)
	}
	seen := map[string]bool{r.Origin: true}
	for i, l := range legs {
		if !usable(l) || seen[l.To.City] {
			return fail("invalid_leg", "班次、时间或站点无效", i)
		}
		if len(r.LegWindows) > 0 {
			w := r.LegWindows[i]
			if !w.matchesTime(l) || !seatAllowed(w.Seats, l.Seat) {
				return fail("leg_window", "班次不符合分程时间、跨夜或席别要求", i)
			}
		}
		if !r.allows(l) {
			return fail("outside_constraints", "不符合时间、交通方式或席别要求", i)
		}
		seen[l.To.City] = true
		o.FareFen += l.FareFen
		if i == 0 {
			continue
		}
		a := legs[i-1]
		if a.To.City != l.From.City {
			return fail("broken_continuity", "中转城市不连续", i)
		}
		if len(area) > 0 {
			city, ok := findCity(l.From.City)
			if !ok || !model.PointInTransferArea(area, city.point()) {
				return fail("outside_area", "中转城市在选区外", i)
			}
		}
		wait := int(l.Departs.Sub(a.Arrives) / time.Minute)
		if wait < 0 || wait > r.waitLimit() {
			return fail("unsafe_transfer_window", "中转间隔不符合要求", i)
		}
		conn, err := connector.Connect(ctx, a, l)
		if err != nil || conn.TravelMinutes < 0 || conn.BufferMinutes < 0 || conn.FareFen < 0 || (a.To.ID != l.From.ID || a.Mode != l.Mode) && conn.TravelMinutes == 0 {
			return fail("connection_unverified", "跨站接驳无法核实", i)
		}
		need := max(r.MinWait, conn.TravelMinutes+conn.BufferMinutes)
		if wait < need {
			check.reject(Issue{Code: "unsafe_transfer_window", Message: fmt.Sprintf("中转需 %d 分钟，仅有 %d 分钟", need, wait), Leg: i + 1, RequiredMinutes: need, AvailableMinutes: wait})
			return Option{}, check
		}
		conn.WaitMinutes = wait
		conn.ExtendedStay = r.ExtendedStay
		o.Connections = append(o.Connections, conn)
		o.FareFen += conn.FareFen
		if i == 1 {
			o.Kind = string(a.Mode) + "_" + string(l.Mode)
			if a.Mode != l.Mode {
				o.Kind = "air_rail"
			}
		} else {
			o.Kind = "multi_transfer"
		}
		o.penalty(10, "中转")
		if r.PreferDirect {
			o.penalty(30, "偏好直达")
		}
		if conn.TravelMinutes > 0 {
			o.penalty(20, "跨站接驳")
		}
		if r.Luggage {
			o.penalty(15, "携带行李")
		}
		if wait-need < 20 {
			o.penalty(25, "中转余量不足 20 分钟")
		}
		if a.Arrives.In(localTime).Hour() < 6 || l.Departs.In(localTime).Hour() < 6 || a.Arrives.In(localTime).Day() != l.Departs.In(localTime).Day() {
			o.penalty(35, "夜间中转")
		}
	}
	if r.Via != "" && !seen[r.Via] {
		return fail("via_missing", "未经过指定中转城市", 0)
	}
	if r.BudgetFen > 0 && o.FareFen > r.BudgetFen {
		return fail("budget_exceeded", "票价超出预算", 0)
	}
	if r.AvoidEarly && first.Departs.In(localTime).Hour() < 8 {
		o.penalty(40, "早于 08:00 出发")
	}
	o.ElapsedMinutes = int(last.Arrives.Sub(first.Departs) / time.Minute)
	o.CostFen = o.FareFen + ((o.ElapsedMinutes+o.RiskMinutes)*r.HourValue*100+30)/60
	return o, check
}
func (o *Option) penalty(minutes int, reason string) {
	o.RiskMinutes += minutes
	o.Reasons = append(o.Reasons, fmt.Sprintf("%s +%d 分钟", reason, minutes))
}

func markPareto(options []Option) {
	for i, o := range options {
		options[i].Pareto = true
		for _, other := range options {
			if other.FareFen <= o.FareFen && other.ElapsedMinutes <= o.ElapsedMinutes && other.RiskMinutes <= o.RiskMinutes &&
				(other.FareFen < o.FareFen || other.ElapsedMinutes < o.ElapsedMinutes || other.RiskMinutes < o.RiskMinutes) {
				options[i].Pareto = false
				break
			}
		}
	}
}
