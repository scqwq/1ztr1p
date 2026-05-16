package tools

import (
	"context"
	"os"
	"testing"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
)

func TestGetWeatherTool(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Logf("Failed to get working directory: %v", err)
	}
	t.Logf("Current working directory: %s", wd)
	config.LoadEnv()
	ctx := context.Background()
	getWeatherTool, err := NewGetWeatherTool()
	if err != nil {
		t.Fatalf("Failed to create GetWeather tool: %v", err)
	}
	result, err := getWeatherTool.InvokableRun(ctx, `{"location": "101070203"}`)
	if err != nil {
		t.Fatalf("Failed to run GetWeather tool: %v", err)
	}
	t.Logf("Weather information: %v", result)
}
