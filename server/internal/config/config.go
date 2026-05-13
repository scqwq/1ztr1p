package config

import (
	"errors"
	"os"
)

type Config struct {
	ServerAddr string
	OpenAI     OpenAIConfig
}

type OpenAIConfig struct {
	APIKey  string
	Model   string
	BaseURL string
	ByAzure bool
}

func Load() (Config, error) {
	cfg := Config{
		ServerAddr: envOrDefault("SERVER_ADDR", ":8080"),
		OpenAI: OpenAIConfig{
			APIKey:  os.Getenv("OPENAI_API_KEY"),
			Model:   envOrDefault("OPENAI_MODEL", "gpt-4o-mini"),
			BaseURL: os.Getenv("OPENAI_BASE_URL"),
			ByAzure: os.Getenv("OPENAI_BY_AZURE") == "true",
		},
	}

	if cfg.OpenAI.APIKey == "" {
		return Config{}, errors.New("OPENAI_API_KEY is required")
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
