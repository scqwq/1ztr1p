package tools

import (
	"context"

	qweather "github.com/aimmetal-tech/qweather-api/go"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

type CitySearchParams struct {
	CityName string `json:"city_name" jsonschema:"required" jsonschema_description:"Name of the city to get information about"`
}

type QWeatherParams struct {
	Location string `json:"location" jsonschema:"required" jsonschema_description:"Location ID for the place"`
}

type WeatherReport struct {
	Location string `json:"location" jsonschema:"required" jsonschema_description:"Location ID for the place"`
	Days     string `json:"days" jsonschema:"required" jsonschema_description:"Number of days for the weather forecast, e.g., 3d for 3 days, 7d for 7 days"`
}

func CitySearch(ctx context.Context, params CitySearchParams) (map[string]any, error) {
	return qweather.CitySearch(params.CityName)
}

func GetWeather(ctx context.Context, params QWeatherParams) (map[string]any, error) {
	return qweather.RealTimeWeather(params.Location)
}

func GetWeatherForecast(ctx context.Context, params WeatherReport) (map[string]any, error) {
	return qweather.WeatherReport(params.Location, params.Days)
}

func NewCityInfoTool() (tool.InvokableTool, error) {
	return utils.InferTool(
		"city-search",
		"Search city information based on city name",
		CitySearch,
	)
}

func NewGetWeatherTool() (tool.InvokableTool, error) {
	return utils.InferTool(
		"get-weather",
		"Get weather information based on location",
		GetWeather,
	)
}

func NewWeatherForecastTool() (tool.InvokableTool, error) {
	return utils.InferTool(
		"weather-forecast",
		"Get weather forecast information based on location and days",
		GetWeatherForecast,
	)
}
