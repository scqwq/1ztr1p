package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	qweather "github.com/aimmetal-tech/qweather-api/go"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

var qweatherHTTPClient = &http.Client{}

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
	return requestQWeather(ctx, "/geo/v2/city/lookup", params.CityName)
}

func GetWeather(ctx context.Context, params QWeatherParams) (map[string]any, error) {
	return requestQWeather(ctx, "/v7/weather/now", params.Location)
}

func GetWeatherForecast(ctx context.Context, params WeatherReport) (map[string]any, error) {
	days := strings.TrimSpace(params.Days)
	if days == "" {
		days = "3d"
	} else if !strings.HasSuffix(days, "d") {
		days += "d"
	}
	switch days {
	case "3d", "7d", "10d", "15d", "30d":
		return requestQWeather(ctx, "/v7/weather/"+days, params.Location)
	default:
		return nil, errors.New("QWeather forecast days must be 3d, 7d, 10d, 15d, or 30d")
	}
}

func requestQWeather(ctx context.Context, path, location string) (map[string]any, error) {
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
	}
	host := strings.TrimSpace(os.Getenv("QWEATHER_API_HOST"))
	endpoint, err := url.Parse("https://" + host)
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.Path != "" || endpoint.RawQuery != "" || endpoint.ForceQuery || endpoint.Fragment != "" {
		return nil, errors.New("QWEATHER_API_HOST must be set to a hostname without a scheme or path")
	}
	endpoint.Path = path
	endpoint.RawQuery = url.Values{"location": {location}}.Encode()

	// Keep the SDK signer. Its HTTP helpers can terminate the process on provider errors.
	token, err := qweather.QWeatherJWT()
	if err != nil {
		return nil, fmt.Errorf("sign QWeather request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("build QWeather request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := qweatherHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send QWeather request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("QWeather returned HTTP %d", resp.StatusCode)
	}
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode QWeather response: %w", err)
	}
	if code, _ := result["code"].(string); code != "200" {
		return nil, fmt.Errorf("QWeather returned API code %q, expected 200", code)
	}
	return result, nil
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
