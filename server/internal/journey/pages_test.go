package journey

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/tool"
)

type offersFixture struct {
	calls atomic.Int32
	legs  []Leg
}

func (*offersFixture) Simulated() bool { return true }
func (f *offersFixture) Search(_ context.Context, _ QuoteQuery) ([]Leg, error) {
	f.calls.Add(1)
	return f.legs, nil
}

func directQuery() Request {
	return Request{Origin: "beijing", Destination: "nanning", Dates: []string{"2027-02-03"}, Mode: ModeDirect, Order: "price"}
}
func sampleLeg() Leg {
	d := time.Date(2027, 2, 3, 16, 4, 0, 0, localTime)
	return Leg{ID: "Z5", Mode: Rail, Source: "12306", Seat: "硬卧", FareFen: 40000, From: Terminal{ID: "BXP", Name: "北京西", City: "beijing"}, To: Terminal{ID: "NFZ", Name: "南宁东", City: "nanning"}, Departs: d, Arrives: d.Add(22*time.Hour + 21*time.Minute)}
}

func TestDistinctBoardingPairsAndMatchingQuotes(t *testing.T) {
	f := &offersFixture{}
	for _, number := range []string{"Z5", "Z285"} {
		l := sampleLeg()
		l.ID = number
		if number == "Z285" {
			l.Departs = l.Departs.Add(331 * time.Minute)
			l.Arrives = l.Arrives.Add(363 * time.Minute)
		}
		f.legs = append(f.legs, l)
		l.To.Name, l.To.ID = "南宁", "NNZ"
		l.Arrives = l.Arrives.Add(19 * time.Minute)
		f.legs = append(f.legs, l)
		l.FareFen = 38000
		f.legs = append(f.legs, l)
		l.FareFen, l.Seat = 20000, "硬座"
		f.legs = append(f.legs, l)
	}
	r := directQuery()
	r.Seats = []string{"硬卧"}
	p := NewPlanner(f, DemoConnector{})
	out, e := p.Search(t.Context(), r)
	if e != nil || len(out.Options) != 4 || out.Stats.Duplicates != 2 || out.Stats.Filtered != 2 || out.Options[0].FareFen != 38000 {
		t.Fatalf("%+v %v", out, e)
	}
	for _, o := range out.Options {
		if o.Legs[0].Seat != "硬卧" {
			t.Fatal(o)
		}
	}
}

func TestSnapshotPagesAreScopedSortedAndDoNotSearch(t *testing.T) {
	f := &offersFixture{}
	for _, m := range []Transport{Rail, Flight} {
		for i := range 27 {
			l := sampleLeg()
			l.ID = fmt.Sprint(i)
			l.FareFen += i
			l.Mode = m
			if m == Flight {
				l.FareFen += 20000
			}
			f.legs = append(f.legs, l, l)
		}
	}
	p := NewPlanner(f, DemoConnector{})
	r, err := p.Search(t.Context(), directQuery())
	if err != nil || len(r.Options) != 10 || r.Stats.Duplicates != 54 {
		t.Fatal(err, r.Stats)
	}
	p.Publish(7, &r)
	if r.Counts["rail"] != 27 || r.Counts["flight"] != 27 || len(r.Direct) != 20 {
		t.Fatal(r.Counts)
	}
	var wg sync.WaitGroup
	for _, category := range []string{"rail", "flight"} {
		for i := 1; i <= 3; i++ {
			wg.Go(func() {
				page, err := p.Page(7, PageRequest{r.Snapshot, category, i})
				if err != nil || page.Total != 27 || len(page.Options) != min(10, 37-i*10) || page.Options[0].Legs[0].ID != fmt.Sprint((i-1)*10) {
					t.Errorf("page %s %d: %v", category, i, err)
					return
				}
				saved := Workspace{Tickets: map[string]Option{"a": page.Options[0]}}
				if saved.Clone().Tickets["a"].Legs[0].ID != page.Options[0].Legs[0].ID {
					t.Error("ticket did not round trip")
				}
			})
		}
	}
	wg.Wait()
	req := PageRequest{r.Snapshot, "flight", 2}
	if _, err := p.Page(8, req); err == nil {
		t.Fatal("another owner read a snapshot")
	}
	for _, i := range []int{-1, 0, 4, 1000000000} {
		if _, err := p.Page(7, PageRequest{r.Snapshot, "rail", i}); err == nil {
			t.Fatal(i)
		}
	}
	if f.calls.Load() != 1 {
		t.Fatal("unexpected provider call")
	}
	for range maxOwnerSnapshots {
		next := Result{QueriedAt: time.Now(), Direct: r.Direct}
		p.Publish(7, &next)
	}
	if _, err := p.Page(7, req); err == nil {
		t.Fatal("capacity limit ignored")
	}
	expired := Result{QueriedAt: time.Now().Add(-snapshotTTL), Direct: r.Direct}
	p.Publish(7, &expired)
	if _, err := p.Page(7, PageRequest{expired.Snapshot, "rail", 1}); err == nil {
		t.Fatal("expired quote")
	}
}
func TestCategoryUsesEveryLeg(t *testing.T) {
	for _, tc := range []struct {
		modes []Transport
		want  string
	}{
		{[]Transport{Rail, Rail, Rail}, "rail_transfer"}, {[]Transport{Flight, Flight, Flight}, "flight_transfer"},
		{[]Transport{Rail, Flight, Rail}, "air_rail"}, {[]Transport{Flight, Flight, Rail}, "air_rail"},
	} {
		o := Option{Kind: "multi_transfer"}
		for _, m := range tc.modes {
			o.Legs = append(o.Legs, Leg{Mode: m})
		}
		if o.Category() != tc.want {
			t.Fatal(tc)
		}
	}
}

func TestCatalogCoverage(t *testing.T) {
	for _, c := range cities {
		if c.iata == "" {
			continue
		}
		codes := metroAirports[c.iata]
		if len(codes) == 0 {
			codes = []string{c.iata}
		}
		for _, code := range codes {
			if airportPoints[code] == nil || !serves(c.iata, "", code) {
				t.Fatal(c.Name, code)
			}
		}
	}
	for name, code := range map[string]string{"大连": "DLC", "重庆": "CKG", "伊春": "LDS", "宜春": "YIC", "晋州": "", "锦州": "JNZ", "北京": "BJS", "成都": "CTU", "上海": "SHA", "乌鲁木齐": "URC", "苏州": ""} {
		if !slices.ContainsFunc(cities, func(c City) bool { return c.Name == name && c.iata == code }) {
			t.Fatal(name, code)
		}
	}
	for query, list := range map[string][]string{"BJS": {"PEK", "PKX"}, "CTU": {"CTU", "TFU"}, "SHA": {"SHA", "PVG"}} {
		for _, code := range list {
			if !serves(query, "", code) || serves(query, query, "DLC") {
				t.Fatal(query, code)
			}
		}
	}
}

func TestLateDeparturesAndPartialResults(t *testing.T) {
	f := &offersFixture{}
	for i := range 600 {
		l := sampleLeg()
		l.ID = fmt.Sprint(i)
		l.Departs = startOfDay(l.Departs).Add(time.Duration(i*2) * time.Minute)
		f.legs = append(f.legs, l)
	}
	singleFlight := f.legs[80]
	singleFlight.Mode = Flight
	singleFlight.ID = "MU1"
	f.legs = append(f.legs, singleFlight)
	r, e := NewPlanner(f, DemoConnector{}).Search(t.Context(), directQuery())
	if e != nil || !r.Stats.Limited || len(r.Direct) != maxPerCategory || !slices.ContainsFunc(r.Direct, func(o Option) bool { return o.Legs[0].ID == "MU1" }) || !slices.ContainsFunc(r.Direct, func(o Option) bool { return o.Legs[0].ID == "599" }) {
		t.Fatal(e, r.Stats)
	}
}

type slowSource struct {
	fixtureTool
	active, peak, calls *atomic.Int32
}

func (s slowSource) InvokableRun(ctx context.Context, in string, opts ...tool.Option) (string, error) {
	s.calls.Add(1)
	n := s.active.Add(1)
	defer s.active.Add(-1)
	for v := s.peak.Load(); v < n; v = s.peak.Load() {
		if s.peak.CompareAndSwap(v, n) {
			break
		}
	}
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(time.Millisecond * 5):
		return s.fixtureTool.InvokableRun(ctx, in, opts...)
	}
}
func TestLiveBudgetConcurrencyAndCancellation(t *testing.T) {
	var active, peak, calls atomic.Int32
	source := func(name, raw string) tool.BaseTool {
		return slowSource{fixtureTool{name, raw}, &active, &peak, &calls}
	}
	p := NewPlanner(NewMCPProvider([]tool.BaseTool{source("get-station-code-of-citys", "{}"), source("get-tickets", "[]"), source("getFlightPriceByCities", `{"code":200,"data":[]}`)}), LiveConnector{})
	r := directQuery()
	p.now = fixtureTime(r.Dates[0])
	r.Mode = ModeTransfer
	res, err := p.Search(scopedBudget(t.Context(), 12, make(chan struct{}, parallelCalls)), r)
	if err != nil || calls.Load() != 12 || !res.Stats.Limited || peak.Load() <= 1 || peak.Load() > parallelCalls {
		t.Fatal(err, res.Stats, calls.Load(), peak.Load())
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	res, err = p.Search(ctx, r)
	if err != nil || !res.Stats.Limited || active.Load() != 0 {
		t.Fatal(err, res.Stats)
	}
}
func TestItineraryBudgetIsolation(t *testing.T) {
	w := Workspace{Origin: "beijing", Routes: map[string]SegmentPrefs{}}
	for i := range 12 {
		id := fmt.Sprint(i)
		w.Visits = append(w.Visits, Visit{ID: id, City: []string{"shanghai", "beijing"}[i%2]})
		w.Routes[id] = SegmentPrefs{Date: "2027-02-03", Transfer: true, Transport: Rail}
	}
	planner := NewPlanner(NewMCPProvider([]tool.BaseTool{fixtureTool{"get-station-code-of-citys", "{}"}, fixtureTool{"get-tickets", `[{"start_train_code":"T1","from_station_telecode":"A","to_station_telecode":"B","start_time":"08:00","arrive_time":"09:00","lishi":"01:00","prices":[{"num":2,"price":1}]}]`}}), LiveConnector{})
	planner.now = fixtureTime("2027-02-03")
	res := planner.SearchItinerary(t.Context(), w)
	if len(res.Segments) != 12 {
		t.Fatal(len(res.Segments))
	}
	for _, part := range res.Segments {
		if part.Result.Stats.Calls > 6 || len(part.Result.Direct) == 0 {
			t.Fatalf("%s: %v %+v", part.ID, part.Error, part.Result.Stats)
		}
	}
}
