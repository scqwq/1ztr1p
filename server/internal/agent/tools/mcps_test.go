package tools

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
)

func TestExternalMCPUsesProviderCredentials(t *testing.T) {
	routes := []struct {
		path, tool, bearer, headerKey, queryKey string
	}{
		{path: "/hotel", tool: "hotel_lookup", bearer: "test-hotel-key"},
		{path: "/flight", tool: "flight_lookup", bearer: "test-flight-key"},
		{path: "/variflight", tool: "variflight_lookup", headerKey: "test-variflight-key"},
		{path: "/amap", tool: "amap_lookup", queryKey: "test-amap-key"},
	}
	mux := http.NewServeMux()
	var flightRequests atomic.Int32
	for _, route := range routes {
		backend := mcpserver.NewMCPServer(route.tool, "1.0")
		backend.AddTool(mcp.NewTool(route.tool), func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return mcp.NewToolResultText("ok"), nil
		})
		handler := mcpserver.NewStreamableHTTPServer(backend, mcpserver.WithEndpointPath(route.path))
		mux.HandleFunc(route.path, func(w http.ResponseWriter, req *http.Request) {
			if route.path == "/flight" {
				flightRequests.Add(1)
			}
			bearer := ""
			if route.bearer != "" {
				bearer = "Bearer " + route.bearer
			}
			if req.Header.Get("Authorization") != bearer ||
				req.Header.Get("X-API-Key") != route.headerKey ||
				req.URL.Query().Get("key") != route.queryKey {
				t.Errorf("%s %s received unexpected authentication", req.Method, route.path)
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if route.path == "/amap" && req.URL.Query().Get("profile") != "test" {
				t.Error("AMap request lost an existing query parameter")
			}
			handler.ServeHTTP(w, req)
		})
	}
	testServer := httptest.NewServer(mux)
	t.Cleanup(testServer.Close)
	cfg := config.ExternalMCPConfig{
		RollingGoKey:          "test-hotel-key",
		RollingGoFlightKey:    "test-flight-key",
		RollingGoHotelMCPURL:  testServer.URL + "/hotel",
		RollingGoFlightMCPURL: testServer.URL + "/flight",
		VariFlightMCPURL:      testServer.URL + "/variflight",
		VariFlightAPIKey:      "test-variflight-key",
		AmapMCPURL:            testServer.URL + "/amap?profile=test",
		AmapMapsAPIKey:        "test-amap-key",
		MCPTimeoutSeconds:     5,
	}
	tools, cleanup, err := NewExternalMCPTools(t.Context(), cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	for _, route := range routes {
		if route.path == "/flight" {
			if flightRequests.Load() != 0 || countToolsByName(t, tools, route.tool) != 0 {
				t.Fatal("disabled endpoint contacted")
			}
			continue
		}
		if countToolsByName(t, tools, route.tool) != 1 {
			t.Errorf("%s was not registered", route.tool)
		}
	}
	for _, registered := range tools {
		invokable, ok := registered.(einotool.InvokableTool)
		if !ok {
			t.Fatal("registered MCP tool cannot be invoked")
		}
		reply, err := invokable.InvokableRun(t.Context(), `{}`)
		if err != nil || !strings.Contains(reply, `"text":"ok"`) {
			t.Fatalf("mock MCP tool invocation failed: %v", err)
		}
	}

	previous := flightRequests.Load()
	cfg.RollingGoFlightKey = ""
	tools, cleanup, err = NewExternalMCPTools(t.Context(), cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if countToolsByName(t, tools, "hotel_lookup") != 1 ||
		countToolsByName(t, tools, "flight_lookup") != 0 || flightRequests.Load() != previous {
		t.Fatal("the hotel credential must not be reused on the flight endpoint")
	}
}

func TestExternalMCPLogsHTTPStatusWithoutKey(t *testing.T) {
	const key = "test-key-with-spaces +/="
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Query().Get("key") != key {
			t.Error("AMap key did not survive URL encoding")
		}
		http.Error(w, "MCP endpoint unavailable: "+req.URL.RequestURI(), http.StatusNotFound)
	}))
	t.Cleanup(testServer.Close)
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	catalog, cleanup, err := NewExternalMCPTools(t.Context(), config.ExternalMCPConfig{
		AmapMCPURL:        testServer.URL,
		AmapMapsAPIKey:    key,
		MCPTimeoutSeconds: 5,
	}, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if len(catalog) != 0 || !strings.Contains(logs.String(), "HTTP 404") {
		t.Fatalf("missing the setup status in the log: %s", logs.String())
	}
	if strings.Contains(logs.String(), "test-key-with-spaces") {
		t.Fatal("the log contained the MCP key")
	}
}
