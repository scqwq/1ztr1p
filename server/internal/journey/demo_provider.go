package journey

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

type DemoProvider struct{}
type DemoConnector struct{}

func (DemoProvider) Simulated() bool { return true }

func demoTerminal(city City, mode Transport) Terminal {
	point := city.point()
	label := "高铁站"
	if mode == Flight {
		label = "机场"
		point.Lng += .13
		point.Lat += .09
	}
	return Terminal{
		ID: city.ID + "-" + string(mode), City: city.ID,
		Name: city.Name + label, Point: &point,
	}
}

func (DemoProvider) Search(ctx context.Context, query QuoteQuery) ([]Leg, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	km := distance(query.Origin.point(), query.Destination.point())
	legs := make([]Leg, 0, 8)
	for _, mode := range []Transport{Rail, Flight} {
		hours := []int{6, 10, 14, 18}
		duration := time.Duration(math.Round(km/210*60)+25) * time.Minute
		price := int(math.Round(45+km*.42)) * 100
		if mode == Flight {
			if km < 260 || !query.Origin.airport || !query.Destination.airport {
				continue
			}
			hours = []int{7, 11, 15, 19}
			duration = time.Duration(math.Round(km/665*60)+50) * time.Minute
			price = int(math.Round(190+km*.39)) * 100
		}
		for index, hour := range hours {
			departure := query.Date.Add(time.Duration(hour*60+index*7) * time.Minute)
			legs = append(legs, Leg{
				ID:   fmt.Sprintf("demo-%s-%s-%s-%s-%d", mode, query.Origin.ID, query.Destination.ID, query.Date.Format(time.DateOnly), index),
				Mode: mode, From: demoTerminal(query.Origin, mode), To: demoTerminal(query.Destination, mode),
				Departs: departure, Arrives: departure.Add(duration), FareFen: price + []int{0, 3400, 1800, -1400}[index],
			})
		}
	}
	return legs, nil
}

func (DemoConnector) Connect(ctx context.Context, inbound, outbound Leg) (Connection, error) {
	if err := ctx.Err(); err != nil {
		return Connection{}, err
	}
	connection := Connection{BufferMinutes: 25, Estimated: true}
	if inbound.To.ID != outbound.From.ID {
		connection.TravelMinutes = 55
		if inbound.To.Point != nil && outbound.From.Point != nil {
			connection.TravelMinutes = 20 + int(math.Ceil(distance(*inbound.To.Point, *outbound.From.Point)/28*60))
		}
		connection.FareFen = 2500
	}
	if inbound.Mode == Flight {
		connection.BufferMinutes += 30
	}
	if outbound.Mode == Flight {
		connection.BufferMinutes += 60
	}
	return connection, nil
}

func distance(a, b model.GeoPoint) float64 {
	const rad = math.Pi / 180
	lat := math.Sin((b.Lat - a.Lat) * rad / 2)
	lng := math.Sin((b.Lng - a.Lng) * rad / 2)
	value := lat*lat + math.Cos(a.Lat*rad)*math.Cos(b.Lat*rad)*lng*lng
	return 12742 * math.Asin(math.Sqrt(math.Min(value, 1)))
}
