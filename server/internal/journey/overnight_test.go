package journey

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/tool"
)

const firstNight = "我想的是，从大连出发，晚上睡卧铺到北京，到站正好是早上，然后在北京停留半天，然后"
const secondNight = "再从北京睡卧铺到武汉，到武汉的时候是早上，请帮我找找合适的路线"

type overnightRail struct{ fixtureTool }

func (src overnightRail) InvokableRun(ctx context.Context, raw string, opts ...tool.Option) (string, error) {
	var q struct{ Date, FromStation, ToStation string }
	if err := json.Unmarshal([]byte(raw), &q); err != nil {
		return "", err
	}
	var rows []map[string]any
	add := func(id, from, to, dep, arr, elapsed, seat string, price float64, count string) {
		rows = append(rows, map[string]any{"start_train_code": id, "from_station": from, "from_station_telecode": from, "to_station": to, "to_station_telecode": to, "start_time": dep, "arrive_time": arr, "lishi": elapsed,
			"prices": []any{map[string]any{"num": "有", "price": 60, "seat_name": "硬座"}, map[string]any{"num": count, "price": price, "seat_name": seat}}})
	}
	switch q.Date + q.FromStation + q.ToStation {
	case "2026-12-26大连北京":
		add("V683", "大连", "北京", "20:35", "08:50", "12:15", "硬卧", 239, "有")
		add("EARLY", "大连", "北京", "19:00", "04:30", "09:30", "软卧", 200, "有")
	case "2026-12-27北京武汉":
		add("Z133", "北京丰台", "武昌", "14:25", "01:12", "10:47", "软卧", 409.5, "1")
		add("Z5", "北京西", "武昌", "16:04", "02:50", "10:46", "硬卧", 261.5, "1")
		add("D53", "北京丰台", "武昌", "20:25", "07:15", "10:50", "二等卧", 306, "有")
		add("D37", "北京西", "汉口", "20:35", "07:11", "10:36", "一等卧", 474, "1")
		add("Z285", "北京西", "武昌", "21:35", "08:21", "10:46", "软卧", 409.5, "4")
		add("SOLD", "北京西", "汉口", "20:30", "07:00", "10:30", "硬卧", 230, "无")
		// Distinguishes the two departure windows without relying on changing inventory.
		add("TEST17", "北京西", "武昌", "17:00", "06:00", "13:00", "硬卧", 267, "有")
	}
	data, _ := json.Marshal(rows)
	return fixtureTool{src.name, string(data)}.InvokableRun(ctx, raw, opts...)
}

type groundFixture struct{ minutes int }

func (c groundFixture) Connect(context.Context, Leg, Leg) (Connection, error) {
	return Connection{TravelMinutes: c.minutes, BufferMinutes: 25}, nil
}

func overnightPlanner() *Planner {
	p := NewPlanner(NewMCPProvider([]tool.BaseTool{fixtureTool{"get-station-code-of-citys", "{}"}, overnightRail{fixtureTool{name: "get-tickets"}}}), groundFixture{64})
	p.now = fixtureTime("2026-12-26")
	return p
}

func overnightSession(text string) *TicketSession {
	r := Request{Origin: "dalian", Destination: "wuhan", Mode: ModeDirect, Dates: []string{"2026-12-26"}, HourValue: 40}
	policy := NewRoutePolicy(Segment{}, SegmentPrefs{}, false)
	policy.SetMessage(text)
	return &TicketSession{Planner: overnightPlanner(), Bound: &r, Policy: policy}
}

func TestOvernightSleeperPhrases(t *testing.T) {
	for _, tc := range []struct {
		when, from string
		extracted  Request
		want       []string
	}{
		{"下午四点之后", "16:00", Request{Via: "beijing", Preferences: Preferences{Seats: []string{"硬卧", "软卧"}, MinWait: 720}}, []string{"D37", "D53", "TEST17"}},
		{"晚上", "18:00", Request{Preferences: Preferences{PreferredSeats: []string{"卧铺"}}}, []string{"D37", "D53"}},
	} {
		t.Run(tc.when, func(t *testing.T) {
			session := overnightSession(firstNight + tc.when + secondNight)
			req, err := session.Refine(tc.extracted)
			if err != nil || !req.ExtendedStay || req.Transport != Rail || req.Via != "beijing" || req.MinWait != 240 || req.MaxWait != 720 || len(req.LegWindows) != 2 || req.LegWindows[1].DepartFrom != tc.from {
				t.Fatal(req, err)
			}
			result, _, err := session.Finish(t.Context())
			if err != nil || len(result.Direct) != 0 || result.Stats.SeatFiltered != 1 || result.Stats.TimeFiltered < 3 || result.Stats.WaitFiltered == 0 {
				t.Fatal(err, result.Stats)
			}
			var numbers []string
			for _, o := range result.Options {
				if len(o.Legs) != 2 || o.Legs[0].ID != "V683" || !isBerth(o.Legs[1].Seat) || !o.Connections[0].ExtendedStay {
					t.Fatal(o)
				}
				if _, check := session.Planner.CheckOption(t.Context(), req, o.Legs); !check.Valid {
					t.Fatal(check)
				}
				if o.Legs[1].ID == "D53" && (o.FareFen != 54500 || o.ElapsedMinutes != 2080) {
					t.Fatal(o)
				}
				numbers = append(numbers, o.Legs[1].ID)
			}
			slices.Sort(numbers)
			if !reflect.DeepEqual(numbers, tc.want) {
				t.Fatal(numbers, result.Stats)
			}
			session.Planner.Publish(1, &result)
			page, err := session.Planner.Page(1, PageRequest{Snapshot: result.Snapshot, Category: "rail_transfer", Page: 1})
			if err != nil || page.Total != len(tc.want) {
				t.Fatal(page, err)
			}
		})
	}
}

func TestStayFallbackAndFormLocks(t *testing.T) {
	s := overnightSession(firstNight + "晚上" + secondNight)
	result, planned, err := s.Finish(t.Context())
	if planned || err != nil || len(result.Options) != 2 {
		t.Fatal(planned, err, result.Stats)
	}
	s = overnightSession(firstNight + "晚上" + secondNight)
	s.Policy.Locked = []string{"transfer"}
	if _, err = s.Refine(Request{}); err == nil {
		t.Fatal("disabled transfer ignored")
	}
	if _, _, err = s.Finish(t.Context()); err == nil {
		t.Fatal("conflict fell back to unconstrained search")
	}
	s = overnightSession(firstNight + "下午4点以后" + secondNight)
	req, err := s.Refine(Request{})
	if err != nil || req.LegWindows[1].DepartFrom != "16:00" {
		t.Fatal(req, err)
	}
	req.MaxWait = 780
	r, err := s.Planner.Search(t.Context(), req)
	if err != nil || len(r.Transfers) != 4 {
		t.Fatal(err, r.Stats)
	}
	for _, o := range r.Transfers {
		if _, check := NewPlanner(nil, groundFixture{800}).CheckOption(t.Context(), req, o.Legs); check.Valid {
			t.Fatal("unsafe ground transfer accepted")
		}
	}
	req.ExtendedStay = false
	if _, err := s.Planner.Search(t.Context(), req); err == nil {
		t.Fatal("ordinary transfer exceeded 360 minutes")
	}
}

func TestRideBoundsAndBerths(t *testing.T) {
	for _, name := range []string{"硬卧", "软卧", "高级软卧", "一等卧", "二等卧", "动卧"} {
		if !seatAllowed([]string{"卧铺"}, name) {
			t.Fatal(name)
		}
	}
	for _, name := range []string{"硬座", "无座", "二等座", "经济舱"} {
		if seatAllowed([]string{"卧铺"}, name) {
			t.Fatal(name)
		}
	}
	if seatAllowed([]string{"硬卧"}, "二等卧") {
		t.Fatal("specific class broadened")
	}
	d := time.Date(2026, 12, 26, 0, 0, 0, 0, localTime)
	rule := LegWindow{DepartFrom: "18:00", DepartTo: "23:59", ArriveFrom: "06:00", ArriveTo: "09:59", Overnight: true}
	for _, tc := range []struct {
		dep, arr int
		ok       bool
	}{{1080, 1800, true}, {1079, 1800, false}, {1080, 1799, false}, {1080, 2039, true}, {1080, 2040, false}, {1080, 3240, false}} {
		if rule.matchesTime(Leg{Departs: d.Add(time.Duration(tc.dep) * time.Minute), Arrives: d.Add(time.Duration(tc.arr) * time.Minute)}) != tc.ok {
			t.Fatal(tc)
		}
	}
	for _, bad := range []Preferences{{MaxWait: 361}, {ExtendedStay: true, MaxWait: 1441}, {ExtendedStay: true, MaxTransfers: 2}, {LegWindows: []LegWindow{{ArriveFrom: "06:00", ArriveTo: "01:00"}}}, {LegWindows: []LegWindow{{DepartTo: "24:00"}}}} {
		if bad.Validate() == nil {
			t.Fatal(bad)
		}
	}
}

func TestStayKeepsSpecificTimesAndClasses(t *testing.T) {
	w, ok := sleepWindow("晚上睡卧铺，只要硬卧，早上七点以后到达，避开凌晨", LegWindow{Seats: []string{"硬卧"}, ArriveFrom: "07:00"})
	if !ok || !w.Overnight || w.ArriveFrom != "07:00" || w.ArriveTo != "09:59" || !slices.Equal(w.Seats, []string{"硬卧"}) {
		t.Fatal(w)
	}
	for _, text := range []string{"最好睡卧铺", "不要坐卧铺", "优先卧铺"} {
		if _, ok := sleepWindow(text, LegWindow{}); ok {
			t.Fatal("unexpected hard seat constraint", text)
		}
	}
	if parseStay("不在北京停留半天") != nil {
		t.Fatal("negated stay accepted")
	}
	s := overnightSession(firstNight + "晚上" + secondNight)
	s.Bound.Seats = []string{"硬座"}
	s.Policy.Locked = []string{"seats"}
	if _, err := s.Refine(Request{}); err == nil {
		t.Fatal("incompatible locked seat accepted")
	}
}
