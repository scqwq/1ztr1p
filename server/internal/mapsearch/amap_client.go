package mapsearch

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	amap "github.com/minggeorgelei/AMAP-client"
)

type AMapClientProvider struct {
	client *amap.Client
}

func NewAMapClientProvider(cfg config.AmapConfig) *AMapClientProvider {
	return &AMapClientProvider{
		client: amap.NewClient(amap.Options{
			Key: strings.TrimSpace(cfg.APIKey),
		}),
	}
}

func (p *AMapClientProvider) SearchCities(query string, limit int) ([]City, error) {
	if p == nil || p.client == nil {
		return nil, errors.New("amap provider unavailable")
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	result, err := p.client.Geocode(context.Background(), query)
	if err != nil {
		return nil, err
	}
	lat, lng := parseLocation(result.Location)
	lat, lng = gcj02ToWGS84(lat, lng)
	cityID := strings.TrimSpace(result.Adcode)
	if cityID == "" {
		cityID = query
	}
	name := query
	displayName := strings.TrimSpace(result.FormattedAddress)
	if displayName == "" {
		displayName = query
	}
	return []City{
		{
			CityID:      cityID,
			Name:        name,
			DisplayName: displayName,
			Lat:         lat,
			Lng:         lng,
		},
	}, nil
}

func (p *AMapClientProvider) SearchPois(req PoiSearchRequest) ([]Poi, error) {
	if p == nil || p.client == nil {
		return nil, errors.New("amap provider unavailable")
	}
	resp, err := p.client.Search(context.Background(), amap.SearchRequest{
		Keywords: strings.TrimSpace(req.Query),
		Region:   preferredRegion(req.CityName, req.CityID),
		Limit:    req.Limit,
	})
	if err != nil {
		return nil, err
	}
	return poisFromAMap(resp.POIs, req.Limit, 0, 0), nil
}

func (p *AMapClientProvider) SearchNearby(req NearbySearchRequest) ([]Poi, error) {
	if p == nil || p.client == nil {
		return nil, errors.New("amap provider unavailable")
	}
	amapLat, amapLng := wgs84ToGCJ02(req.Lat, req.Lng)
	resp, err := p.client.NearbySearch(context.Background(), amap.NearbySearchRequest{
		Keywords: strings.TrimSpace(req.Category),
		Location: formatLocation(amapLat, amapLng),
		Radius:   req.Radius,
		Limit:    req.Limit,
	})
	if err != nil {
		return nil, err
	}
	return poisFromAMap(resp.POIs, req.Limit, req.Lat, req.Lng), nil
}

func poisFromAMap(items []amap.POI, limit int, originLat float64, originLng float64) []Poi {
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	results := make([]Poi, 0, len(items))
	for _, item := range items {
		lat, lng := parseLocation(item.Location)
		lat, lng = gcj02ToWGS84(lat, lng)
		id := strings.TrimSpace(item.ID)
		if id == "" {
			id = stablePoiID(item.City, item.Name, item.Address, item.Location)
		}
		distance := parseIntOrZero(item.Distance)
		if distance == 0 && (originLat != 0 || originLng != 0) {
			distance = haversineMeters(originLat, originLng, lat, lng)
		}
		poi := Poi{
			PoiID:          SourceAmap + ":" + id,
			Source:         SourceAmap,
			Name:           strings.TrimSpace(item.Name),
			Address:        strings.TrimSpace(item.Address),
			CityName:       strings.TrimSpace(item.City),
			Category:       strings.TrimSpace(item.Type),
			Province:       strings.TrimSpace(item.Province),
			District:       strings.TrimSpace(item.County),
			Lat:            lat,
			Lng:            lng,
			DistanceMeters: distance,
			Photos:         photosFromAMap(item.Photos),
		}
		if poi.Name == "" {
			continue
		}
		results = append(results, poi)
	}
	return results
}

func photosFromAMap(items []amap.Photo) []PoiPhoto {
	photos := make([]PoiPhoto, 0, len(items))
	for _, item := range items {
		url := strings.TrimSpace(item.URL)
		if url == "" {
			continue
		}
		photos = append(photos, PoiPhoto{
			Title: strings.TrimSpace(item.Title),
			URL:   url,
		})
	}
	return photos
}

func preferredRegion(cityName string, cityID string) string {
	if strings.TrimSpace(cityName) != "" {
		return strings.TrimSpace(cityName)
	}
	return strings.TrimSpace(cityID)
}

func parseIntOrZero(raw string) int {
	value, _ := strconv.Atoi(strings.TrimSpace(raw))
	return value
}

func stablePoiID(parts ...string) string {
	joined := strings.Join(parts, "|")
	sum := sha1.Sum([]byte(joined))
	return hex.EncodeToString(sum[:8])
}
