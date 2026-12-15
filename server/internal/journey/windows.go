package journey

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// LegWindow applies to one ride, in chronological order. Clock bounds are inclusive in Beijing time.
type LegWindow struct {
	DepartFrom string   `json:"depart_from,omitempty" example:"18:00"`
	DepartTo   string   `json:"depart_to,omitempty" example:"23:59"`
	ArriveFrom string   `json:"arrive_from,omitempty" example:"06:00"`
	ArriveTo   string   `json:"arrive_to,omitempty" example:"09:59"`
	Overnight  bool     `json:"overnight,omitempty"`
	Seats      []string `json:"seats,omitempty"`
}

// Diagnostic summaries omit user text, dates, stations, account identifiers and credentials.
func constraintSummary(r Request) map[string]any {
	windows := make([]string, 0, len(r.LegWindows))
	for _, w := range r.LegWindows {
		if len(windows) == 3 {
			break
		}
		safe := func(s string) string {
			if _, err := time.Parse("15:04", s); err == nil {
				return s
			}
			return ""
		}
		windows = append(windows, fmt.Sprintf("%s-%s/%s-%s overnight=%t seats=%d", safe(w.DepartFrom), safe(w.DepartTo), safe(w.ArriveFrom), safe(w.ArriveTo), w.Overnight, len(w.Seats)))
	}
	return map[string]any{"via": r.Via != "", "rail": r.Transport == Rail, "stay": r.ExtendedStay, "min_wait": r.MinWait, "max_wait": r.MaxWait, "sleeper_only": onlyBerths(r.Seats), "seat_count": len(r.Seats), "preferred_count": len(r.PreferredSeats), "windows": windows}
}

const maxStayMinutes = 24 * 60

func (p Preferences) validateWindows() error {
	if p.ExtendedStay && (p.MaxTransfers > 1 || len(p.LegWindows) != 0 && len(p.LegWindows) != 2) {
		return errors.New("长时间停留仅适用于一个指定中转城市，多城游玩请拆成独立停留")
	}
	if len(p.LegWindows) > 3 {
		return errors.New("每段交通最多指定三趟班次的条件")
	}
	for i, w := range p.LegWindows {
		for _, v := range []string{w.DepartFrom, w.DepartTo, w.ArriveFrom, w.ArriveTo} {
			if v == "" {
				continue
			}
			if _, e := time.Parse("15:04", v); e != nil || len(v) != 5 {
				return fmt.Errorf("第 %d 程时间须为 HH:MM", i+1)
			}
		}
		if w.DepartTo != "" && w.DepartFrom > w.DepartTo || w.ArriveTo != "" && w.ArriveFrom > w.ArriveTo {
			return fmt.Errorf("第 %d 程时段起点不能晚于终点", i+1)
		}
		if len(w.Seats) > 16 {
			return errors.New("可选席别过多")
		}
		for _, s := range w.Seats {
			if strings.TrimSpace(s) == "" || len(s) > 80 {
				return errors.New("分程席别无效")
			}
		}
	}
	return nil
}

func (r Request) validatePathShape() error {
	if r.ExtendedStay && (r.Mode != ModeTransfer || r.Via == "") {
		return errors.New("请指定长时间停留的中转城市")
	}
	if r.Transport == Flight && onlyBerths(r.Seats) {
		return errors.New("卧铺要求与仅查飞机冲突")
	}
	for _, w := range r.LegWindows {
		if r.Transport == Flight && onlyBerths(w.Seats) {
			return errors.New("分程卧铺要求与仅查飞机冲突")
		}
		if !compatibleSeats(r.Seats, w.Seats) {
			return errors.New("全程席别与分程席别冲突，请核对选择")
		}
	}
	n := len(r.LegWindows)
	if n == 0 {
		return nil
	}
	if r.Mode == ModeTour || r.Mode == ModeDirect && n != 1 || r.Mode == ModeTransfer && (n < 2 || n > r.transferLimit()+1) {
		return errors.New("分程条件与中转次数不符")
	}
	return nil
}

func compatibleSeats(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return true
	}
	return slices.ContainsFunc(a, func(v string) bool { return seatAllowed(b, v) }) ||
		slices.ContainsFunc(b, func(v string) bool { return seatAllowed(a, v) })
}

func (r Request) fixedRides() int {
	if r.ExtendedStay {
		return 2
	}
	return len(r.LegWindows)
}

// An exact path length (at most three rides) uniquely identifies the position of each pair.
func windowForPair(windows []LegWindow, origin, destination string, q QuoteQuery) LegWindow {
	if len(windows) == 0 {
		return LegWindow{}
	}
	if q.Origin.ID == origin {
		return windows[0]
	}
	if q.Destination.ID == destination {
		return windows[len(windows)-1]
	}
	if len(windows) == 3 {
		return windows[1]
	}
	return LegWindow{}
}

func withinClock(t time.Time, from, to string) bool {
	if from == "" && to == "" {
		return true
	}
	stamp := t.In(localTime).Format("15:04")
	return stamp >= from && (to == "" || stamp <= to)
}
func (w LegWindow) matchesTime(l Leg) bool {
	return withinClock(l.Departs, w.DepartFrom, w.DepartTo) && withinClock(l.Arrives, w.ArriveFrom, w.ArriveTo) &&
		(!w.Overnight || startOfDay(l.Departs).AddDate(0, 0, 1).Equal(startOfDay(l.Arrives)))
}

var berthNames = []string{"硬卧", "软卧", "高级软卧", "一等卧", "二等卧", "动卧", "一等软卧", "二等软卧"}

func isBerth(name string) bool { return slices.Contains(berthNames, strings.TrimSpace(name)) }
func onlyBerths(seats []string) bool {
	return len(seats) > 0 && !slices.ContainsFunc(seats, func(s string) bool { return strings.TrimSpace(s) != "卧铺" && !isBerth(s) })
}
func (s *sourceState) countRows(q QuoteQuery, n int) {
	// The caller holds s.mu. Keep only aggregate counts, never raw inventory.
	if s.stats.PairRows == nil {
		s.stats.PairRows = make(map[string]int)
	}
	s.stats.PairRows[pairKey(q)] += n
}
func (s *sourceState) acceptsSeat(q QuoteQuery, seat string) bool {
	if s == nil {
		return true
	}
	w := windowForPair(s.windows, s.origin, s.destination, q)
	return seatAllowed(s.seats, seat) && seatAllowed(w.Seats, seat)
}
