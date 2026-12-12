package journey

import (
	"context"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

//go:embed airports.csv
var airportData string
var airportPoints = loadAirportPoints()

func loadAirportPoints() map[string]*model.GeoPoint {
	rows, err := csv.NewReader(strings.NewReader(airportData)).ReadAll()
	if err != nil {
		panic(err)
	}
	points := make(map[string]*model.GeoPoint, len(rows))
	for _, r := range rows {
		lng, err := strconv.ParseFloat(r[1], 64)
		if err != nil {
			panic(err)
		}
		lat, err := strconv.ParseFloat(r[2], 64)
		if err != nil {
			panic(err)
		}
		points[r[0]] = &model.GeoPoint{Lng: lng, Lat: lat}
	}
	return points
}

// The hosted MCP prefixes its Python-style dictionary with "Flight prices:".
// Decode only the literal tokens; the provider response is never executed.
func fareJSON(raw string) ([]byte, error) {
	raw = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "Flight prices:"))
	if json.Valid([]byte(raw)) {
		return []byte(raw), nil
	}
	var out strings.Builder
	for len(raw) > 0 {
		quote := raw[0]
		if quote == '\'' || quote == '"' {
			raw = raw[1:]
			var word strings.Builder
			for len(raw) > 0 && raw[0] != quote {
				r, _, tail, err := strconv.UnquoteChar(raw, quote)
				if err != nil {
					return nil, err
				}
				word.WriteRune(r)
				raw = tail
			}
			if len(raw) == 0 {
				return nil, errors.New("invalid quoted fare field")
			}
			quoted, _ := json.Marshal(word.String())
			out.Write(quoted)
			raw = raw[1:]
			continue
		}
		switch {
		case strings.HasPrefix(raw, "None"):
			out.WriteString("null")
			raw = raw[4:]
		case strings.HasPrefix(raw, "False"):
			out.WriteString("false")
			raw = raw[5:]
		case strings.HasPrefix(raw, "True"):
			out.WriteString("true")
			raw = raw[4:]
		default:
			out.WriteByte(raw[0])
			raw = raw[1:]
		}
	}
	return []byte(out.String()), nil
}

type vfFlight struct {
	Flightno, Flightdepcode, Flightarrcode, Depaptcname, Arraptcname, Depcitycode, Arrcitycode string
	Flightdeptimeplandate, Flightarrtimeplandate                                               int64
	Tax, Oilfee                                                                                *string
	Stopflag                                                                                   int
	Cabins                                                                                     []struct {
		Classname string
		Seatnum   int
		Price     float64
	}
}

func (p *MCPProvider) variFlight(ctx context.Context, q QuoteQuery) ([]Leg, error) {
	a, b := q.Origin.iata, q.Destination.iata
	if a == "" && b == "" {
		return nil, fmt.Errorf("%s和%s暂无直飞机场代码", q.Origin.Name, q.Destination.Name)
	}
	if a == "" {
		return nil, fmt.Errorf("%s暂无直飞机场代码", q.Origin.Name)
	}
	if b == "" {
		return nil, fmt.Errorf("%s暂无直飞机场代码", q.Destination.Name)
	}
	parts, err := p.texts(ctx, "getFlightPriceByCities", map[string]string{"dep_city": a, "arr_city": b, "dep_date": q.Date.Format(time.DateOnly)})
	if err != nil {
		return nil, err
	}
	var payload struct {
		Code int
		Data []vfFlight
	}
	ok := false
	for _, part := range parts {
		data, e := fareJSON(part.Text)
		if e == nil && json.Unmarshal(data, &payload) == nil && payload.Code == 200 {
			ok = true
			break
		}
	}
	if !ok {
		return nil, errors.New("飞常准未返回可核验的报价")
	}
	var result []Leg
	for _, f := range payload.Data {
		if (f.Depcitycode != a && f.Flightdepcode != a) || (f.Arrcitycode != b && f.Flightarrcode != b) || f.Stopflag != 0 || f.Tax == nil || f.Oilfee == nil {
			continue
		}
		tax, e1 := strconv.ParseFloat(*f.Tax, 64)
		oil, e2 := strconv.ParseFloat(*f.Oilfee, 64)
		if e1 != nil || e2 != nil || tax < 0 || oil < 0 {
			continue
		}
		state, _ := ctx.Value(sourceKey{}).(*sourceState)
		best := 0.
		seat := ""
		for _, c := range f.Cabins {
			if (state == nil || seatAllowed(state.seats, c.Classname)) && c.Seatnum > 0 && c.Price > 0 && (best == 0 || c.Price < best) {
				best = c.Price
				seat = c.Classname
			}
		}
		if best == 0 {
			continue
		}
		result = append(result, Leg{ID: f.Flightno, Mode: Flight, Source: "飞常准", Seat: seat, FareFen: int(math.Round((best + tax + oil) * 100)),
			From:    Terminal{ID: f.Flightdepcode, Name: f.Depaptcname, City: q.Origin.ID, Point: airportPoints[f.Flightdepcode]},
			To:      Terminal{ID: f.Flightarrcode, Name: f.Arraptcname, City: q.Destination.ID, Point: airportPoints[f.Flightarrcode]},
			Departs: time.Unix(f.Flightdeptimeplandate, 0).In(localTime), Arrives: time.Unix(f.Flightarrtimeplandate, 0).In(localTime)})
	}
	return result, nil
}
