package journey

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/mapsearch"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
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

const maxProviderCalls = 32

type sourceState struct {
	calls     int
	points    map[string]*model.GeoPoint
	warnings  []string
	codes     map[string]string
	seats     []string
	transport Transport
}
type sourceKey struct{}
type callBudgetKey struct{}

func withCallBudget(ctx context.Context) context.Context {
	if ctx.Value(callBudgetKey{}) != nil {
		return ctx
	}
	return context.WithValue(ctx, callBudgetKey{}, new(atomic.Int32))
}

func (s *sourceState) warn(message string) {
	if !slices.Contains(s.warnings, message) {
		s.warnings = append(s.warnings, message)
	}
}

type mcpText struct{ Text string }

func (p *MCPProvider) texts(ctx context.Context, name string, args any) ([]mcpText, error) {
	inv := p.tools[name]
	if inv == nil {
		return nil, errors.New("未连接")
	}
	if s, ok := ctx.Value(sourceKey{}).(*sourceState); ok {
		budget, _ := ctx.Value(callBudgetKey{}).(*atomic.Int32)
		if s.calls >= maxProviderCalls || budget != nil && budget.Add(1) > maxProviderCalls {
			return nil, errors.New("已达到本次票源查询上限")
		}
		s.calls++
	}
	data, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	raw, err := inv.InvokableRun(ctx, string(data))
	if err != nil {
		return nil, errors.New("请求失败")
	}
	var envelope struct {
		Content []mcpText
		IsError bool
	}
	if err = json.Unmarshal([]byte(raw), &envelope); err != nil || envelope.IsError || len(envelope.Content) == 0 {
		return nil, errors.New("查询失败")
	}
	return envelope.Content, nil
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

func (p *MCPProvider) rail(ctx context.Context, q QuoteQuery, s *sourceState) ([]Leg, error) {
	if p.tools["get-tickets"] == nil {
		return nil, errors.New("后端未加载铁路工具")
	}
	a, b := q.Origin.Name, q.Destination.Name
	if s.codes["rail:"+a] == "" || s.codes["rail:"+b] == "" {
		var codes map[string]struct {
			Code string `json:"station_code"`
		}
		if err := p.call(ctx, "get-station-code-of-citys", map[string]string{"citys": a + "|" + b}, &codes); err != nil {
			return nil, err
		}
		for _, n := range []string{a, b} {
			s.codes["rail:"+n] = codes[n].Code
			if s.codes["rail:"+n] == "" {
				s.codes["rail:"+n] = n
			}
		}
	}
	var rows []railQuote
	err := p.call(ctx, "get-tickets", map[string]any{"date": q.Date.Format(time.DateOnly), "fromStation": s.codes["rail:"+a], "toStation": s.codes["rail:"+b], "format": "json"}, &rows)
	if err != nil {
		return nil, err
	}
	var legs []Leg
	for _, r := range rows {
		fare := 0
		seat := ""
		for _, price := range r.Prices {
			n := fmt.Sprint(price.Num)
			qty, _ := strconv.Atoi(n)
			fen := int(math.Round(price.Price * 100))
			if seatAllowed(s.seats, price.SeatName) && (n == "有" || qty > 0) && fen > 0 && (fare == 0 || fen < fare) {
				fare = fen
				seat = price.SeatName
			}
		}
		dep, err := time.ParseInLocation("2006-01-02 15:04", q.Date.Format(time.DateOnly)+" "+r.Start, localTime)
		hours, mins, ok := strings.Cut(r.Duration, ":")
		h, e1 := strconv.Atoi(hours)
		m, e2 := strconv.Atoi(mins)
		if fare == 0 || err != nil || !ok || e1 != nil || e2 != nil || h < 0 || h > 168 || m < 0 || m >= 60 {
			continue
		}
		arr := dep.Add(time.Duration(h*60+m) * time.Minute)
		if arr.Format("15:04") != r.End {
			continue
		}
		legs = append(legs, Leg{ID: r.Train, Source: "12306", Seat: seat, Mode: Rail, From: Terminal{ID: r.FromCode, Name: r.From, City: q.Origin.ID}, To: Terminal{ID: r.ToCode, Name: r.To, City: q.Destination.ID}, Departs: dep, Arrives: arr, FareFen: fare})
	}
	return legs, nil
}
func (p *MCPProvider) airport(ctx context.Context, c City, s *sourceState) (string, error) {
	if code, ok := s.codes["air:"+c.ID]; ok {
		return code, nil
	}
	var response struct {
		AirPortInformationList []struct{ CityCode, CityName, CountryCode string }
	}
	if err := p.call(ctx, "searchAirports", map[string]string{"keyword": c.Name}, &response); err != nil {
		return "", err
	}
	code := ""
	for _, item := range response.AirPortInformationList {
		if !slices.Contains([]string{"CN", "HK", "MO", "TW"}, item.CountryCode) {
			continue
		}
		if len(item.CityCode) == 3 && (strings.EqualFold(strings.ReplaceAll(item.CityName, " ", ""), c.pinyin) || strings.TrimSuffix(item.CityName, "市") == strings.TrimSuffix(c.Name, "市")) {
			code = item.CityCode
			break
		}
	}
	s.codes["air:"+c.ID] = code
	return code, nil
}

type airQuote struct {
	TotalAdultPrice float64
	Currency        string
	FromSegments    []struct{ FlightNumber, DepTime, ArrTime, DepAirport, ArrAirport, StopCities string }
}

func localStamp(value string) time.Time {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if t, err := time.ParseInLocation(layout, value, localTime); err == nil {
			return t
		}
	}
	return time.Time{}
}
func (p *MCPProvider) flight(ctx context.Context, q QuoteQuery, s *sourceState) ([]Leg, error) {
	if p.tools["searchFlights"] == nil && p.tools["getFlightPriceByCities"] != nil {
		return p.variFlight(ctx, q)
	}
	if p.tools["searchFlights"] == nil {
		return nil, errors.New("未连接")
	}
	a, err := p.airport(ctx, q.Origin, s)
	if err != nil {
		return nil, err
	}
	b, err := p.airport(ctx, q.Destination, s)
	if err != nil {
		return nil, err
	}
	if a == "" || b == "" {
		return nil, errors.New("未匹配到所选城市的机场")
	}
	var response struct{ FlightInformationList []airQuote }
	err = p.call(ctx, "searchFlights", map[string]any{"adultNumber": 1, "childNumber": 0, "cabinGrade": "ECONOMY", "tripType": "ONE_WAY", "fromCity": a, "toCity": b, "fromDate": q.Date.Format(time.DateOnly)}, &response)
	if err != nil {
		return nil, err
	}
	var legs []Leg
	for _, r := range response.FlightInformationList {
		if len(r.FromSegments) != 1 || r.TotalAdultPrice <= 0 || r.Currency != "CNY" {
			continue
		}
		seg := r.FromSegments[0]
		if seg.StopCities != "" {
			continue
		}
		legs = append(legs, Leg{ID: seg.FlightNumber, Source: "RollingGo", Seat: "经济舱", Mode: Flight, From: Terminal{ID: seg.DepAirport, Name: seg.DepAirport, Point: airportPoints[seg.DepAirport], City: q.Origin.ID}, To: Terminal{ID: seg.ArrAirport, Name: seg.ArrAirport, Point: airportPoints[seg.ArrAirport], City: q.Destination.ID}, Departs: localStamp(seg.DepTime), Arrives: localStamp(seg.ArrTime), FareFen: int(math.Round(r.TotalAdultPrice * 100))})
	}
	return legs, nil
}
func (p *MCPProvider) Search(ctx context.Context, q QuoteQuery) ([]Leg, error) {
	s, _ := ctx.Value(sourceKey{}).(*sourceState)
	if s == nil {
		s = &sourceState{codes: map[string]string{}}
	}
	var result []Leg
	if s.transport != Flight {
		legs, err := p.rail(ctx, q, s)
		if err != nil {
			s.warn("12306：" + err.Error())
		}
		result = append(result, legs...)
	}
	if s.transport != Rail {
		legs, err := p.flight(ctx, q, s)
		if len(legs) == 0 && p.tools["searchFlights"] != nil && p.tools["getFlightPriceByCities"] != nil {
			if err != nil {
				s.warn("RollingGo：" + err.Error())
			}
			legs, err = p.variFlight(ctx, q)
		}
		if err != nil {
			s.warn("航班票源：" + err.Error())
		}
		result = append(result, legs...)
	}
	return result, ctx.Err()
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
	if len(s.points) >= 20 {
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
