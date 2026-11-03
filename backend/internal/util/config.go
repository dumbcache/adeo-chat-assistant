package util

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Environment       string
	Port              string
	LiteLLMBaseURL    string
	LiteLLMAPIKey     string
	LiteLLMModel      string
	ORDSBaseURL       string
	ORDSOAuthURL      string
	ORDSClientID      string
	ORDSClientSecret  string
	ORDSScope         string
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
		ORDSBaseURL:       os.Getenv("ORDS_BASE_URL"),
		ORDSOAuthURL:      os.Getenv("ORDS_OAUTH_URL"),
		ORDSClientID:      os.Getenv("ORDS_CLIENT_ID"),
		ORDSClientSecret:  os.Getenv("ORDS_CLIENT_SECRET"),
		ORDSScope:         os.Getenv("ORDS_SCOPE"),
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

	required := map[string]string{
		"ORDS_BASE_URL":        cfg.ORDSBaseURL,
		"ORDS_OAUTH_URL":       cfg.ORDSOAuthURL,
		"ORDS_CLIENT_ID":       cfg.ORDSClientID,
		"ORDS_CLIENT_SECRET":   cfg.ORDSClientSecret,
		"OIC_MCP_URL":          cfg.OICMCPURL,
		"OIC_MCP_ACCESS_TOKEN": cfg.OICMCPAccessToken,
	}

	for name, value := range required {
		if value == "" {
			return Config{}, fmt.Errorf("%s is empty", name)
		}
	}

	return cfg, nil
}
