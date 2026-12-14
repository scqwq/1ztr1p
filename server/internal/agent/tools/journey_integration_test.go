package tools

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
	"github.com/aimmetal-tech/1ztrip/server/internal/mapsearch"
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
	places := mapsearch.NewService(mapsearch.NewAMapClientProvider(cfg.Amap), mapsearch.NewCache(nil), slog.New(slog.NewTextHandler(io.Discard, nil)))
	planner := journey.NewPlanner(journey.NewMCPProvider(catalog), journey.LiveConnector{Places: places})
	date := time.Now().In(time.FixedZone("CST", 8*3600)).AddDate(0, 0, 2).Format(time.DateOnly)
	routes := [][2]string{{"beijing", "shanghai"}}
	if os.Getenv("LIVE_JOURNEY_MATRIX") == "1" {
		routes = append(routes, [2]string{"beijing", "nanning"}, [2]string{"changsha", "nanning"}, [2]string{"dalian", "beijing"}, [2]string{"dalian", "shanghai"}, [2]string{"chengdu", "beijing"})
	}
	for _, route := range routes {
		start := time.Now()
		result, err := planner.Search(ctx, journey.Request{Mode: journey.ModeDirect, Origin: route[0], Destination: route[1], Dates: []string{date}})
		if err != nil {
			t.Fatal(err)
		}
		planner.Publish(1, &result)
		for category, total := range result.Counts {
			for n := 1; (n-1)*10 < total; n++ {
				page, err := planner.Page(1, journey.PageRequest{Snapshot: result.Snapshot, Category: category, Page: n})
				if err != nil {
					t.Fatal(err)
				}
				for _, offer := range page.Options {
					if len(offer.Legs) != 1 || string(offer.Legs[0].Mode) != category {
						t.Fatalf("wrong mode on %s page %d", category, n)
					}
					leg := offer.Legs[0]
					if leg.Mode == journey.Flight && (leg.BaseFareFen == nil || leg.TaxFen == nil || leg.FuelFeeFen == nil ||
						*leg.BaseFareFen+*leg.TaxFen+*leg.FuelFeeFen != offer.FareFen) {
						t.Fatalf("inconsistent flight breakdown on page %d", n)
					}
				}
			}
		}
		t.Logf("%s %v rows=%+v categories=%v recommendations=%d elapsed=%v warnings=%v", date, route, result.Stats, result.Counts, len(result.Options), time.Since(start), result.Warnings)
		if result.Simulated || route[0] == "beijing" && route[1] == "shanghai" && (result.Counts["rail"] == 0 || result.Counts["flight"] == 0) || route[0] == "dalian" && result.Counts["flight"] == 0 {
			t.Errorf("missing verified quotes for %v", route)
		}
	}
	if os.Getenv("LIVE_JOURNEY_TRANSFER") == "1" {
		ctx, cancel := context.WithTimeout(ctx, journey.SearchTimeout)
		defer cancel()
		start := time.Now()
		r, err := planner.Search(ctx, journey.Request{Origin: "beijing", Destination: "nanning", Mode: journey.ModeTransfer, Via: "changsha", Dates: []string{date}})
		if err != nil {
			t.Fatal(err)
		}
		planner.Publish(1, &r)
		t.Logf("via Changsha %s stats=%+v categories=%v elapsed=%v warnings=%v", date, r.Stats, r.Counts, time.Since(start), r.Warnings)
	}
}
