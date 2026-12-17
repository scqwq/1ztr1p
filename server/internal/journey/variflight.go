package journey

import (
	"context"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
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
	Tax, Oilfee                                                                                *json.Number
	Stopflag                                                                                   int
	Cabins                                                                                     []struct {
		Classname string
		Seatnum   int
		Price     float64
	}
}

// City codes are query keys, airport codes identify the actual terminals.
var metroAirports = map[string][]string{
	"BJS": {"PEK", "PKX"}, "SHA": {"SHA", "PVG"}, "CTU": {"CTU", "TFU"}, "SIA": {"XIY"}, "TPE": {"TSA", "TPE"},
}

func serves(query, city, airport string) bool {
	if len(airport) != 3 {
		return false
	}
	if airports, ok := metroAirports[query]; ok {
		return slices.Contains(airports, airport)
	}
	return airport == query || city == query
}
func validFee(v float64) bool { return v >= 0 && v <= 1000000 }
func flightTime(v int64) time.Time {
	if v > 1e12 {
		return time.UnixMilli(v).In(localTime)
	}
	return time.Unix(v, 0).In(localTime)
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
		Data []json.RawMessage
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
	names := make(map[string]struct{})
	state, _ := ctx.Value(sourceKey{}).(*sourceState)
	if state != nil {
		state.mu.Lock()
		state.stats.FlightRows += len(payload.Data)
		state.countRows(q, len(payload.Data))
		state.mu.Unlock()
	}
	for _, raw := range payload.Data {
		var f vfFlight
		if err := json.Unmarshal(raw, &f); err != nil {
			continue
		}
		if !serves(a, f.Depcitycode, f.Flightdepcode) || !serves(b, f.Arrcitycode, f.Flightarrcode) || f.Stopflag != 0 || f.Tax == nil || f.Oilfee == nil {
			continue
		}
		tax, e1 := f.Tax.Float64()
		oil, e2 := f.Oilfee.Float64()
		dep, arr := flightTime(f.Flightdeptimeplandate), flightTime(f.Flightarrtimeplandate)
		if e1 != nil || e2 != nil || !validFee(tax) || !validFee(oil) || dep.IsZero() || !arr.After(dep) {
			continue
		}
		offered := false
		var preferred *seatQuote
		best := 0.
		seat := ""
		for _, c := range f.Cabins {
			if c.Seatnum <= 0 || c.Price <= 0 || c.Price > 1000000 {
				continue
			}
			offered = true
			addSeatName(names, c.Classname)
			if !state.acceptsSeat(q, c.Classname) {
				continue
			}
			preferred = state.prefer(preferred, c.Classname, int(math.Round(c.Price*100)))
			if best == 0 || c.Price < best {
				best = c.Price
				seat = c.Classname
			}
		}
		if best == 0 {
			if offered && state != nil {
				state.mu.Lock()
				state.stats.Filtered++
				state.stats.SeatFiltered++
				state.mu.Unlock()
			}
			continue
		}
		baseFen := int(math.Round(best * 100))
		taxFen := int(math.Round(tax * 100))
		fuelFen := int(math.Round(oil * 100))
		if preferred != nil {
			preferred.fareFen += taxFen + fuelFen
		}
		result = append(result, Leg{preferred: preferred,
			ID: f.Flightno, Mode: Flight, Source: "飞常准", Seat: seat,
			BaseFareFen: &baseFen, TaxFen: &taxFen, FuelFeeFen: &fuelFen,
			FareFen: baseFen + taxFen + fuelFen,
			From:    Terminal{ID: f.Flightdepcode, Name: f.Depaptcname, City: q.Origin.ID, Point: airportPoints[f.Flightdepcode]},
			To:      Terminal{ID: f.Flightarrcode, Name: f.Arraptcname, City: q.Destination.ID, Point: airportPoints[f.Flightarrcode]},
			Departs: dep, Arrives: arr})
	}
	state.recordSeats(Flight, names)
	return result, nil
}
