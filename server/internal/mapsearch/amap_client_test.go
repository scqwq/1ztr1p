package mapsearch

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	amap "github.com/minggeorgelei/AMAP-client"
)

func TestAMapClientProviderSearchCities(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v3/geocode/geo" {
			t.Fatalf("path = %s, want /v3/geocode/geo", r.URL.Path)
		}
		if got := r.URL.Query().Get("address"); got != "杭州" {
			t.Fatalf("address = %q, want 杭州", got)
		}
		_, _ = w.Write([]byte(`{"status":"1","geocodes":[{"formatted_address":"浙江省杭州市","adcode":"330100","location":"120.1551,30.2741","level":"市"}]}`))
	}))
	defer server.Close()

	provider := newTestAMapProvider(server.URL, "test-key")
	cities, err := provider.SearchCities("杭州", 8)
	if err != nil {
		t.Fatalf("SearchCities() error = %v", err)
	}
	if len(cities) != 1 {
		t.Fatalf("len(cities) = %d, want 1", len(cities))
	}
	city := cities[0]
	if city.CityID != "330100" || city.Name != "杭州" || city.DisplayName != "浙江省杭州市" {
		t.Fatalf("city = %+v", city)
	}
	if city.Lat == 0 || city.Lng == 0 {
		t.Fatalf("city coordinates not parsed: %+v", city)
	}
	assertNear(t, city.Lat, 30.276429, 0.00001)
	assertNear(t, city.Lng, 120.150406, 0.00001)
}

func TestAMapClientProviderSearchPois(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v5/place/text" {
			t.Fatalf("path = %s, want /v5/place/text", r.URL.Path)
		}
		if got := r.URL.Query().Get("keywords"); got != "西湖" {
			t.Fatalf("keywords = %q, want 西湖", got)
		}
		if got := r.URL.Query().Get("region"); got != "杭州" {
			t.Fatalf("region = %q, want 杭州", got)
		}
		_, _ = w.Write([]byte(`{"status":"1","count":"1","pois":[{"id":"B001","name":"西湖","address":"龙井路1号","location":"120.1430,30.2445","pname":"浙江省","cityname":"杭州市","adname":"西湖区","type":"风景名胜","photos":[{"title":"西湖全景","url":"https://example.com/west-lake.jpg"},{"title":"空图","url":""}]}]}`))
	}))
	defer server.Close()

	provider := newTestAMapProvider(server.URL, "test-key")
	pois, err := provider.SearchPois(PoiSearchRequest{Query: "西湖", CityName: "杭州", Limit: 12})
	if err != nil {
		t.Fatalf("SearchPois() error = %v", err)
	}
	if len(pois) != 1 {
		t.Fatalf("len(pois) = %d, want 1", len(pois))
	}
	poi := pois[0]
	if poi.PoiID != "amap:B001" || poi.Source != SourceAmap || poi.Name != "西湖" || poi.CityName != "杭州市" {
		t.Fatalf("poi = %+v", poi)
	}
	assertNear(t, poi.Lat, 30.246811, 0.00001)
	assertNear(t, poi.Lng, 120.138274, 0.00001)
	if poi.Province != "浙江省" || poi.District != "西湖区" || poi.Category != "风景名胜" {
		t.Fatalf("poi region/category = %+v", poi)
	}
	if len(poi.Photos) != 1 {
		t.Fatalf("len(poi.Photos) = %d, want 1: %+v", len(poi.Photos), poi.Photos)
	}
	if poi.Photos[0].Title != "西湖全景" || poi.Photos[0].URL != "https://example.com/west-lake.jpg" {
		t.Fatalf("poi.Photos[0] = %+v", poi.Photos[0])
	}
}

func TestAMapClientProviderSearchNearby(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v5/place/around" {
			t.Fatalf("path = %s, want /v5/place/around", r.URL.Path)
		}
		if got := r.URL.Query().Get("location"); got != "120.144733,30.237693" {
			t.Fatalf("location = %q", got)
		}
		if got := r.URL.Query().Get("radius"); got != "1800" {
			t.Fatalf("radius = %q, want 1800", got)
		}
		_, _ = w.Write([]byte(`{"status":"1","count":"1","pois":[{"id":"B002","name":"灵隐寺","distance":"300","address":"法云弄1号","location":"120.1012,30.2401","cityname":"杭州市","type":"风景名胜","photos":[{"title":"灵隐寺山门","url":"https://example.com/lingyin.jpg"}]}]}`))
	}))
	defer server.Close()

	provider := newTestAMapProvider(server.URL, "test-key")
	pois, err := provider.SearchNearby(NearbySearchRequest{Lat: 30.24, Lng: 120.14, Radius: 1800, Category: "景点", Limit: 12})
	if err != nil {
		t.Fatalf("SearchNearby() error = %v", err)
	}
	if len(pois) != 1 || pois[0].DistanceMeters != 300 {
		t.Fatalf("pois = %+v", pois)
	}
	if len(pois[0].Photos) != 1 || pois[0].Photos[0].URL != "https://example.com/lingyin.jpg" {
		t.Fatalf("pois[0].Photos = %+v", pois[0].Photos)
	}
	assertNear(t, pois[0].Lat, 30.242373, 0.00001)
	assertNear(t, pois[0].Lng, 120.096395, 0.00001)
}

func TestAMapClientProviderReturnsAPIError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"0","info":"INVALID_USER_KEY","infocode":"10001","pois":[]}`))
	}))
	defer server.Close()

	provider := newTestAMapProvider(server.URL, "test-key")
	_, err := provider.SearchPois(PoiSearchRequest{Query: "西湖", Limit: 12})
	if err == nil || !strings.Contains(err.Error(), "INVALID_USER_KEY") {
		t.Fatalf("SearchPois() error = %v, want INVALID_USER_KEY", err)
	}
}

func TestAMapClientProviderRequiresAPIKey(t *testing.T) {
	t.Parallel()

	provider := newTestAMapProvider("https://example.invalid", "")
	_, err := provider.SearchPois(PoiSearchRequest{Query: "西湖", Limit: 12})
	if err == nil {
		t.Fatal("SearchPois() error = nil, want missing key")
	}
}

func newTestAMapProvider(baseURL string, key string) *AMapClientProvider {
	return &AMapClientProvider{
		client: amap.NewClient(amap.Options{
			Key:     key,
			BaseUrl: baseURL,
		}),
	}
}
