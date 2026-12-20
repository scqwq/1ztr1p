package config

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerAddr               string
	OpenAI                   OpenAIConfig
	ModelConfigEncryptionKey string
	Logging                  LoggingConfig
	CozeLoop                 CozeLoopConfig
	Database                 DatabaseConfig
	Auth                     AuthConfig
	Agent                    AgentConfig
	DynamicSkillLoader       DynamicSkillLoaderConfig
	ExternalMCP              ExternalMCPConfig
	Amap                     AmapConfig
}

type OpenAIRouteConfig struct {
	Name    string
	APIKey  string
	Model   string
	BaseURL string
	ByAzure bool
}

type OpenAIConfig struct {
	Routes              []OpenAIRouteConfig
	RouteTimeoutSeconds int
}

type LoggingConfig struct {
	Level      string
	File       string
	MaxSizeMB  int
	MaxBackups int
	MaxAgeDays int
	Compress   bool
}

type CozeLoopConfig struct {
	Enabled     bool
	WorkspaceID string
	APIToken    string
}

type DatabaseConfig struct {
	PostgresDSN                      string
	RedisURL                         string
	RedisToolResultTTLMinutes        int
	RedisConversationCacheTTLMinutes int
	RedisConversationCacheMaxEntries int
}

type AuthConfig struct {
	JWTSecret                 string
	JWTExpiresHours           int
	PublicRegistrationEnabled bool
}

type AgentConfig struct {
	ToolTimeoutSeconds              int
	ToolMaxAttempts                 int
	AsyncPhaseSummaryTimeoutSeconds int
	AsyncProgressPersistIntervalMS  int
}

// DynamicSkillLoaderConfig controls the optional MCP-backed Jev skill router.
// The loader is intentionally optional: routing falls back to the configured
// chat model whenever it is disabled, unavailable, or exceeds its timeout.
type DynamicSkillLoaderConfig struct {
	Enabled             bool
	Command             string
	Arguments           string
	SkillsDir           string
	TimeoutMilliseconds int
	TopK                int
}

type ExternalMCPConfig struct {
	RollingGoKey          string
	RollingGoFlightKey    string // Reserved for configuration compatibility. No active adapter.
	RollingGoHotelMCPURL  string
	RollingGoFlightMCPURL string
	VariFlightMCPURL      string
	VariFlightAPIKey      string
	AmapMCPURL            string
	AmapMapsAPIKey        string
	MCPTimeoutSeconds     int
}

type AmapConfig struct {
	APIKey string
}

func Load() (Config, error) {
	// try to load .env from parent dir first, if not found, load from current dir
	err := godotenv.Load("../.env")
	if err != nil {
		//
		err = godotenv.Load()
		if err != nil {
			return Config{}, errors.New("failed to load .env file")
		}
	}

	cfg := Config{
		ModelConfigEncryptionKey: os.Getenv("MODEL_CONFIG_ENCRYPTION_KEY"),
		ServerAddr:               ":" + envOrDefault("SERVER_PORT", "8080"),
		OpenAI: OpenAIConfig{
			Routes: []OpenAIRouteConfig{
				{
					Name:    "primary",
					APIKey:  os.Getenv("OPENAI_API_KEY"),
					Model:   envOrDefault("OPENAI_MODEL", "deepseek-v4-flash"),
					BaseURL: os.Getenv("OPENAI_BASE_URL"),
				},
				{
					Name:    "fallback_2",
					APIKey:  os.Getenv("OPENAI_FALLBACK_2_API_KEY"),
					Model:   os.Getenv("OPENAI_FALLBACK_2_MODEL"),
					BaseURL: os.Getenv("OPENAI_FALLBACK_2_BASE_URL"),
				},
				{
					Name:    "fallback_3",
					APIKey:  os.Getenv("OPENAI_FALLBACK_3_API_KEY"),
					Model:   os.Getenv("OPENAI_FALLBACK_3_MODEL"),
					BaseURL: os.Getenv("OPENAI_FALLBACK_3_BASE_URL"),
				},
			},
			RouteTimeoutSeconds: envIntOrDefault("OPENAI_ROUTE_TIMEOUT_SECONDS", 30),
		},
		Logging: LoggingConfig{
			Level:      envOrDefault("LOG_LEVEL", "info"),
			File:       envOrDefault("LOG_FILE", "logs/server.log"),
			MaxSizeMB:  envIntOrDefault("LOG_MAX_SIZE_MB", 100),
			MaxBackups: envIntOrDefault("LOG_MAX_BACKUPS", 7),
			MaxAgeDays: envIntOrDefault("LOG_MAX_AGE_DAYS", 30),
			Compress:   envBoolOrDefault("LOG_COMPRESS", true),
		},
		CozeLoop: CozeLoopConfig{
			Enabled:     envBoolOrDefault("COZELOOP_TRACE_ENABLED", false),
			WorkspaceID: strings.TrimSpace(os.Getenv("COZELOOP_WORKSPACE_ID")),
			APIToken:    strings.TrimSpace(os.Getenv("COZELOOP_API_TOKEN")),
		},
		Database: DatabaseConfig{
			PostgresDSN:                      os.Getenv("POSTGRES_DSN"),
			RedisURL:                         os.Getenv("REDIS_URL"),
			RedisToolResultTTLMinutes:        envIntOrDefault("REDIS_TOOL_RESULT_TTL_MINUTES", 20),
			RedisConversationCacheTTLMinutes: envIntOrDefault("REDIS_CONVERSATION_CACHE_TTL_MINUTES", 20),
			RedisConversationCacheMaxEntries: envIntOrDefault("REDIS_CONVERSATION_CACHE_MAX_ENTRIES", 20),
		},
		Auth: AuthConfig{
			JWTSecret:                 os.Getenv("JWT_SECRET"),
			JWTExpiresHours:           envIntOrDefault("JWT_EXPIRES_IN_HOURS", 24),
			PublicRegistrationEnabled: envBoolOrDefault("PUBLIC_REGISTRATION_ENABLED", false),
		},
		Agent: AgentConfig{
			ToolTimeoutSeconds:              envIntOrDefault("AGENT_TOOL_TIMEOUT_SECONDS", 5),
			ToolMaxAttempts:                 envIntOrDefault("AGENT_TOOL_MAX_ATTEMPTS", 3),
			AsyncPhaseSummaryTimeoutSeconds: envIntOrDefault("ASYNC_PHASE_SUMMARY_TIMEOUT_SECONDS", 8),
			AsyncProgressPersistIntervalMS:  envIntOrDefault("ASYNC_PROGRESS_PERSIST_INTERVAL_MS", 750),
		},
		DynamicSkillLoader: DynamicSkillLoaderConfig{
			Enabled:             envBoolOrDefault("DYNAMIC_SKILL_LOADER_ENABLED", false),
			Command:             envOrDefault("DYNAMIC_SKILL_LOADER_COMMAND", "uvx"),
			Arguments:           envOrDefault("DYNAMIC_SKILL_LOADER_ARGS", "dynamic-skill-loader"),
			SkillsDir:           envOrDefault("DYNAMIC_SKILL_LOADER_SKILLS_DIR", "./internal/agent/skills/eino/skills"),
			TimeoutMilliseconds: envIntOrDefault("DYNAMIC_SKILL_LOADER_TIMEOUT_MS", 1200),
			TopK:                envIntOrDefault("DYNAMIC_SKILL_LOADER_TOP_K", 1),
		},
		ExternalMCP: ExternalMCPConfig{
			RollingGoKey:          os.Getenv("ROLLINGGO_KEY"),
			RollingGoFlightKey:    os.Getenv("ROLLINGGO_FLIGHT_KEY"),
			RollingGoHotelMCPURL:  envOrDefault("ROLLINGGO_HOTEL_MCP_URL", "https://mcp.rollinggo.cn/mcp"),
			RollingGoFlightMCPURL: os.Getenv("ROLLINGGO_FLIGHT_MCP_URL"),
			VariFlightMCPURL:      envOrDefault("VARIFLIGHT_URL", "https://ai.variflight.com/servers/aviation/mcp"),
			VariFlightAPIKey:      os.Getenv("VARIFLIGHT_API_KEY"),
			AmapMCPURL:            envOrDefault("AMAP_URL", "https://mcp.amap.com/mcp"),
			AmapMapsAPIKey:        os.Getenv("AMAP_MAPS_API_KEY"),
			MCPTimeoutSeconds:     envIntOrDefault("MCP_TIMEOUT_SECONDS", envIntOrDefault("MODELSCOPE_MCP_TIMEOUT_SECONDS", 30)),
		},
		Amap: AmapConfig{
			APIKey: os.Getenv("AMAP_API_KEY"),
		},
	}

	cfg.OpenAI.Routes = normalizeOpenAIRoutes(cfg.OpenAI.Routes)
	if cfg.Database.PostgresDSN == "" {
		return Config{}, errors.New("POSTGRES_DSN is required")
	}
	if cfg.Auth.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}

	return cfg, nil
}

func normalizeOpenAIRoutes(routes []OpenAIRouteConfig) []OpenAIRouteConfig {
	out := make([]OpenAIRouteConfig, 0, len(routes))
	for _, route := range routes {
		if route.APIKey == "" {
			continue
		}
		if route.Model == "" {
			route.Model = "deepseek-v4-flash"
		}
		out = append(out, route)
	}
	return out
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envIntOrDefault(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func envBoolOrDefault(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envIntAllowZeroOrDefault(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return fallback
	}
	return parsed
}
