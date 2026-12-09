package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	apiresponse "github.com/aimmetal-tech/1ztrip/server/internal/api/response"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/mapsearch"
	"github.com/aimmetal-tech/1ztrip/server/internal/middleware"
	"github.com/gin-gonic/gin"
)

type MapHandler struct {
	service *mapsearch.Service
}

func NewMapHandler(service *mapsearch.Service) *MapHandler {
	return &MapHandler{service: service}
}

func (h *MapHandler) SearchCities() gin.HandlerFunc {
	return func(c *gin.Context) {
		query := strings.TrimSpace(c.Query("q"))
		if query == "" {
			apiresponse.Error(c, constants.CodeMissingRequiredParameter)
			return
		}
		response, err := h.service.ForAPIKey(c.GetHeader(middleware.WebMapKeyHeader)).SearchCities(c.Request.Context(), query)
		if err != nil && len(response.Cities) == 0 {
			apiresponse.ErrorWithMessage(c, constants.CodeThirdPartyServiceError, "城市搜索暂不可用")
			return
		}
		apiresponse.Success(c, http.StatusOK, response)
	}
}

func (h *MapHandler) SearchPois() gin.HandlerFunc {
	return func(c *gin.Context) {
		query := strings.TrimSpace(c.Query("q"))
		if query == "" {
			apiresponse.Error(c, constants.CodeMissingRequiredParameter)
			return
		}
		req := mapsearch.PoiSearchRequest{
			Query:    query,
			CityID:   strings.TrimSpace(c.Query("city_id")),
			CityName: strings.TrimSpace(c.Query("city_name")),
			Limit:    12,
		}
		response, err := h.service.ForAPIKey(c.GetHeader(middleware.WebMapKeyHeader)).SearchPois(c.Request.Context(), req)
		if err != nil && len(response.Pois) == 0 {
			apiresponse.ErrorWithMessage(c, constants.CodeThirdPartyServiceError, "地点搜索暂不可用")
			return
		}
		apiresponse.Success(c, http.StatusOK, response)
	}
}

func (h *MapHandler) SearchNearby() gin.HandlerFunc {
	return func(c *gin.Context) {
		lat, err := parseRequiredFloat(c.Query("lat"))
		if err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInvalidParameterFormat, err.Error())
			return
		}
		lng, err := parseRequiredFloat(c.Query("lng"))
		if err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeInvalidParameterFormat, err.Error())
			return
		}
		radius := 1500
		if raw := strings.TrimSpace(c.Query("radius")); raw != "" {
			radius, err = strconv.Atoi(raw)
			if err != nil || radius <= 0 || radius > 50000 {
				apiresponse.ErrorWithMessage(c, constants.CodeInvalidParameterFormat, "radius must be between 1 and 50000")
				return
			}
		}
		req := mapsearch.NearbySearchRequest{
			Lat:      lat,
			Lng:      lng,
			Radius:   radius,
			Category: strings.TrimSpace(c.Query("category")),
			Limit:    12,
		}
		response, err := h.service.ForAPIKey(c.GetHeader(middleware.WebMapKeyHeader)).SearchNearby(c.Request.Context(), req)
		if err != nil && len(response.Pois) == 0 {
			apiresponse.ErrorWithMessage(c, constants.CodeThirdPartyServiceError, "附近地点搜索暂不可用")
			return
		}
		apiresponse.Success(c, http.StatusOK, response)
	}
}

func (h *MapHandler) GetPoiDetail() gin.HandlerFunc {
	return func(c *gin.Context) {
		poiID := strings.TrimSpace(c.Param("poi_id"))
		if poiID == "" {
			apiresponse.Error(c, constants.CodeMissingRequiredParameter)
			return
		}
		poi, err := h.service.GetPoiDetail(c.Request.Context(), poiID)
		if err != nil {
			apiresponse.ErrorWithMessage(c, constants.CodeThirdPartyServiceError, err.Error())
			return
		}
		apiresponse.Success(c, http.StatusOK, poi)
	}
}

func parseRequiredFloat(raw string) (float64, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, errors.New("missing coordinate")
	}
	return strconv.ParseFloat(value, 64)
}
