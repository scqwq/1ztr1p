package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/mapsearch"
	"github.com/gin-gonic/gin"
)

func TestMapHandlerSearchCities(t *testing.T) {
	t.Parallel()

	service := mapsearch.NewService(
		fakePoiProvider{},
		nil,
		nil,
	)
	handler := NewMapHandler(service)

	router := gin.New()
	router.GET("/app/map/cities/search", handler.SearchCities())

	req := httptest.NewRequest(http.MethodGet, "/app/map/cities/search?q=%E6%9D%AD%E5%B7%9E", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}

	var body struct {
		ErrCode int `json:"errcode"`
		Data    struct {
			Cities []mapsearch.City `json:"cities"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	if body.ErrCode != 0 {
		t.Fatalf("errcode = %d, want 0", body.ErrCode)
	}
	if len(body.Data.Cities) != 1 || body.Data.Cities[0].Name != "杭州" {
		t.Fatalf("cities = %+v", body.Data.Cities)
	}
}

func TestMapHandlerSearchPois(t *testing.T) {
	t.Parallel()

	service := mapsearch.NewService(fakePoiProvider{}, nil, nil)
	handler := NewMapHandler(service)

	router := gin.New()
	router.GET("/app/map/pois/search", handler.SearchPois())

	req := httptest.NewRequest(http.MethodGet, "/app/map/pois/search?q=%E8%A5%BF%E6%B9%96&city_name=%E6%9D%AD%E5%B7%9E", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}

	var body struct {
		ErrCode int `json:"errcode"`
		Data    struct {
			Pois []mapsearch.Poi `json:"pois"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	if len(body.Data.Pois) != 1 || body.Data.Pois[0].Name != "西湖" {
		t.Fatalf("pois = %+v", body.Data.Pois)
	}
}

func TestMapHandlerSearchNearby(t *testing.T) {
	t.Parallel()

	service := mapsearch.NewService(fakePoiProvider{}, nil, nil)
	handler := NewMapHandler(service)

	router := gin.New()
	router.GET("/app/map/pois/nearby", handler.SearchNearby())

	req := httptest.NewRequest(http.MethodGet, "/app/map/pois/nearby?lat=30.24&lng=120.14&radius=1800&category=%E6%99%AF%E7%82%B9", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}

	var body apiresponse.Body
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	if body.ErrCode != 0 {
		t.Fatalf("errcode = %d, want 0", body.ErrCode)
	}
}

func (fakePoiProvider) SearchCities(query string, limit int) ([]mapsearch.City, error) {
	return []mapsearch.City{
		{
			CityID:      "coord@30.2460@120.1406",
			Name:        "杭州",
			DisplayName: "浙江省 · 杭州市",
			Province:    "浙江省",
			District:    "西湖区",
			Lat:         30.2460,
			Lng:         120.1406,
		},
	}, nil
}

type fakePoiProvider struct{}

func (fakePoiProvider) SearchPois(req mapsearch.PoiSearchRequest) ([]mapsearch.Poi, error) {
	return []mapsearch.Poi{
		{
			PoiID:    "amap:west_lake",
			Source:   "amap",
			Name:     "西湖",
			Address:  "杭州市西湖区龙井路1号",
			CityName: "杭州",
			Category: "景点",
			Lat:      30.2445,
			Lng:      120.1430,
		},
	}, nil
}

func (fakePoiProvider) SearchNearby(req mapsearch.NearbySearchRequest) ([]mapsearch.Poi, error) {
	return []mapsearch.Poi{
		{
			PoiID:          "amap:west_lake",
			Source:         "amap",
			Name:           "西湖",
			Address:        "杭州市西湖区龙井路1号",
			CityName:       "杭州",
			Category:       "景点",
			Lat:            30.2445,
			Lng:            120.1430,
			DistanceMeters: 2100,
		},
	}, nil
}

func TestMapHandlerSearchNearbyRejectsInvalidRadius(t *testing.T) {
	t.Parallel()

	service := mapsearch.NewService(fakePoiProvider{}, nil, nil)
	handler := NewMapHandler(service)

	router := gin.New()
	router.GET("/app/map/pois/nearby", handler.SearchNearby())

	req := httptest.NewRequest(http.MethodGet, "/app/map/pois/nearby?lat=30.24&lng=120.14&radius=-1", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
}

var _ = context.Background
