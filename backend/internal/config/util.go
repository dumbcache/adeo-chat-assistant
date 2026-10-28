package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
)

type Config struct {
	Environment       string
	Port              string
	LiteLLMBaseURL    string
	LiteLLMAPIKey     string
	LiteLLMModel      string
	OICMCPURL         string
	OICMCPAccessToken string
}

func Load() (Config, error) {
	cfg := Config{
		Environment:       os.Getenv("ADEO_CHAT_ASSISTANT_ENVIRONMENT"),
		Port:              os.Getenv("ADEO_CHAT_ASSISTANT_PORT"),
		LiteLLMBaseURL:    os.Getenv("LITELLM_BASE_URL"),
		LiteLLMAPIKey:     os.Getenv("LITELLM_API_KEY"),
		LiteLLMModel:      os.Getenv("LITELLM_MODEL"),
		OICMCPURL:         os.Getenv("OIC_MCP_URL"),
		OICMCPAccessToken: os.Getenv("OIC_MCP_ACCESS_TOKEN"),
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf(
			"ADEO_CHAT_ASSISTANT_PORT must be between 1 and 65535",
		)
	}

	if cfg.OICMCPURL == "" {
		return Config{}, fmt.Errorf("OIC_MCP_URL is empty")
	}

	if cfg.OICMCPAccessToken == "" {
		return Config{}, fmt.Errorf("OIC_MCP_ACCESS_TOKEN is empty")
	}

	return cfg, nil
}

func SetLogger(environment string) {

	var level slog.Level

	switch environment {
	case "dev", "development", "test":
		level = slog.LevelDebug
	case "prod", "production":
		level = slog.LevelWarn
	default:
		level = slog.LevelInfo

	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	}))

	slog.SetDefault(logger)

}
