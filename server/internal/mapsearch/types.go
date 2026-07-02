package mapsearch

import "strings"

const (
	SourceAmap = "amap"
)

type City struct {
	CityID      string  `json:"city_id"`
	Name        string  `json:"name"`
	DisplayName string  `json:"display_name"`
	Province    string  `json:"province"`
	District    string  `json:"district"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
}

type Poi struct {
	PoiID          string     `json:"poi_id"`
	Source         string     `json:"source"`
	Name           string     `json:"name"`
	Address        string     `json:"address"`
	CityName       string     `json:"city_name"`
	Category       string     `json:"category"`
	Lat            float64    `json:"lat"`
	Lng            float64    `json:"lng"`
	DistanceMeters int        `json:"distance_meters,omitempty"`
	Score          int        `json:"score,omitempty"`
	Province       string     `json:"province,omitempty"`
	District       string     `json:"district,omitempty"`
	Photos         []PoiPhoto `json:"photos,omitempty"`
}

type PoiPhoto struct {
	Title string `json:"title,omitempty"`
	URL   string `json:"url"`
}

type SourceStatus struct {
	Enabled bool   `json:"enabled"`
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

type CitySearchResponse struct {
	Cities       []City                  `json:"cities"`
	Partial      bool                    `json:"partial"`
	SourceStatus map[string]SourceStatus `json:"source_status"`
}

type PoiSearchResponse struct {
	Pois         []Poi                   `json:"pois"`
	Partial      bool                    `json:"partial"`
	SourceStatus map[string]SourceStatus `json:"source_status"`
}

type CityProvider interface {
	SearchCities(query string, limit int) ([]City, error)
}

type PoiProvider interface {
	SearchPois(req PoiSearchRequest) ([]Poi, error)
	SearchNearby(req NearbySearchRequest) ([]Poi, error)
}

type PoiSearchRequest struct {
	Query    string
	CityID   string
	CityName string
	Limit    int
}

type NearbySearchRequest struct {
	Lat      float64
	Lng      float64
	Radius   int
	Category string
	Limit    int
}

func sourceStatusMessage(err error) string {
	if err == nil {
		return ""
	}
	return strings.TrimSpace(err.Error())
}
