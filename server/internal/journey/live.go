package journey

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/mapsearch"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components"
	"github.com/cloudwego/eino/components/tool"
)

type MCPProvider struct{ tools map[string]tool.InvokableTool }

func NewMCPProvider(catalog []tool.BaseTool) *MCPProvider {
	p := &MCPProvider{tools: map[string]tool.InvokableTool{}}
	for _, t := range catalog {
		info, err := t.Info(context.Background())
		inv, ok := t.(tool.InvokableTool)
		if err == nil && info != nil && ok {
			p.tools[info.Name] = inv
		}
	}
	return p
}
func (*MCPProvider) Simulated() bool { return false }

const maxProviderCalls = 60
const parallelCalls = 4

var providerSlots = make(chan struct{}, 12)

type budget struct {
	limit int32
	used  atomic.Int32
	slots chan struct{}
}

func scopedBudget(ctx context.Context, limit int, slots chan struct{}) context.Context {
	return context.WithValue(ctx, callBudgetKey{}, &budget{limit: int32(limit), slots: slots})
}

type sourceState struct {
	mu                  sync.Mutex
	stats               SearchStats
	points              map[string]*model.GeoPoint
	warnings            []string
	codes               map[string]string
	seats               []string
	windows             []LegWindow
	preferredSeats      []string
	origin, destination string
	transport           Transport
	railToday           time.Time
	availableSeats      map[Transport]map[string]struct{}
}
type sourceKey struct{}
type callBudgetKey struct{}

func withCallBudget(ctx context.Context) context.Context {
	if ctx.Value(callBudgetKey{}) != nil {
		return ctx
	}
	return scopedBudget(ctx, maxProviderCalls, make(chan struct{}, parallelCalls))
}

func (s *sourceState) recordSeats(mode Transport, names map[string]struct{}) {
	if s == nil || len(names) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.availableSeats == nil {
		s.availableSeats = make(map[Transport]map[string]struct{})
	}
	if s.availableSeats[mode] == nil {
		s.availableSeats[mode] = make(map[string]struct{})
	}
	maps.Copy(s.availableSeats[mode], names)
}

func (s *sourceState) seatAvailability() *SeatAvailability {
	if len(s.availableSeats) == 0 {
		return nil
	}
	return &SeatAvailability{
		Rail:   slices.Sorted(maps.Keys(s.availableSeats[Rail])),
		Flight: slices.Sorted(maps.Keys(s.availableSeats[Flight])),
	}
}

func addSeatName(names map[string]struct{}, name string) {
	if name = strings.TrimSpace(name); name != "" && len([]rune(name)) <= 40 {
		names[name] = struct{}{}
	}
}

func (s *sourceState) warn(message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !slices.Contains(s.warnings, message) {
		s.warnings = append(s.warnings, message)
	}
}

var errBudget = errors.New("已达票源调用上限")

type mcpText struct{ Text string }

type mcpCallTrace struct {
	Tool              string  `json:"tool"`
	Status            string  `json:"status"`
	RequestSlotWaitMS float64 `json:"request_slot_wait_ms"`
	GlobalSlotWaitMS  float64 `json:"global_slot_wait_ms"`
	MCPCallMS         float64 `json:"mcp_call_ms"`
}

func waitForMCPSlot(ctx context.Context, slots chan struct{}) (float64, error) {
	start := time.Now()
	select {
	case slots <- struct{}{}:
		return float64(time.Since(start).Microseconds()) / 1000, nil
	case <-ctx.Done():
		return float64(time.Since(start).Microseconds()) / 1000, ctx.Err()
	}
}

func mcpContextStatus(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	return "canceled"
}

func (p *MCPProvider) texts(ctx context.Context, name string, args any) ([]mcpText, error) {
	traceCtx := callbacks.ReuseHandlers(ctx, &callbacks.RunInfo{
		Name: "MCP " + name, Type: "MCP", Component: components.ComponentOfTool,
	})
	traceCtx = callbacks.OnStart(traceCtx, map[string]string{"tool": name})
	trace := mcpCallTrace{Tool: name, Status: "interrupted"}
	defer func() { callbacks.OnEnd(traceCtx, trace) }()
	ctx = traceCtx

	inv := p.tools[name]
	if inv == nil {
		trace.Status = "not_connected"
		return nil, errors.New("未连接")
	}
	if err := ctx.Err(); err != nil {
		trace.Status = mcpContextStatus(err)
		return nil, err
	}
	if b, ok := ctx.Value(callBudgetKey{}).(*budget); ok {
		waitMS, err := waitForMCPSlot(ctx, b.slots)
		trace.RequestSlotWaitMS = waitMS
		if err != nil {
			trace.Status = mcpContextStatus(err)
			return nil, err
		}
		defer func() { <-b.slots }()
		waitMS, err = waitForMCPSlot(ctx, providerSlots)
		trace.GlobalSlotWaitMS = waitMS
		if err != nil {
			trace.Status = mcpContextStatus(err)
			return nil, err
		}
		defer func() { <-providerSlots }()
		if s, ok := ctx.Value(sourceKey{}).(*sourceState); ok {
			s.mu.Lock()
			if b.used.Add(1) > b.limit {
				s.stats.Limited = true
				s.mu.Unlock()
				trace.Status = "budget_exceeded"
				return nil, errBudget
			}
			s.stats.Calls++
			s.mu.Unlock()
		}
	}
	data, err := json.Marshal(args)
	if err != nil {
		trace.Status = "invalid_arguments"
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	start := time.Now()
	raw, err := inv.InvokableRun(ctx, string(data))
	trace.MCPCallMS = float64(time.Since(start).Microseconds()) / 1000
	if err != nil {
		trace.Status = "invoke_error"
		if ctx.Err() != nil {
			trace.Status = mcpContextStatus(ctx.Err())
			if s, ok := ctx.Value(sourceKey{}).(*sourceState); ok {
				s.mu.Lock()
				s.stats.Limited = true
				s.mu.Unlock()
			}
			return nil, errors.New("请求超时或取消")
		}
		return nil, errors.New("请求失败")
	}
	var envelope struct {
		Content   []mcpText
		IsError   bool
		ErrorType string `json:"error_type"`
	}
	switch {
	case json.Unmarshal([]byte(raw), &envelope) != nil:
		trace.Status = "invalid_response"
	case envelope.IsError || envelope.ErrorType != "" && len(envelope.Content) == 0:
		trace.Status = "mcp_error"
	case len(envelope.Content) == 0:
		trace.Status = "empty_response"
	default:
		trace.Status = "ok"
		return envelope.Content, nil
	}
	if ctx.Err() != nil {
		trace.Status = mcpContextStatus(ctx.Err())
	}
	return nil, errors.New("查询失败")
}
func (p *MCPProvider) call(ctx context.Context, name string, args, out any) error {
	parts, err := p.texts(ctx, name, args)
	if err != nil {
		return err
	}
	for _, part := range parts {
		if json.Unmarshal([]byte(part.Text), out) == nil {
			return nil
		}
	}
	return errors.New("未返回可核验的数据")
}

func (s *sourceState) prefer(best *seatQuote, seat string, fen int) *seatQuote {
	if s != nil && len(s.preferredSeats) > 0 && seatAllowed(s.preferredSeats, seat) && (best == nil || fen < best.fareFen) {
		return &seatQuote{seat, fen}
	}
	return best
}

type railQuote struct {
	Train    string `json:"start_train_code"`
	From     string `json:"from_station"`
	To       string `json:"to_station"`
	FromCode string `json:"from_station_telecode"`
	ToCode   string `json:"to_station_telecode"`
	Start    string `json:"start_time"`
	End      string `json:"arrive_time"`
	Duration string `json:"lishi"`
	Prices   []struct {
		Num      any
		Price    float64
		SeatName string `json:"seat_name"`
	}
}

func (p *MCPProvider) railRows(ctx context.Context, q QuoteQuery, s *sourceState) ([]railQuote, error) {
	if p.tools["get-tickets"] == nil {
		return nil, errors.New("后端未加载铁路工具")
	}
	a, b := q.Origin.Name, q.Destination.Name
	s.mu.Lock()
	from, to := s.codes[a], s.codes[b]
	s.mu.Unlock()
	if from == "" || to == "" {
		var codes map[string]struct {
			Code string `json:"station_code"`
		}
		if err := p.call(ctx, "get-station-code-of-citys", map[string]string{"citys": a + "|" + b}, &codes); err != nil {
			return nil, err
		}
		s.mu.Lock()
		for _, n := range []string{a, b} {
			s.codes[n] = codes[n].Code
			if s.codes[n] == "" {
				s.codes[n] = n
			}
		}
		from, to = s.codes[a], s.codes[b]
		s.mu.Unlock()
	}
	var rows []railQuote
	err := p.call(ctx, "get-tickets", map[string]any{"date": q.Date.Format(time.DateOnly), "fromStation": from, "toStation": to, "format": "json"}, &rows)
	return rows, err
}

func (r railQuote) schedule(q QuoteQuery) (Leg, bool) {
	dep, err := time.ParseInLocation("2006-01-02 15:04", q.Date.Format(time.DateOnly)+" "+r.Start, localTime)
	hours, mins, ok := strings.Cut(r.Duration, ":")
	h, e1 := strconv.Atoi(hours)
	m, e2 := strconv.Atoi(mins)
	if err != nil || !ok || e1 != nil || e2 != nil || h < 0 || h > 168 || m < 0 || m >= 60 {
		return Leg{}, false
	}
	arr := dep.Add(time.Duration(h*60+m) * time.Minute)
	return Leg{ID: r.Train, Source: "12306", Mode: Rail,
		From: Terminal{ID: r.FromCode, Name: r.From, City: q.Origin.ID}, To: Terminal{ID: r.ToCode, Name: r.To, City: q.Destination.ID},
		Departs: dep, Arrives: arr}, arr.Format("15:04") == r.End && arr.After(dep)
}

func (p *MCPProvider) rail(ctx context.Context, q QuoteQuery, s *sourceState) ([]Leg, error) {
	if !s.railToday.IsZero() && q.Date.After(s.railToday.AddDate(0, 0, railAdvanceDays)) {
		return nil, nil
	}
	rows, err := p.railRows(ctx, q, s)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.stats.RailRows += len(rows)
	s.countRows(q, len(rows))
	s.mu.Unlock()
	var legs []Leg
	names := make(map[string]struct{})
	for _, r := range rows {
		leg, ok := r.schedule(q)
		if !ok {
			continue
		}
		offered := false
		var preferred *seatQuote
		fare := 0
		seat := ""
		for _, price := range r.Prices {
			n := fmt.Sprint(price.Num)
			qty, _ := strconv.Atoi(n)
			fen := int(math.Round(price.Price * 100))
			if !(n == "有" || qty > 0) || fen <= 0 || fen > 100000000 {
				continue
			}
			offered = true
			addSeatName(names, price.SeatName)
			if !s.acceptsSeat(q, price.SeatName) {
				continue
			}
			preferred = s.prefer(preferred, price.SeatName, fen)
			if fare == 0 || fen < fare {
				fare = fen
				seat = price.SeatName
			}
		}
		if offered && fare == 0 {
			s.mu.Lock()
			s.stats.Filtered++
			s.stats.SeatFiltered++
			s.mu.Unlock()
			continue
		}
		if fare == 0 {
			continue
		}
		leg.preferred, leg.Seat, leg.FareFen = preferred, seat, fare
		legs = append(legs, leg)
	}
	s.recordSeats(Rail, names)
	return legs, nil
}
func (p *MCPProvider) Search(ctx context.Context, q QuoteQuery) ([]Leg, error) {
	s, _ := ctx.Value(sourceKey{}).(*sourceState)
	if s == nil {
		s = &sourceState{codes: map[string]string{}}
	}
	var rail, flights []Leg
	var railErr, flightErr error
	var wg sync.WaitGroup
	if s.transport != Flight {
		wg.Go(func() { rail, railErr = p.rail(ctx, q, s) })
	}
	window := windowForPair(s.windows, s.origin, s.destination, q)
	if s.transport != Rail && !onlyBerths(s.seats) && !onlyBerths(window.Seats) {
		if (q.Origin.iata != "" && q.Destination.iata != "") || s.origin == q.Origin.ID && s.destination == q.Destination.ID || s.origin == "" {
			flights, flightErr = p.variFlight(ctx, q)
		}
	}
	wg.Wait()
	for i, err := range []error{railErr, flightErr} {
		if err != nil && !errors.Is(err, errBudget) {
			s.mu.Lock()
			s.stats.Failures++
			s.mu.Unlock()
			s.warn([]string{"12306：", "飞常准："}[i] + err.Error())
		}
	}
	return append(rail, flights...), ctx.Err()
}

type LiveConnector struct{ Places *mapsearch.Service }

// Resolve railway terminals by exact station name to estimate ground transfers.
func (c LiveConnector) Resolve(ctx context.Context, t Terminal, mode Transport) Terminal {
	if mode == Flight && t.Point == nil {
		t.Point = airportPoints[t.ID]
		return t
	}
	return c.Locate(context.WithValue(ctx, sourceKey{}, &sourceState{}), t, mode)
}
func (c LiveConnector) Locate(ctx context.Context, t Terminal, mode Transport) Terminal {
	if t.Point != nil || mode != Rail || c.Places == nil {
		return t
	}
	s, _ := ctx.Value(sourceKey{}).(*sourceState)
	if s == nil {
		return t
	}
	if s.points == nil {
		s.points = make(map[string]*model.GeoPoint)
	}
	key := t.City + "/" + t.ID
	if point, ok := s.points[key]; ok {
		t.Point = point
		return t
	}
	if len(s.points) >= 32 {
		s.stats.Limited = true
		return t
	}
	city, ok := findCity(t.City)
	if !ok {
		return t
	}
	name := strings.TrimSuffix(t.Name, "站") + "站"
	response, err := c.Places.SearchPois(ctx, mapsearch.PoiSearchRequest{Query: name, CityName: city.Name, Limit: 5})
	if err == nil {
		for _, poi := range response.Pois {
			if (poi.Name == name || poi.Name == t.Name+"火车站") && (strings.TrimSuffix(poi.CityName, "市") == city.Name || strings.TrimSuffix(poi.District, "市") == city.Name) && poi.Lng != 0 && poi.Lat != 0 {
				t.Point = &model.GeoPoint{Lng: poi.Lng, Lat: poi.Lat}
				break
			}
		}
	}
	s.points[key] = t.Point
	return t
}

func (c LiveConnector) Connect(ctx context.Context, a, b Leg) (Connection, error) {
	buffer := 25
	if a.Mode == Flight {
		buffer += 30
	}
	if b.Mode == Flight {
		buffer += 65
	}
	connection := Connection{BufferMinutes: buffer, Estimated: true}
	if a.Mode == b.Mode && a.To.ID == b.From.ID {
		return connection, nil
	}
	if b.Departs.Sub(a.Arrives) < time.Duration(buffer+30)*time.Minute {
		return Connection{TravelMinutes: -1}, nil
	}
	if ctx.Value(sourceKey{}) == nil {
		ctx = context.WithValue(ctx, sourceKey{}, &sourceState{})
	}
	from, to := c.Locate(ctx, a.To, a.Mode), c.Locate(ctx, b.From, b.Mode)
	if !pointKnown(from.Point) || !pointKnown(to.Point) {
		if s, ok := ctx.Value(sourceKey{}).(*sourceState); ok {
			s.warn("部分站点位置未核实，无法估算接驳时间")
		}
		return Connection{TravelMinutes: -1}, nil
	}
	// Conservative ground-time estimate between verified terminals. No ground fare
	// is quoted by the ticket sources; the displayed ticket total excludes it.
	connection.TravelMinutes = 30 + int(math.Ceil(distance(*from.Point, *to.Point)/22*60))
	return connection, nil
}
