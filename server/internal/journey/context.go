package journey

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

// A Segment connects visits, while a Connection links consecutive booked legs.
type Segment struct {
	ID          string  `json:"id"`
	From        string  `json:"from"`
	To          string  `json:"to"`
	DepartAfter string  `json:"depart_after,omitempty"`
	ArriveBy    string  `json:"arrive_by,omitempty"`
	ReturnBy    string  `json:"return_by,omitempty"`
	Selected    *Option `json:"selected,omitempty"`
}

func (w Workspace) Segments() []Segment {
	var segments []Segment
	from, earliest := w.Origin, w.DepartAt
	for _, v := range w.Visits {
		segments = append(segments, Segment{ID: v.ID, From: from, To: v.City, DepartAfter: earliest, ArriveBy: v.Arrive})
		from, earliest = v.City, v.Leave
	}
	if w.Return && len(w.Visits) > 0 {
		s := Segment{ID: "return", From: from, To: w.Origin, DepartAfter: earliest, ReturnBy: w.ReturnBy}
		if w.ReturnBy == "arrive" {
			s.ArriveBy = w.ReturnAt
		} else {
			s.DepartAfter = max(earliest, w.ReturnAt)
			s.ReturnBy = "depart"
		}
		segments = append(segments, s)
	}
	for i := range segments {
		if o, ok := w.Tickets[segments[i].ID]; ok && len(o.Legs) > 0 {
			segments[i].Selected = &o
		}
	}
	return segments
}

type Access struct {
	Terminal Terminal  `json:"terminal"`
	Mode     Transport `json:"mode"`
	Time     time.Time `json:"time"`
}
type CityContext struct {
	Visit     Visit   `json:"visit"`
	Name      string  `json:"name"`
	Arrival   *Access `json:"arrival,omitempty"`
	Departure *Access `json:"departure,omitempty"`
}

func (w Workspace) CityContext(id string) (CityContext, error) {
	v, ok := w.Visit(id)
	if !ok {
		return CityContext{}, errors.New("请先选择本次停留")
	}
	city, _ := findCity(v.City)
	c := CityContext{Visit: *v, Name: city.Name}
	segments := w.Segments()
	for i, s := range segments {
		if s.ID != id {
			continue
		}
		if s.Selected != nil {
			legs := s.Selected.Legs
			l := legs[len(legs)-1]
			c.Arrival = &Access{l.To, l.Mode, l.Arrives}
		}
		if i+1 < len(segments) && segments[i+1].Selected != nil {
			l := segments[i+1].Selected.Legs[0]
			c.Departure = &Access{l.From, l.Mode, l.Departs}
		}
		break
	}
	return c, nil
}

type RouteContext struct {
	Segment   Segment `json:"segment"`
	FromName  string  `json:"origin_name"`
	ToName    string  `json:"destination_name"`
	FromHotel string  `json:"from_hotel,omitempty"`
	ToHotel   string  `json:"to_hotel,omitempty"`
	Request   Request `json:"request"`
}

func (w Workspace) RouteContext(id string, pref *SegmentPrefs, door bool) (RouteContext, error) {
	for i, s := range w.Segments() {
		if s.ID != id {
			continue
		}
		p := w.Routes[id]
		if pref != nil {
			p = *pref
		}
		r := Request{Origin: s.From, Destination: s.To, Mode: ModeDirect, Preferences: p.Preferences, Transport: p.Transport, Order: p.Order, HourValue: w.HourValue, Earliest: max(s.DepartAfter, p.Earliest), Latest: earlierLimit(s.ArriveBy, p.Latest)}
		date := p.Date
		if date == "" {
			stamp := r.Earliest
			if stamp == "" || s.ReturnBy == "arrive" {
				stamp = r.Latest
			}
			if len(stamp) >= 10 {
				date = stamp[:10]
			}
		}
		r.Dates = []string{date}
		if p.Transfer {
			r.Mode = ModeTransfer
			r.Via = p.Via
			r.Boundaries = p.Boundaries
			r.Area = p.Area
		}
		if _, err := validate(r, pref != nil && date == ""); err != nil {
			return RouteContext{}, err
		}
		a, _ := findCity(s.From)
		b, _ := findCity(s.To)
		rc := RouteContext{Segment: s, FromName: a.Name, ToName: b.Name, Request: r}
		if door {
			if i > 0 {
				rc.FromHotel = w.Visits[i-1].Hotel
			}
			if i < len(w.Visits) {
				rc.ToHotel = w.Visits[i].Hotel
			}
		}
		return rc, nil
	}
	return RouteContext{}, errors.New("请选择当前行程的交通段")
}

// SearchItinerary keeps sightseeing time out of transfer waits and ticket cost.
type SegmentResult struct {
	ID     string `json:"id"`
	Result Result `json:"result"`
	Error  string `json:"error,omitempty"`
}
type ItineraryResult struct {
	Segments      []SegmentResult `json:"segments"`
	TotalFen      int             `json:"total_fen"`
	TravelMinutes int             `json:"travel_minutes"`
	Complete      bool            `json:"complete"`
}

func (p *Planner) SearchItinerary(ctx context.Context, w Workspace) ItineraryResult {
	segments := w.Segments()
	parts := make([]SegmentResult, len(segments))
	slots := make(chan struct{}, parallelCalls)
	limit := min(maxProviderCalls, 72/max(1, min(12, len(segments))))
	var wg sync.WaitGroup
	for i, segment := range segments {
		part := &parts[i]
		part.ID = segment.ID
		if i >= 12 {
			part.Error = "本次汇总查询已达上限，可单独查询该段"
			continue
		}
		rc, err := w.RouteContext(segment.ID, nil, false)
		if err != nil {
			part.Error = err.Error()
			continue
		}
		wg.Go(func() {
			result, err := p.Search(scopedBudget(ctx, limit, slots), rc.Request)
			if err != nil {
				part.Error = err.Error()
				return
			}
			part.Result = result
		})
	}
	wg.Wait()
	return itinerarySummary(parts)
}
func itinerarySummary(parts []SegmentResult) ItineraryResult {
	result := ItineraryResult{Segments: parts, Complete: len(parts) > 0}
	var last time.Time
	for _, part := range parts {
		if part.Error != "" || len(part.Result.Options) == 0 {
			result.Complete = false
			continue
		}
		best := part.Result.Options[0]
		if best.Legs[0].Departs.Before(last) {
			result.Complete = false
			continue
		}
		last = best.Legs[len(best.Legs)-1].Arrives
		result.TotalFen += best.FareFen
		result.TravelMinutes += best.ElapsedMinutes
	}
	return result
}

func (c CityContext) validateInputs() error {
	v := c.Visit
	if !slices.Contains([]string{"", "place", "area", "manual"}, v.LodgingMode) ||
		len(v.HotelAddress) > 600 || len(v.HotelPOI) > 160 ||
		v.HotelPoint != nil && !v.HotelPoint.Valid() {
		return errors.New("住宿位置无效")
	}
	if v.LodgingMode == "place" && (v.Hotel == "" || v.HotelAddress == "" || v.HotelPOI == "" || !pointKnown(v.HotelPoint)) {
		return errors.New("请选择包含地址的住宿地点")
	}
	if v.LodgingMode == "area" && (v.Hotel == "" || v.HotelPoint != nil || v.HotelAddress != "" || v.HotelPOI != "") ||
		v.LodgingMode == "manual" && (v.HotelAddress == "" && !pointKnown(v.HotelPoint) || v.HotelPOI != "") {
		return errors.New("请填写住宿区域、详细地址或选择地图位置")
	}
	if len(v.ExplicitFields) > len(cityFields) {
		return errors.New("城市规划条件无效")
	}
	for _, field := range v.ExplicitFields {
		if !slices.Contains(cityFields, field) {
			return errors.New("城市规划条件无效")
		}
	}
	for _, clock := range []string{v.EarliestOut, v.CheckIn, v.CheckOut} {
		if clock != "" {
			if _, err := time.Parse("15:04", clock); err != nil {
				return errors.New("请输入有效的时分")
			}
		}
	}
	for _, n := range []int{v.AccessMinutes, v.CheckoutMinutes, v.BoardingMinutes, v.ArrivalMinutes} {
		if n < 0 || n > 1440 {
			return fmt.Errorf("接驳与预留时间应在 0 到 1440 分钟之间")
		}
	}
	if v.Budget < 0 || v.HotelCost < 0 || v.LocalCost < 0 || v.HotelCost > 10000000 || v.LocalCost > 10000000 {
		return errors.New("费用超出范围")
	}
	if !slices.Contains([]string{"", "slow", "normal", "fast"}, v.Pace) {
		return errors.New("游玩节奏无效")
	}
	return nil
}
