package journey

import (
	_ "embed"
	"encoding/csv"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

type City struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Lng     float64 `json:"lng"`
	Lat     float64 `json:"lat"`
	hub     int
	iata    string
	pinyin  string
	airport bool
}

// Embedded city centers are used only for map selection and hub shortlisting.
// Source: AreaCity-JsSpider-StatsGov 2025.251231.260403 (MIT).
//
//go:embed cities.csv
var cityData string

var cities = loadCities()

func loadCities() []City {
	rows, err := csv.NewReader(strings.NewReader(cityData)).ReadAll()
	if err != nil {
		panic(err)
	}
	list := make([]City, 0, len(rows))
	for _, r := range rows {
		lng, err := strconv.ParseFloat(r[2], 64)
		if err != nil {
			panic(err)
		}
		lat, err := strconv.ParseFloat(r[3], 64)
		if err != nil {
			panic(err)
		}
		hub := 0
		if r[4] == "1" {
			hub = 3
		} else if slices.Contains([]string{"深圳", "徐州", "株洲", "蚌埠", "衡阳", "洛阳", "襄阳", "商丘", "青岛", "厦门", "宁波", "苏州", "无锡", "大连"}, r[1]) {
			hub = 2
		}
		list = append(list, City{ID: r[0], Name: r[1], Lng: lng, Lat: lat, hub: hub, airport: r[6] != "", pinyin: r[5], iata: r[6]})
	}
	return list
}

func Cities() []City { return slices.Clone(cities) }

func findCity(id string) (City, bool) {
	for _, city := range cities {
		if city.ID == id {
			return city, true
		}
	}
	return City{}, false
}

func (c City) point() model.GeoPoint {
	return model.GeoPoint{Lng: c.Lng, Lat: c.Lat}
}

func CityNames(ids []string) []string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if city, ok := findCity(id); ok {
			names = append(names, city.Name)
		}
	}
	return names
}

func titleFor(req Request) string {
	path := []string{req.Origin}
	if req.Mode == ModeTour {
		path = append(path, req.Stopovers...)
	} else if req.Via != "" {
		path = append(path, req.Via)
	}
	path = append(path, req.Destination)
	return strings.Join(CityNames(path), " → ")
}

func distance(a, b model.GeoPoint) float64 {
	const rad = math.Pi / 180
	lat := math.Sin((b.Lat - a.Lat) * rad / 2)
	lng := math.Sin((b.Lng - a.Lng) * rad / 2)
	value := lat*lat + math.Cos(a.Lat*rad)*math.Cos(b.Lat*rad)*lng*lng
	return 12742 * math.Asin(math.Sqrt(math.Min(value, 1)))
}
