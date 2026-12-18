package journey

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

type Mode string

const (
	ModeDirect   Mode = "direct"
	ModeTransfer Mode = "transfer"
	ModeTour     Mode = "tour"
)

type Preferences struct {
	ExtendedStay   bool        `json:"extended_stay,omitempty"`
	LegWindows     []LegWindow `json:"leg_windows,omitempty"`
	PreferredVia   string      `json:"preferred_via,omitempty"`
	PreferredSeats []string    `json:"preferred_seats,omitempty"`
	PreferAirRail  bool        `json:"prefer_air_rail,omitempty"`
	BudgetFen      int         `json:"budget_fen,omitempty"`
	Seats          []string    `json:"seats,omitempty"`
	MaxTransfers   int         `json:"max_transfers,omitempty"`
	MinWait        int         `json:"min_wait,omitempty"`
	MaxWait        int         `json:"max_wait,omitempty"`
	Luggage        bool        `json:"luggage,omitempty"`
	PreferDirect   bool        `json:"prefer_direct,omitempty"`
	AvoidEarly     bool        `json:"avoid_early,omitempty"`
}
type Request struct {
	Preferences
	Earliest    string           `json:"earliest,omitempty"`
	Latest      string           `json:"latest,omitempty"`
	HourValue   int              `json:"hour_value,omitempty"`
	Transport   Transport        `json:"transport,omitempty"`
	Area        []model.GeoPoint `json:"area,omitempty"`
	Mode        Mode             `json:"mode" enums:"direct,transfer,tour"`
	Origin      string           `json:"origin" example:"beijing"`
	Destination string           `json:"destination" example:"guangzhou"`
	Via         string           `json:"via,omitempty" example:"wuhan"`
	Boundaries  []string         `json:"boundaries,omitempty"`
	Stopovers   []string         `json:"stopovers,omitempty"`
	Dates       []string         `json:"dates"`
	Order       string           `json:"order,omitempty" enums:"price,time,value"`
}

type Transport string

const (
	Rail   Transport = "rail"
	Flight Transport = "flight"
)

type Terminal struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	City  string          `json:"city"`
	Point *model.GeoPoint `json:"point,omitempty"`
}

type seatQuote struct {
	seat    string
	fareFen int
}

type Leg struct {
	preferred *seatQuote
	Source    string    `json:"source,omitempty"`
	Seat      string    `json:"seat,omitempty"`
	ID        string    `json:"id"`
	Mode      Transport `json:"mode"`
	From      Terminal  `json:"from"`
	To        Terminal  `json:"to"`
	Departs   time.Time `json:"departs"`
	Arrives   time.Time `json:"arrives"`
	FareFen   int       `json:"fare_fen"`
	// Flight components are already included in FareFen. A quoted zero differs from an unknown fee.
	BaseFareFen *int `json:"base_fare_fen,omitempty"`
	TaxFen      *int `json:"tax_fen,omitempty"`
	FuelFeeFen  *int `json:"fuel_fee_fen,omitempty"`
}

type Connection struct {
	ExtendedStay  bool `json:"extended_stay,omitempty"`
	TravelMinutes int  `json:"travel_minutes"`
	BufferMinutes int  `json:"buffer_minutes"`
	FareFen       int  `json:"fare_fen"`
	WaitMinutes   int  `json:"wait_minutes"`
	Estimated     bool `json:"estimated,omitempty"`
}

type QuoteQuery struct {
	Origin      City
	Destination City
	Date        time.Time
}

// Provider returns normalized offers from one ticket source.
type Provider interface {
	Search(context.Context, QuoteQuery) ([]Leg, error)
	Simulated() bool
}

type Connector interface {
	Connect(context.Context, Leg, Leg) (Connection, error)
}

type Option struct {
	RiskMinutes    int          `json:"risk_minutes,omitempty"`
	Reasons        []string     `json:"reasons,omitempty"`
	Pareto         bool         `json:"pareto,omitempty"`
	CostFen        int          `json:"cost_fen,omitempty"`
	QueriedAt      *time.Time   `json:"queried_at,omitempty"`
	Kind           string       `json:"kind"`
	Legs           []Leg        `json:"legs"`
	Connections    []Connection `json:"connections,omitempty"`
	FareFen        int          `json:"fare_fen"`
	ElapsedMinutes int          `json:"elapsed_minutes"`
}

// SearchStats counts source rows before validation. For transfers they span all pairs and dates.
type SearchStats struct {
	SeatFiltered int            `json:"seat_filtered,omitempty"`
	TimeFiltered int            `json:"time_filtered,omitempty"`
	WaitFiltered int            `json:"wait_filtered,omitempty"`
	PairRows     map[string]int `json:"-"`
	Unavailable  int            `json:"unavailable"`
	RailRows     int            `json:"rail_rows"`
	FlightRows   int            `json:"flight_rows"`
	Calls        int            `json:"calls"`
	Unique       int            `json:"unique"`
	Filtered     int            `json:"filtered"`
	Duplicates   int            `json:"duplicates"`
	Failures     int            `json:"failures"`
	Limited      bool           `json:"limited"`
}
type SeatAvailability struct {
	Rail   []string `json:"rail,omitempty"`
	Flight []string `json:"flight,omitempty"`
}

type Result struct {
	Snapshot       string            `json:"snapshot,omitempty"`
	Counts         map[string]int    `json:"counts,omitempty"`
	ExpiresAt      *time.Time        `json:"expires_at,omitempty"`
	Stats          SearchStats       `json:"stats"`
	AvailableSeats *SeatAvailability `json:"available_seats,omitempty"`
	RailNotices    []RailNotice      `json:"rail_notices,omitempty"`

	Check           Check     `json:"check"`
	Replanned       bool      `json:"replanned,omitempty"`
	Applied         *Request  `json:"applied,omitempty"`
	Options         []Option  `json:"options,omitempty"`
	Warnings        []string  `json:"warnings,omitempty"`
	QueriedAt       time.Time `json:"queried_at"`
	Simulated       bool      `json:"simulated"`
	Direct          []Option  `json:"direct"`
	Transfers       []Option  `json:"transfers"`
	Tour            []Option  `json:"tour"`
	CheckedCities   []string  `json:"checked_cities,omitempty"`
	MissingSegments []string  `json:"missing_segments,omitempty"`
}

const wallTimeLayout = "2006-01-02T15:04"

var localTime = time.FixedZone("CST", 8*60*60)

type route struct {
	stops []City
	via   City
	area  []model.GeoPoint
	days  []time.Time
}

func validate(req Request, draft bool) (route, error) {
	if err := req.Preferences.Validate(); err != nil {
		return route{}, err
	}
	if err := req.validatePathShape(); err != nil {
		return route{}, err
	}
	if req.Mode != ModeDirect && req.Mode != ModeTransfer && req.Mode != ModeTour {
		return route{}, errors.New("请选择查票方式")
	}
	if req.Order != "" && req.Order != "price" && req.Order != "time" && req.Order != "value" {
		return route{}, errors.New("请选择价格或时间排序")
	}
	if req.Mode == ModeTour {
		if len(req.Stopovers) < 1 || len(req.Stopovers) > 3 {
			return route{}, errors.New("请选择 1 到 3 个中途旅游城市")
		}
	} else if len(req.Stopovers) != 0 {
		return route{}, errors.New("中途旅游城市适用于多城行程")
	}
	if req.Mode != ModeTransfer && (len(req.Boundaries) != 0 || req.Via != "" || req.PreferredVia != "" || req.PreferAirRail) {
		return route{}, errors.New("中转城市和边界适用于中转查询")
	}

	path := append([]string{req.Origin}, req.Stopovers...)
	path = append(path, req.Destination)
	seen := make(map[string]bool)
	resolved := route{}
	for _, id := range path {
		city, ok := findCity(id)
		if !ok || seen[id] {
			return route{}, errors.New("请选择不同的有效起点、终点和中途旅游城市")
		}
		seen[id] = true
		resolved.stops = append(resolved.stops, city)
	}

	if req.PreferredVia != "" {
		if _, ok := findCity(req.PreferredVia); !ok || seen[req.PreferredVia] || req.Via != "" {
			return route{}, errors.New("请检查优先中转城市")
		}
	}
	if req.Via != "" {
		city, ok := findCity(req.Via)
		if !ok || seen[req.Via] {
			return route{}, errors.New("必经城市须不同于起点和终点")
		}
		resolved.via = city
	}
	if len(req.Boundaries) != 0 {
		area, err := boundaryArea(req.Origin, req.Destination, req.Boundaries)
		if err != nil {
			return route{}, err
		}
		resolved.area = area
	}
	if req.Transport != "" && req.Transport != Rail && req.Transport != Flight || req.HourValue < 0 || req.HourValue > 10000 {
		return route{}, errors.New("交通方式或时间估值无效")
	}
	for _, t := range []string{req.Earliest, req.Latest} {
		if t != "" {
			if _, err := time.ParseInLocation(wallTimeLayout, t, localTime); err != nil {
				return route{}, errors.New("交通时间无效")
			}
		}
	}
	if req.Latest != "" && req.Earliest != "" && req.Latest < req.Earliest {
		return route{}, errors.New("最晚抵达不能早于出发")
	}
	if len(req.Area) > 0 {
		if req.Mode != ModeTransfer || len(req.Boundaries) > 0 || !model.ValidTransferArea(req.Area) {
			return route{}, errors.New("中转选区无效")
		}
		resolved.area = req.Area
	}
	if len(req.Dates) != len(path)-1 {
		return route{}, errors.New("请为每段交通设置出发日期")
	}
	var previous time.Time
	for i, value := range req.Dates {
		if value == "" && draft {
			continue
		}
		day, err := time.ParseInLocation(time.DateOnly, value, localTime)
		if err != nil {
			return route{}, fmt.Errorf("第 %d 段的出发日期无效", i+1)
		}
		if !previous.IsZero() && day.Before(previous) {
			return route{}, errors.New("后续行程的出发日期不能早于前一段")
		}
		resolved.days = append(resolved.days, day)
		previous = day
	}
	return resolved, nil
}

// boundaryArea uses the selected leg's city centers as opposite vertices.
func boundaryArea(origin, destination string, boundaries []string) ([]model.GeoPoint, error) {
	if len(boundaries) != 2 {
		return nil, errors.New("请选择两个边界城市")
	}
	a, aOK := findCity(origin)
	b, bOK := findCity(destination)
	first, firstOK := findCity(boundaries[0])
	second, secondOK := findCity(boundaries[1])
	if !aOK || !bOK || !firstOK || !secondOK {
		return nil, errors.New("请选择有效的起终点和边界城市")
	}
	area := []model.GeoPoint{a.point(), first.point(), b.point(), second.point()}
	if !model.ValidTransferArea(area) {
		return nil, errors.New("两个边界城市须位于起终点连线的两侧")
	}
	return area, nil
}
