package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/cloudwego/eino/components/tool"
)

func TestLiveJourneySources(t *testing.T) {
	if os.Getenv("LIVE_JOURNEY_INTEGRATION") != "1" {
		t.Skip("enable live ticket source queries explicitly")
	}
	t.Chdir(filepath.Join("..", "..", ".."))
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	var catalog []tool.BaseTool
	rail, cleanup, err := New12306MCPTools(ctx)
	if err != nil {
		t.Log("rail source unavailable")
	} else {
		defer cleanup()
		catalog = append(catalog, rail...)
	}
	cfg.ExternalMCP.RollingGoKey = ""
	cfg.ExternalMCP.AmapMapsAPIKey = ""
	ext, closeExternal, err := NewExternalMCPTools(ctx, cfg.ExternalMCP, nil)
	if err != nil {
		t.Fatal("external source initialization failed")
	}
	defer closeExternal()
	catalog = append(catalog, ext...)
	planner := journey.NewPlanner(journey.NewMCPProvider(catalog), journey.LiveConnector{})
	date := time.Now().In(time.FixedZone("CST", 8*3600)).AddDate(0, 0, 2).Format(time.DateOnly)
	result, err := planner.Search(ctx, journey.Request{Mode: journey.ModeDirect, Origin: "beijing", Destination: "shanghai", Dates: []string{date}})
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]int{}
	for _, o := range result.Direct {
		for _, l := range o.Legs {
			sources[l.Source]++
		}
	}
	t.Logf("verified quotes by source: %v; source messages: %v", sources, result.Warnings)
	if result.Simulated || sources["12306"] == 0 || sources["飞常准"]+sources["RollingGo"] == 0 {
		t.Fatal("expected both rail and flight quotes for the integration route")
	}
}
