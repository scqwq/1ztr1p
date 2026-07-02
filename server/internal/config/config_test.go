package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsMCPConfigWithDefaults(t *testing.T) {
	clearConfigEnv(t)
	tmp := t.TempDir()
	writeTestEnv(t, tmp, []byte(`OPENAI_API_KEY=openai-test
POSTGRES_DSN=postgres://user:pass@localhost:5432/db
JWT_SECRET=secret-test
MODELSCOPE_TOKEN=modelscope-test
ROLLINGGO_KEY=rollinggo-test
MODELSCOPE_MCP_TIMEOUT_SECONDS=not-a-number
AMAP_API_KEY=amap-web-test
AGENT_TOOL_TIMEOUT_SECONDS=7
AGENT_TOOL_MAX_ATTEMPTS=4
`))
	withWorkingDir(t, tmp)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ModelScope.Token != "modelscope-test" {
		t.Fatalf("ModelScope.Token = %q, want modelscope-test", cfg.ModelScope.Token)
	}
	if cfg.ModelScope.RollingGoKey != "rollinggo-test" {
		t.Fatalf("RollingGoKey = %q, want rollinggo-test", cfg.ModelScope.RollingGoKey)
	}
	if cfg.ModelScope.RollingGoHotelMCPURL != "https://mcp.rollinggo.cn/mcp" {
		t.Fatalf("RollingGoHotelMCPURL = %q, want default", cfg.ModelScope.RollingGoHotelMCPURL)
	}
	if cfg.ModelScope.RollingGoFlightMCPURL != "https://mcp.rollinggo.cn/mcp/flight" {
		t.Fatalf("RollingGoFlightMCPURL = %q, want default", cfg.ModelScope.RollingGoFlightMCPURL)
	}
	if cfg.ModelScope.VariFlightMCPURL != "" {
		t.Fatalf("VariFlightMCPURL = %q, want empty default", cfg.ModelScope.VariFlightMCPURL)
	}
	if cfg.ModelScope.AmapMCPURL != "" {
		t.Fatalf("AmapMCPURL = %q, want empty default", cfg.ModelScope.AmapMCPURL)
	}
	if cfg.ModelScope.MCPTimeoutSeconds != 30 {
		t.Fatalf("MCPTimeoutSeconds = %d, want 30", cfg.ModelScope.MCPTimeoutSeconds)
	}
	if cfg.Amap.APIKey != "amap-web-test" {
		t.Fatalf("Amap.APIKey = %q, want amap-web-test", cfg.Amap.APIKey)
	}
	if cfg.Agent.ToolTimeoutSeconds != 7 {
		t.Fatalf("ToolTimeoutSeconds = %d, want 7", cfg.Agent.ToolTimeoutSeconds)
	}
	if cfg.Agent.ToolMaxAttempts != 4 {
		t.Fatalf("ToolMaxAttempts = %d, want 4", cfg.Agent.ToolMaxAttempts)
	}
}

func TestLoadReadsMCPOverrides(t *testing.T) {
	clearConfigEnv(t)
	tmp := t.TempDir()
	writeTestEnv(t, tmp, []byte(`OPENAI_API_KEY=openai-test
POSTGRES_DSN=postgres://user:pass@localhost:5432/db
JWT_SECRET=secret-test
MODELSCOPE_TOKEN=modelscope-test
ROLLINGGO_KEY=rollinggo-test
ROLLINGGO_HOTEL_MCP_URL=https://example.com/rollinggo/hotel
ROLLINGGO_FLIGHT_MCP_URL=https://example.com/rollinggo/flight
AMAP_URL=https://example.com/amap/mcp
AMAP_API_KEY=amap-web-key
VARIFLIGHT_URL=https://example.com/variflight/mcp
MODELSCOPE_MCP_TIMEOUT_SECONDS=45
AGENT_TOOL_TIMEOUT_SECONDS=9
AGENT_TOOL_MAX_ATTEMPTS=6
`))
	withWorkingDir(t, tmp)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ModelScope.RollingGoHotelMCPURL != "https://example.com/rollinggo/hotel" {
		t.Fatalf("RollingGoHotelMCPURL = %q", cfg.ModelScope.RollingGoHotelMCPURL)
	}
	if cfg.ModelScope.RollingGoFlightMCPURL != "https://example.com/rollinggo/flight" {
		t.Fatalf("RollingGoFlightMCPURL = %q", cfg.ModelScope.RollingGoFlightMCPURL)
	}
	if cfg.ModelScope.VariFlightMCPURL != "https://example.com/variflight/mcp" {
		t.Fatalf("VariFlightMCPURL = %q", cfg.ModelScope.VariFlightMCPURL)
	}
	if cfg.ModelScope.AmapMCPURL != "https://example.com/amap/mcp" {
		t.Fatalf("AmapMCPURL = %q", cfg.ModelScope.AmapMCPURL)
	}
	if cfg.Amap.APIKey != "amap-web-key" {
		t.Fatalf("Amap.APIKey = %q", cfg.Amap.APIKey)
	}
	if cfg.ModelScope.MCPTimeoutSeconds != 45 {
		t.Fatalf("MCPTimeoutSeconds = %d, want 45", cfg.ModelScope.MCPTimeoutSeconds)
	}
	if cfg.Agent.ToolTimeoutSeconds != 9 {
		t.Fatalf("ToolTimeoutSeconds = %d, want 9", cfg.Agent.ToolTimeoutSeconds)
	}
	if cfg.Agent.ToolMaxAttempts != 6 {
		t.Fatalf("ToolMaxAttempts = %d, want 6", cfg.Agent.ToolMaxAttempts)
	}
}

func writeTestEnv(t *testing.T, dir string, content []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ".env"), content, 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}
}

func withWorkingDir(t *testing.T, dir string) {
	t.Helper()
	original, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(original)
	})
}

func clearConfigEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"OPENAI_API_KEY",
		"POSTGRES_DSN",
		"JWT_SECRET",
		"MODELSCOPE_TOKEN",
		"ROLLINGGO_KEY",
		"ROLLINGGO_HOTEL_MCP_URL",
		"ROLLINGGO_FLIGHT_MCP_URL",
		"AMAP_URL",
		"AMAP_API_KEY",
		"VARIFLIGHT_URL",
		"MODELSCOPE_MCP_TIMEOUT_SECONDS",
		"AGENT_TOOL_TIMEOUT_SECONDS",
		"AGENT_TOOL_MAX_ATTEMPTS",
	}
	original := make(map[string]string, len(keys))
	present := make(map[string]bool, len(keys))
	for _, key := range keys {
		value, ok := os.LookupEnv(key)
		original[key] = value
		present[key] = ok
		_ = os.Unsetenv(key)
	}
	t.Cleanup(func() {
		for _, key := range keys {
			if present[key] {
				_ = os.Setenv(key, original[key])
				continue
			}
			_ = os.Unsetenv(key)
		}
	})
}
