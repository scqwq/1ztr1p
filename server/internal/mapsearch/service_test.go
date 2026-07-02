package mapsearch

import (
	"context"
	"testing"
)

func TestServiceUsesOnlyAmapSourceStatus(t *testing.T) {
	t.Parallel()

	service := NewService(fakeAMapProvider{}, nil, nil)

	poiResp, err := service.SearchPois(context.Background(), PoiSearchRequest{
		Query:    "西湖",
		CityName: "杭州",
		Limit:    12,
	})
	if err != nil {
		t.Fatalf("SearchPois() error = %v", err)
	}
	assertOnlyAmapSourceStatus(t, poiResp.SourceStatus)

	nearbyResp, err := service.SearchNearby(context.Background(), NearbySearchRequest{
		Lat:      30.24,
		Lng:      120.14,
		Radius:   1500,
		Category: "景点",
		Limit:    12,
	})
	if err != nil {
		t.Fatalf("SearchNearby() error = %v", err)
	}
	assertOnlyAmapSourceStatus(t, nearbyResp.SourceStatus)
}

func TestServiceGetPoiDetailUsesSearchCacheOnly(t *testing.T) {
	t.Parallel()

	service := NewService(fakeAMapProvider{}, nil, nil)

	if _, err := service.GetPoiDetail(context.Background(), "amap:B001"); err == nil {
		t.Fatal("GetPoiDetail() error = nil before cache population")
	}

	if _, err := service.SearchPois(context.Background(), PoiSearchRequest{Query: "西湖", Limit: 12}); err != nil {
		t.Fatalf("SearchPois() error = %v", err)
	}
	poi, err := service.GetPoiDetail(context.Background(), "amap:B001")
	if err != nil {
		t.Fatalf("GetPoiDetail() error = %v", err)
	}
	if poi.Name != "西湖" {
		t.Fatalf("poi.Name = %q, want 西湖", poi.Name)
	}
	if len(poi.Photos) != 1 || poi.Photos[0].URL != "https://example.com/west-lake.jpg" {
		t.Fatalf("poi.Photos = %+v", poi.Photos)
	}
}

func assertOnlyAmapSourceStatus(t *testing.T, status map[string]SourceStatus) {
	t.Helper()
	if len(status) != 1 {
		t.Fatalf("len(source_status) = %d, want 1: %+v", len(status), status)
	}
	item, ok := status[SourceAmap]
	if !ok {
		t.Fatalf("source_status missing amap: %+v", status)
	}
	if !item.Enabled || !item.Success {
		t.Fatalf("source_status.amap = %+v, want enabled success", item)
	}
}

type fakeAMapProvider struct{}

func (fakeAMapProvider) SearchCities(query string, limit int) ([]City, error) {
	return []City{{CityID: "330100", Name: query, DisplayName: "浙江省杭州市", Lat: 30.2741, Lng: 120.1551}}, nil
}

func (fakeAMapProvider) SearchPois(req PoiSearchRequest) ([]Poi, error) {
	return []Poi{
		{
			PoiID:    "amap:B001",
			Source:   SourceAmap,
			Name:     "西湖",
			Address:  "龙井路1号",
			CityName: "杭州市",
			Category: "风景名胜",
			Lat:      30.2445,
			Lng:      120.1430,
			Photos:   []PoiPhoto{{Title: "西湖全景", URL: "https://example.com/west-lake.jpg"}},
		},
	}, nil
}

func (fakeAMapProvider) SearchNearby(req NearbySearchRequest) ([]Poi, error) {
	return []Poi{
		{
			PoiID:          "amap:B002",
			Source:         SourceAmap,
			Name:           "灵隐寺",
			Address:        "法云弄1号",
			CityName:       "杭州市",
			Category:       "风景名胜",
			Lat:            30.2401,
			Lng:            120.1012,
			DistanceMeters: 300,
		},
	}, nil
}
