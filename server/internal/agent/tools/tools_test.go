package tools

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/tool"
)

func TestQWeatherToolsContinueAfterProviderFailure(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("QWEATHER_PRIVATE_KEY", string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})))
	t.Setenv("QWEATHER_PROJECT_ID", "test-project")
	t.Setenv("QWEATHER_CREDENTIAL_ID", "test-credential")

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			t.Error("expected an authenticated GET to QWeather")
		}
		switch r.URL.Query().Get("location") {
		case "http-failure":
			w.WriteHeader(http.StatusServiceUnavailable)
		case "api-failure":
			fmt.Fprint(w, `{"code":"429"}`)
		case "bad-json":
			fmt.Fprint(w, `this is not JSON`)
		default:
			json.NewEncoder(w).Encode(map[string]string{
				"code": "200", "endpoint": r.URL.Path, "location": r.URL.Query().Get("location"),
			})
		}
	}))
	t.Cleanup(server.Close)
	client := qweatherHTTPClient
	qweatherHTTPClient = server.Client()
	t.Cleanup(func() { qweatherHTTPClient = client })
	t.Setenv("QWEATHER_API_HOST", strings.TrimPrefix(server.URL, "https://"))

	forecast, err := NewWeatherForecastTool()
	if err != nil {
		t.Fatal(err)
	}
	wrappedForecast := wrapToolErrorRecordTool(forecast, nil).(tool.InvokableTool)
	for _, tc := range []struct {
		location, message string
	}{
		{"http-failure", "HTTP 503"},
		{"api-failure", `API code "429"`},
		{"bad-json", "decode QWeather response"},
	} {
		t.Run(tc.location, func(t *testing.T) {
			result, err := wrappedForecast.InvokableRun(t.Context(), fmt.Sprintf(`{"location":%q,"days":"3d"}`, tc.location))
			if err != nil {
				t.Fatal(err)
			}
			var observation toolErrorRecord
			if err := json.Unmarshal([]byte(result), &observation); err != nil {
				t.Fatal(err)
			}
			if observation.OK || observation.ToolName != "weather-forecast" || !strings.Contains(observation.Message, tc.message) {
				t.Fatalf("unexpected tool observation: %s", result)
			}
		})
	}

	t.Run("transport-failure", func(t *testing.T) {
		plainServer := httptest.NewServer(http.NotFoundHandler())
		t.Cleanup(plainServer.Close)
		t.Setenv("QWEATHER_API_HOST", strings.TrimPrefix(plainServer.URL, "http://"))
		_, err := GetWeatherForecast(t.Context(), WeatherReport{Location: "101200101", Days: "3d"})
		if err == nil || !strings.Contains(err.Error(), "send QWeather request") {
			t.Fatalf("expected HTTPS transport error, got %v", err)
		}
	})

	t.Run("signing-failure", func(t *testing.T) {
		t.Setenv("QWEATHER_PRIVATE_KEY", "invalid PEM")
		_, err := CitySearch(t.Context(), CitySearchParams{CityName: "Wuhan"})
		if err == nil || !strings.Contains(err.Error(), "sign QWeather request") {
			t.Fatalf("expected signing error, got %v", err)
		}
	})

	for _, tc := range []struct {
		newTool              func() (tool.InvokableTool, error)
		args, path, location string
	}{
		{NewCityInfoTool, `{"city_name":"武汉"}`, "/geo/v2/city/lookup", "武汉"},
		{NewGetWeatherTool, `{"location":"101200101"}`, "/v7/weather/now", "101200101"},
		{NewWeatherForecastTool, `{"location":"101200101","days":"3"}`, "/v7/weather/3d", "101200101"},
	} {
		weatherTool, err := tc.newTool()
		if err != nil {
			t.Fatal(err)
		}
		result, err := weatherTool.InvokableRun(t.Context(), tc.args)
		if err != nil {
			t.Fatal(err)
		}
		var response map[string]string
		if err := json.Unmarshal([]byte(result), &response); err != nil {
			t.Fatal(err)
		}
		if response["endpoint"] != tc.path || response["location"] != tc.location || response["code"] != "200" {
			t.Fatalf("unexpected result for %s: %s", tc.path, result)
		}
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := GetWeather(ctx, QWeatherParams{Location: "101200101"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected request cancellation, got %v", err)
	}
}
