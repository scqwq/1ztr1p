package journey

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Normalize only unambiguous stopover clauses from the current message.
// Ambiguous dates and other preferences still belong to write_plan.
var stayClause = regexp.MustCompile(`(?:停留|逗留|游玩|待|玩)(?:了|上|个|大概|约)?(半天|[0-9]{1,2}小时)`)
var clockAfter = regexp.MustCompile(`(下午|晚上|上午|早上)?([0-9]{1,2}|十二|十一|十|九|八|七|六|五|四|三|二|两|一)(?:点|:|：)([0-9]{1,2}|半)?(?:分)?(?:之后|以后|后|起)`)
var qualifiedSleeper = regexp.MustCompile(`(?:不想|不用|不要|不坐|不睡|无需|优先|最好|尽量|希望能|可以不)(?:坐|睡|是|选)?卧铺`)
var specificSeat = regexp.MustCompile(`硬卧|软卧|一等卧|二等卧|动卧`)
var specificClock = regexp.MustCompile(`(?:[0-9]{1,2}|[一二两三四五六七八九十]{1,3})(?:点|时|:|：)`)
var clockPeriods = []struct{ term, from, to string }{
	{"凌晨", "00:00", "05:59"}, {"早上", "06:00", "09:59"}, {"早晨", "06:00", "09:59"},
	{"上午", "08:00", "11:59"}, {"下午", "12:00", "17:59"}, {"晚上", "18:00", "23:59"},
}

type stopoverHint struct {
	city             string
	minWait, maxWait int
	before, after    string
}

func parseStay(text string) *stopoverHint {
	text = strings.Join(strings.Fields(text), "")
	match := stayClause.FindStringSubmatchIndex(text)
	if match == nil {
		return nil
	}
	before := strings.TrimSuffix(text[:match[0]], "市")
	var city City
	for _, c := range cities {
		if len(c.Name) > len(city.Name) && strings.HasSuffix(before, c.Name) {
			city = c
		}
	}
	if city.ID == "" {
		return nil
	}
	prefix := strings.TrimSuffix(before, city.Name)
	for _, neg := range []string{"不在", "不要在", "不想在", "不用在", "无需在", "不去", "不想去"} {
		if strings.HasSuffix(prefix, neg) {
			return nil
		}
	}
	hint := &stopoverHint{city: city.ID, minWait: 240, maxWait: 720, before: prefix, after: text[match[1]:]}
	if v := text[match[2]:match[3]]; v != "半天" {
		hours, _ := strconv.Atoi(strings.TrimSuffix(v, "小时"))
		hint.minWait = hours * 60
		// Allow a later train, bounded by the stay limit.
		if hours <= 6 {
			hint.maxWait = 360
		} else {
			hint.maxWait = maxStayMinutes
		}
	}
	return hint
}

func afterClock(text string) string {
	m := clockAfter.FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	hours, err := strconv.Atoi(m[2])
	if err != nil {
		hours = map[string]int{"一": 1, "二": 2, "两": 2, "三": 3, "四": 4, "五": 5, "六": 6, "七": 7, "八": 8, "九": 9, "十": 10, "十一": 11, "十二": 12}[m[2]]
	}
	minutes, _ := strconv.Atoi(m[3])
	if m[3] == "半" {
		minutes = 30
	}
	if (m[1] == "下午" || m[1] == "晚上") && hours < 12 {
		hours += 12
	}
	return fmt.Sprintf("%02d:%02d", hours, minutes)
}

func periodBounds(text, from, to string) (string, string) {
	for _, period := range clockPeriods {
		if !strings.Contains(text, period.term) || strings.Contains(text, "不要"+period.term) || strings.Contains(text, "避开"+period.term) {
			continue
		}
		// Preserve more precise clock bounds when the user supplied a time.
		if specificClock.MatchString(text) && (from != "" || to != "") {
			return max(from, period.from), earlierLimit(to, period.to)
		}
		return period.from, period.to
	}
	return from, to
}

func sleepWindow(clause string, w LegWindow) (LegWindow, bool) {
	i := strings.Index(clause, "卧铺")
	if i < 0 || qualifiedSleeper.MatchString(clause) {
		return w, false
	}
	departure, arrival := clause[:i], clause[i+len("卧铺"):]
	if !specificSeat.MatchString(clause) || !onlyBerths(w.Seats) {
		w.Seats = []string{"卧铺"}
	}
	if exact := afterClock(departure); exact != "" {
		w.DepartFrom, w.DepartTo = exact, "23:59"
	} else {
		w.DepartFrom, w.DepartTo = periodBounds(departure, w.DepartFrom, w.DepartTo)
	}
	w.ArriveFrom, w.ArriveTo = periodBounds(arrival, w.ArriveFrom, w.ArriveTo)
	if w.DepartFrom != "" && w.ArriveTo != "" && w.DepartFrom > w.ArriveTo {
		w.Overnight = true
	}
	return w, true
}

func (p *RoutePolicy) enforceStay(r Request, x *Request) error {
	hint := p.stay
	if hint == nil {
		return nil
	}
	if p.locked("transfer") && r.Mode != ModeTransfer || p.locked("via") && r.Via != hint.city || p.locked("extended_stay") && !r.ExtendedStay && hint.maxWait > 360 {
		return errors.New("停留要求与已选中转条件冲突，请调整表单或取消表单优先")
	}
	x.Mode, x.Via, x.PreferredVia = ModeTransfer, hint.city, ""
	x.ExtendedStay, x.MaxTransfers = hint.maxWait > 360, 1
	x.MinWait, x.MaxWait = hint.minWait, hint.maxWait
	var windows [2]LegWindow
	copy(windows[:], x.LegWindows)
	first, a := sleepWindow(hint.before, windows[0])
	second, b := sleepWindow(hint.after, windows[1])
	if a || b {
		x.LegWindows = []LegWindow{first, second}
	}
	if a && b {
		if p.locked("transport") && r.Transport == Flight {
			return errors.New("两程卧铺与已选飞机冲突，请调整交通方式")
		}
		if p.locked("leg_windows") && len(r.LegWindows) != 2 {
			return errors.New("两晚卧铺需要两程时间条件，请调整分程设置")
		}
		x.Transport = Rail
		if !specificSeat.MatchString(hint.before+hint.after) || !onlyBerths(x.Seats) {
			x.Seats = []string{"卧铺"}
		}
		x.PreferredSeats = nil
		x.PreferAirRail = false
		// These clocks describe individual rides. Preserve the original itinerary bounds.
		if first.DepartFrom != "" {
			x.Earliest = ""
		}
		if second.ArriveTo != "" {
			x.Latest = ""
		}
	}
	return nil
}
func (p *RoutePolicy) locked(name string) bool { return slices.Contains(p.Locked, name) }

// SetMessage binds deterministic hints to the scoped request, never to conversation history.
func (p *RoutePolicy) SetMessage(message string) { p.stay = parseStay(message) }
