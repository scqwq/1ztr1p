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
ROLLINGGO_KEY=rollinggo-test
MODELSCOPE_MCP_TIMEOUT_SECONDS=not-a-number
AMAP_API_KEY=amap-web-test
AGENT_TOOL_TIMEOUT_SECONDS=7
AGENT_TOOL_MAX_ATTEMPTS=4
COZELOOP_WORKSPACE_ID=workspace-test
COZELOOP_API_TOKEN=token-test
`))
	withWorkingDir(t, tmp)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ExternalMCP.RollingGoKey != "rollinggo-test" {
		t.Fatalf("RollingGoKey = %q, want rollinggo-test", cfg.ExternalMCP.RollingGoKey)
	}
	if cfg.ExternalMCP.RollingGoHotelMCPURL != "https://mcp.rollinggo.cn/mcp" {
		t.Fatalf("RollingGoHotelMCPURL = %q, want default", cfg.ExternalMCP.RollingGoHotelMCPURL)
	}
	if cfg.ExternalMCP.RollingGoFlightMCPURL != "" || cfg.ExternalMCP.RollingGoFlightKey != "" {
		t.Fatal("RollingGo flight must remain unconfigured by default")
	}
	if cfg.ExternalMCP.VariFlightMCPURL != "https://ai.variflight.com/servers/aviation/mcp" {
		t.Fatalf("VariFlightMCPURL = %q, want official default", cfg.ExternalMCP.VariFlightMCPURL)
	}
	if cfg.ExternalMCP.AmapMCPURL != "https://mcp.amap.com/mcp" {
		t.Fatalf("AmapMCPURL = %q, want official default", cfg.ExternalMCP.AmapMCPURL)
	}
	if cfg.ExternalMCP.VariFlightAPIKey != "" || cfg.ExternalMCP.AmapMapsAPIKey != "" {
		t.Fatal("Official MCP keys must remain empty by default")
	}
	if cfg.ExternalMCP.MCPTimeoutSeconds != 30 {
		t.Fatalf("MCPTimeoutSeconds = %d, want 30", cfg.ExternalMCP.MCPTimeoutSeconds)
	}
	if cfg.Amap.APIKey != "amap-web-test" {
		t.Fatalf("Amap.APIKey = %q, want amap-web-test", cfg.Amap.APIKey)
	}
	if cfg.DynamicSkillLoader.Enabled {
		t.Fatal("DynamicSkillLoader.Enabled = true, want false by default")
	}
	if cfg.DynamicSkillLoader.TimeoutMilliseconds != 1200 {
		t.Fatalf("DynamicSkillLoader.TimeoutMilliseconds = %d, want 1200", cfg.DynamicSkillLoader.TimeoutMilliseconds)
	}
	if cfg.Agent.ToolTimeoutSeconds != 7 {
		t.Fatalf("ToolTimeoutSeconds = %d, want 7", cfg.Agent.ToolTimeoutSeconds)
	}
	if cfg.Agent.ToolMaxAttempts != 4 {
		t.Fatalf("ToolMaxAttempts = %d, want 4", cfg.Agent.ToolMaxAttempts)
	}
	if len(cfg.OpenAI.Routes) != 1 {
		t.Fatalf("OpenAI.Routes len = %d, want 1", len(cfg.OpenAI.Routes))
	}
	if cfg.Auth.PublicRegistrationEnabled {
		t.Fatal("public registration must be disabled by default")
	}
	if cfg.CozeLoop.Enabled || cfg.CozeLoop.WorkspaceID != "workspace-test" || cfg.CozeLoop.APIToken != "token-test" {
		t.Fatal("CozeLoop tracing must be disabled by default even when credentials are configured")
	}
	if cfg.OpenAI.RouteTimeoutSeconds != 30 {
		t.Fatalf("RouteTimeoutSeconds = %d, want 30", cfg.OpenAI.RouteTimeoutSeconds)
	}
}

func TestLoadReadsMCPOverrides(t *testing.T) {
	clearConfigEnv(t)
	tmp := t.TempDir()
	writeTestEnv(t, tmp, []byte(`OPENAI_API_KEY=openai-test
POSTGRES_DSN=postgres://user:pass@localhost:5432/db
JWT_SECRET=secret-test
ROLLINGGO_KEY=rollinggo-test
ROLLINGGO_FLIGHT_KEY=rollinggo-flight-test
ROLLINGGO_HOTEL_MCP_URL=https://example.com/rollinggo/hotel
ROLLINGGO_FLIGHT_MCP_URL=https://example.com/rollinggo/flight
AMAP_URL=https://example.com/amap/mcp
AMAP_MAPS_API_KEY=amap-mcp-test
AMAP_API_KEY=amap-web-key
VARIFLIGHT_URL=https://example.com/variflight/mcp
VARIFLIGHT_API_KEY=variflight-test
MCP_TIMEOUT_SECONDS=45
MODELSCOPE_MCP_TIMEOUT_SECONDS=12
AGENT_TOOL_TIMEOUT_SECONDS=9
AGENT_TOOL_MAX_ATTEMPTS=6
OPENAI_FALLBACK_2_API_KEY=fallback2-key
OPENAI_FALLBACK_2_BASE_URL=https://fallback2.example.com/v1
OPENAI_FALLBACK_2_MODEL=fallback2-model
OPENAI_FALLBACK_3_API_KEY=fallback3-key
OPENAI_FALLBACK_3_BASE_URL=https://fallback3.example.com/v1
OPENAI_FALLBACK_3_MODEL=fallback3-model
OPENAI_ROUTE_TIMEOUT_SECONDS=42
DYNAMIC_SKILL_LOADER_ENABLED=true
DYNAMIC_SKILL_LOADER_COMMAND=custom-loader
DYNAMIC_SKILL_LOADER_ARGS=custom-loader --offline
DYNAMIC_SKILL_LOADER_SKILLS_DIR=C:/skills
DYNAMIC_SKILL_LOADER_TIMEOUT_MS=850
DYNAMIC_SKILL_LOADER_TOP_K=2
COZELOOP_TRACE_ENABLED=true
`))
	withWorkingDir(t, tmp)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ExternalMCP.RollingGoHotelMCPURL != "https://example.com/rollinggo/hotel" {
		t.Fatalf("RollingGoHotelMCPURL = %q", cfg.ExternalMCP.RollingGoHotelMCPURL)
	}
	if cfg.ExternalMCP.RollingGoFlightMCPURL != "https://example.com/rollinggo/flight" {
		t.Fatalf("RollingGoFlightMCPURL = %q", cfg.ExternalMCP.RollingGoFlightMCPURL)
	}
	if cfg.ExternalMCP.VariFlightMCPURL != "https://example.com/variflight/mcp" {
		t.Fatalf("VariFlightMCPURL = %q", cfg.ExternalMCP.VariFlightMCPURL)
	}
	if cfg.ExternalMCP.AmapMCPURL != "https://example.com/amap/mcp" {
		t.Fatalf("AmapMCPURL = %q", cfg.ExternalMCP.AmapMCPURL)
	}
	if cfg.ExternalMCP.RollingGoKey != "rollinggo-test" || cfg.ExternalMCP.RollingGoFlightKey != "rollinggo-flight-test" ||
		cfg.ExternalMCP.VariFlightAPIKey != "variflight-test" || cfg.ExternalMCP.AmapMapsAPIKey != "amap-mcp-test" {
		t.Fatal("External MCP credentials did not load from their individual environment variables")
	}
	if cfg.Amap.APIKey != "amap-web-key" {
		t.Fatalf("Amap.APIKey = %q", cfg.Amap.APIKey)
	}
	if cfg.ExternalMCP.MCPTimeoutSeconds != 45 {
		t.Fatalf("MCPTimeoutSeconds = %d, want 45", cfg.ExternalMCP.MCPTimeoutSeconds)
	}
	if cfg.Agent.ToolTimeoutSeconds != 9 {
		t.Fatalf("ToolTimeoutSeconds = %d, want 9", cfg.Agent.ToolTimeoutSeconds)
	}
	if cfg.Agent.ToolMaxAttempts != 6 {
		t.Fatalf("ToolMaxAttempts = %d, want 6", cfg.Agent.ToolMaxAttempts)
	}
	if len(cfg.OpenAI.Routes) != 3 {
		t.Fatalf("OpenAI.Routes len = %d, want 3", len(cfg.OpenAI.Routes))
	}
	if cfg.OpenAI.Routes[1].APIKey != "fallback2-key" {
		t.Fatalf("fallback2 APIKey = %q", cfg.OpenAI.Routes[1].APIKey)
	}
	if cfg.OpenAI.Routes[2].Model != "fallback3-model" {
		t.Fatalf("fallback3 Model = %q", cfg.OpenAI.Routes[2].Model)
	}
	if cfg.OpenAI.RouteTimeoutSeconds != 42 {
		t.Fatalf("RouteTimeoutSeconds = %d, want 42", cfg.OpenAI.RouteTimeoutSeconds)
	}
	if !cfg.DynamicSkillLoader.Enabled || cfg.DynamicSkillLoader.Command != "custom-loader" || cfg.DynamicSkillLoader.TopK != 2 {
		t.Fatalf("DynamicSkillLoader = %#v, want configured values", cfg.DynamicSkillLoader)
	}
	if cfg.DynamicSkillLoader.TimeoutMilliseconds != 850 || cfg.DynamicSkillLoader.SkillsDir != "C:/skills" {
		t.Fatalf("DynamicSkillLoader = %#v, want configured timeout and skills dir", cfg.DynamicSkillLoader)
	}
	if !cfg.CozeLoop.Enabled {
		t.Fatal("COZELOOP_TRACE_ENABLED=true must enable CozeLoop tracing")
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
		"OPENAI_MODEL",
		"OPENAI_BASE_URL",
		"OPENAI_FALLBACK_2_API_KEY",
		"OPENAI_FALLBACK_2_BASE_URL",
		"OPENAI_FALLBACK_2_MODEL",
		"OPENAI_FALLBACK_3_API_KEY",
		"OPENAI_FALLBACK_3_BASE_URL",
		"OPENAI_FALLBACK_3_MODEL",
		"OPENAI_ROUTE_TIMEOUT_SECONDS",
		"POSTGRES_DSN",
		"JWT_SECRET",
		"PUBLIC_REGISTRATION_ENABLED",
		"COZELOOP_TRACE_ENABLED",
		"COZELOOP_WORKSPACE_ID",
		"COZELOOP_API_TOKEN",
		"ROLLINGGO_KEY",
		"ROLLINGGO_FLIGHT_KEY",
		"ROLLINGGO_HOTEL_MCP_URL",
		"ROLLINGGO_FLIGHT_MCP_URL",
		"AMAP_URL",
		"AMAP_MAPS_API_KEY",
		"AMAP_API_KEY",
		"VARIFLIGHT_URL",
		"VARIFLIGHT_API_KEY",
		"MCP_TIMEOUT_SECONDS",
		"MODELSCOPE_MCP_TIMEOUT_SECONDS",
		"AGENT_TOOL_TIMEOUT_SECONDS",
		"AGENT_TOOL_MAX_ATTEMPTS",
		"DYNAMIC_SKILL_LOADER_ENABLED",
		"DYNAMIC_SKILL_LOADER_COMMAND",
		"DYNAMIC_SKILL_LOADER_ARGS",
		"DYNAMIC_SKILL_LOADER_SKILLS_DIR",
		"DYNAMIC_SKILL_LOADER_TIMEOUT_MS",
		"DYNAMIC_SKILL_LOADER_TOP_K",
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
