package mapsearch

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/model"
)

func (s *Service) ForAPIKey(key string) *Service {
	if strings.TrimSpace(key) == "" {
		return s
	}
	return NewService(NewAMapClientProvider(config.AmapConfig{APIKey: key}), nil, nil)
}

func (s *Service) StationPoint(ctx context.Context, name string) (model.GeoPoint, bool) {
	stationName := func(value string) string { return strings.TrimSuffix(strings.TrimSpace(value), "站") }
	if s == nil || stationName(name) == "" {
		return model.GeoPoint{}, false
	}
	response, err := s.SearchPois(ctx, PoiSearchRequest{Query: name, Limit: 12})
	if err != nil {
		return model.GeoPoint{}, false
	}
	var found *model.GeoPoint
	for _, poi := range response.Pois {
		if stationName(poi.Name) != stationName(name) || !(strings.Contains(poi.Category, "火车站") || strings.Contains(poi.Category, "铁路")) {
			continue
		}
		p := model.GeoPoint{Lat: poi.Lat, Lng: poi.Lng}
		if !p.Valid() || (p.Lat == 0 && p.Lng == 0) {
			continue
		}
		if found != nil && (math.Abs(found.Lat-p.Lat) > 0.005 || math.Abs(found.Lng-p.Lng) > 0.005) {
			return model.GeoPoint{}, false
		}
		found = &p
	}
	if found == nil {
		return model.GeoPoint{}, false
	}
	return *found, true
}

const (
	cityCacheTTL   = 24 * time.Hour
	poiCacheTTL    = 10 * time.Minute
	detailCacheTTL = 15 * time.Minute
)

type Service struct {
	cityProvider CityProvider
	amapProvider PoiProvider
	cache        Cache
	memory       *memoryDetailCache
	logger       *slog.Logger
}

func NewService(amapProvider interface {
	CityProvider
	PoiProvider
}, cache Cache, logger *slog.Logger) *Service {
	return &Service{
		cityProvider: amapProvider,
		amapProvider: amapProvider,
		cache:        cache,
		memory:       newMemoryDetailCache(),
		logger:       logger,
	}
}

func (s *Service) SearchCities(ctx context.Context, query string) (CitySearchResponse, error) {
	key := strings.ToLower(strings.TrimSpace(query))
	if key == "" {
		return CitySearchResponse{Cities: []City{}, SourceStatus: map[string]SourceStatus{}}, nil
	}
	if s.cache != nil {
		if cached, err := s.cache.GetCities(ctx, key); err == nil && cached != nil {
			return *cached, nil
		}
	}

	response := CitySearchResponse{
		Cities: []City{},
		SourceStatus: map[string]SourceStatus{
			SourceAmap: {Enabled: s.cityProvider != nil},
		},
	}
	if s.cityProvider == nil {
		response.SourceStatus[SourceAmap] = SourceStatus{Enabled: false, Success: false, Message: "amap provider unavailable"}
		return response, errors.New("city provider unavailable")
	}
	results, err := s.cityProvider.SearchCities(query, 8)
	status := response.SourceStatus[SourceAmap]
	status.Enabled = true
	status.Success = err == nil
	status.Message = sourceStatusMessage(err)
	response.SourceStatus[SourceAmap] = status
	if err != nil {
		return response, err
	}
	response.Cities = dedupeCities(results)
	if s.cache != nil {
		_ = s.cache.SetCities(ctx, key, response, cityCacheTTL)
	}
	return response, nil
}

func (s *Service) SearchPois(ctx context.Context, req PoiSearchRequest) (PoiSearchResponse, error) {
	cacheKey := cacheKey(strings.ToLower(strings.TrimSpace(req.Query)), "|", strings.TrimSpace(req.CityID), "|", strings.TrimSpace(req.CityName))
	if s.cache != nil {
		if cached, err := s.cache.GetPois(ctx, cacheKey); err == nil && cached != nil {
			return *cached, nil
		}
	}
	response := s.searchPoisLive(ctx, req)
	if len(response.Pois) == 0 && allSourcesFailed(response.SourceStatus) {
		return response, errors.New("poi providers unavailable")
	}
	if s.cache != nil {
		_ = s.cache.SetPois(ctx, cacheKey, response, poiCacheTTL)
	}
	return response, nil
}

func (s *Service) SearchNearby(ctx context.Context, req NearbySearchRequest) (PoiSearchResponse, error) {
	cacheKey := cacheKey(strconv.FormatFloat(req.Lat, 'f', 4, 64), "|", strconv.FormatFloat(req.Lng, 'f', 4, 64), "|", req.Radius, "|", strings.ToLower(strings.TrimSpace(req.Category)))
	if s.cache != nil {
		if cached, err := s.cache.GetPois(ctx, cacheKey); err == nil && cached != nil {
			return *cached, nil
		}
	}
	response := PoiSearchResponse{
		Pois: []Poi{},
		SourceStatus: map[string]SourceStatus{
			SourceAmap: {Enabled: s.amapProvider != nil},
		},
	}
	if s.amapProvider == nil {
		response.SourceStatus[SourceAmap] = SourceStatus{Enabled: false, Success: false, Message: "amap provider unavailable"}
		return response, errors.New("amap provider unavailable")
	}
	results, err := s.amapProvider.SearchNearby(req)
	response.SourceStatus[SourceAmap] = SourceStatus{
		Enabled: true,
		Success: err == nil,
		Message: sourceStatusMessage(err),
	}
	if err != nil {
		return response, err
	}
	response.Pois = rankAndDedupePois(req.Category, req.Lat, req.Lng, append([]Poi(nil), results...))
	s.cachePois(ctx, response.Pois)
	if s.cache != nil {
		_ = s.cache.SetPois(ctx, cacheKey, response, poiCacheTTL)
	}
	return response, nil
}

func (s *Service) GetPoiDetail(ctx context.Context, poiID string) (*Poi, error) {
	if strings.TrimSpace(poiID) == "" {
		return nil, errors.New("poi_id is empty")
	}
	if s.cache != nil {
		if cached, err := s.cache.GetPoi(ctx, poiID); err == nil && cached != nil {
			return cached, nil
		}
	}
	if poi, ok := s.memory.Get(poiID); ok {
		return poi, nil
	}
	return nil, errors.New("poi detail not found in cache")
}

func (s *Service) searchPoisLive(ctx context.Context, req PoiSearchRequest) PoiSearchResponse {
	response := PoiSearchResponse{
		Pois: []Poi{},
		SourceStatus: map[string]SourceStatus{
			SourceAmap: {Enabled: s.amapProvider != nil},
		},
	}
	lat, lng := cityCenterFromReq(req)
	collected := make([]Poi, 0, 16)

	if s.amapProvider != nil {
		pois, err := s.amapProvider.SearchPois(req)
		response.SourceStatus[SourceAmap] = SourceStatus{
			Enabled: true,
			Success: err == nil,
			Message: sourceStatusMessage(err),
		}
		if err == nil {
			collected = append(collected, pois...)
		}
	}

	response.Pois = rankAndDedupePois(req.Query, lat, lng, collected)
	s.cachePois(ctx, response.Pois)
	return response
}

func (s *Service) cachePois(ctx context.Context, pois []Poi) {
	for _, poi := range pois {
		s.cachePoi(ctx, poi)
	}
}

func (s *Service) cachePoi(ctx context.Context, poi Poi) {
	s.memory.Set(poi, detailCacheTTL)
	if s.cache != nil {
		_ = s.cache.SetPoi(ctx, poi, detailCacheTTL)
	}
}

func dedupeCities(in []City) []City {
	out := make([]City, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, city := range in {
		key := strings.ToLower(strings.TrimSpace(city.CityID) + "|" + strings.TrimSpace(city.Name))
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, city)
	}
	return out
}

func rankAndDedupePois(query string, lat float64, lng float64, in []Poi) []Poi {
	out := make([]Poi, 0, len(in))
	queryLower := strings.ToLower(strings.TrimSpace(query))
	for _, poi := range in {
		poi.Name = strings.TrimSpace(poi.Name)
		poi.Address = strings.TrimSpace(poi.Address)
		poi.CityName = strings.TrimSpace(poi.CityName)
		poi.Category = strings.TrimSpace(poi.Category)
		poi.Score = 0
		if poi.Name == "" {
			continue
		}
		if strings.EqualFold(poi.Name, query) {
			poi.Score += 100
		} else if strings.Contains(strings.ToLower(poi.Name), queryLower) {
			poi.Score += 60
		}
		if poi.Source == SourceAmap {
			poi.Score += 20
		}
		if lat != 0 || lng != 0 {
			poi.DistanceMeters = haversineMeters(lat, lng, poi.Lat, poi.Lng)
			poi.Score += max(0, 30-(poi.DistanceMeters/1000))
		}
		out = append(out, poi)
	}

	sort.SliceStable(out, func(i int, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		if out[i].DistanceMeters != out[j].DistanceMeters {
			return out[i].DistanceMeters < out[j].DistanceMeters
		}
		if out[i].Source != out[j].Source {
			return out[i].Source == SourceAmap
		}
		return out[i].Name < out[j].Name
	})

	deduped := make([]Poi, 0, len(out))
	seen := make(map[string]struct{}, len(out))
	for _, poi := range out {
		key := poiDedupKey(poi)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		deduped = append(deduped, poi)
	}
	return deduped
}

func poiDedupKey(poi Poi) string {
	latBucket := int(poi.Lat * 1000)
	lngBucket := int(poi.Lng * 1000)
	address := normalizeText(poi.Address)
	return strings.Join([]string{
		normalizeText(poi.Name),
		address,
		strconv.Itoa(latBucket),
		strconv.Itoa(lngBucket),
	}, "|")
}

func normalizeText(raw string) string {
	replacer := strings.NewReplacer(" ", "", "·", "", "-", "", "_", "", "（", "", "）", "", "(", "", ")", "", ",", "", "，", "")
	return strings.ToLower(replacer.Replace(strings.TrimSpace(raw)))
}

func cityCenterFromReq(req PoiSearchRequest) (float64, float64) {
	parts := strings.Split(req.CityID, "@")
	if len(parts) == 3 && parts[0] == "coord" {
		lat, _ := strconv.ParseFloat(parts[1], 64)
		lng, _ := strconv.ParseFloat(parts[2], 64)
		return lat, lng
	}
	return 0, 0
}

func allSourcesFailed(status map[string]SourceStatus) bool {
	for _, item := range status {
		if item.Success {
			return false
		}
	}
	return true
}
