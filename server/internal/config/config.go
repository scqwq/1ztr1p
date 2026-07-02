package config

import (
	"errors"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerAddr string
	OpenAI     OpenAIConfig
	Logging    LoggingConfig
	Database   DatabaseConfig
	Auth       AuthConfig
	Agent      AgentConfig
	ModelScope ModelScopeConfig
}

type OpenAIConfig struct {
	APIKey  string
	Model   string
	BaseURL string
	ByAzure bool
}

type LoggingConfig struct {
	Level      string
	File       string
	MaxSizeMB  int
	MaxBackups int
	MaxAgeDays int
	Compress   bool
}

type DatabaseConfig struct {
	PostgresDSN                      string
	RedisURL                         string
	RedisToolResultTTLMinutes        int
	RedisConversationCacheTTLMinutes int
	RedisConversationCacheMaxEntries int
}

type AuthConfig struct {
	JWTSecret       string
	JWTExpiresHours int
}

type AgentConfig struct {
	JSONOutputTriggerKeyword string
	ToolTimeoutSeconds       int
	ToolMaxAttempts          int
}

type ModelScopeConfig struct {
	Token                 string
	RollingGoKey          string
	RollingGoHotelMCPURL  string
	RollingGoFlightMCPURL string
	VariFlightMCPURL      string
	AmapMCPURL            string
	MCPTimeoutSeconds     int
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
		ServerAddr: ":" + envOrDefault("SERVER_PORT", "8080"),
		OpenAI: OpenAIConfig{
			APIKey:  os.Getenv("OPENAI_API_KEY"),
			Model:   envOrDefault("OPENAI_MODEL", "deepseek-v4-flash"),
			BaseURL: os.Getenv("OPENAI_BASE_URL"),
		},
		Logging: LoggingConfig{
			Level:      envOrDefault("LOG_LEVEL", "info"),
			File:       envOrDefault("LOG_FILE", "logs/server.log"),
			MaxSizeMB:  envIntOrDefault("LOG_MAX_SIZE_MB", 100),
			MaxBackups: envIntOrDefault("LOG_MAX_BACKUPS", 7),
			MaxAgeDays: envIntOrDefault("LOG_MAX_AGE_DAYS", 30),
			Compress:   envBoolOrDefault("LOG_COMPRESS", true),
		},
		Database: DatabaseConfig{
			PostgresDSN:                      os.Getenv("POSTGRES_DSN"),
			RedisURL:                         envOrDefault("REDIS_URL", "redis://127.0.0.1:6379/0"),
			RedisToolResultTTLMinutes:        envIntOrDefault("REDIS_TOOL_RESULT_TTL_MINUTES", 20),
			RedisConversationCacheTTLMinutes: envIntOrDefault("REDIS_CONVERSATION_CACHE_TTL_MINUTES", 20),
			RedisConversationCacheMaxEntries: envIntOrDefault("REDIS_CONVERSATION_CACHE_MAX_ENTRIES", 20),
		},
		Auth: AuthConfig{
			JWTSecret:       os.Getenv("JWT_SECRET"),
			JWTExpiresHours: envIntOrDefault("JWT_EXPIRES_IN_HOURS", 24),
		},
		Agent: AgentConfig{
			JSONOutputTriggerKeyword: envOrDefault("AGENT_JSON_OUTPUT_TRIGGER_KEYWORD", ""),
			ToolTimeoutSeconds:       envIntOrDefault("AGENT_TOOL_TIMEOUT_SECONDS", 5),
			ToolMaxAttempts:          envIntOrDefault("AGENT_TOOL_MAX_ATTEMPTS", 3),
		},
		ModelScope: ModelScopeConfig{
			Token:                 os.Getenv("MODELSCOPE_TOKEN"),
			RollingGoKey:          os.Getenv("ROLLINGGO_KEY"),
			RollingGoHotelMCPURL:  envOrDefault("ROLLINGGO_HOTEL_MCP_URL", "https://mcp.rollinggo.cn/mcp"),
			RollingGoFlightMCPURL: envOrDefault("ROLLINGGO_FLIGHT_MCP_URL", "https://mcp.rollinggo.cn/mcp/flight"),
			VariFlightMCPURL:      envOrDefault("VARIFLIGHT_URL", ""),
			AmapMCPURL:            envOrDefault("AMAP_URL", ""),
			MCPTimeoutSeconds:     envIntOrDefault("MODELSCOPE_MCP_TIMEOUT_SECONDS", 30),
		},
	}

	if cfg.OpenAI.APIKey == "" {
		return Config{}, errors.New("OPENAI_API_KEY is required")
	}
	if cfg.Database.PostgresDSN == "" {
		return Config{}, errors.New("POSTGRES_DSN is required")
	}
	if cfg.Auth.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}

	return cfg, nil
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
