package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/dumbcache/adeo-chat-assistant/internal/agent"
	"github.com/dumbcache/adeo-chat-assistant/internal/api"
	"github.com/dumbcache/adeo-chat-assistant/internal/config"
	"github.com/dumbcache/adeo-chat-assistant/internal/llm"
	"github.com/dumbcache/adeo-chat-assistant/internal/tools"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		slog.Error("Failed to load .env file", "error", err)
	}

	cfg, err := config.Load()
	if err != nil {
		slog.Error("Load config:", "error", err)
		os.Exit(1)

	}
	config.SetLogger(cfg.Environment)
	slog.Info("Application starting", "environment", cfg.Environment)

	if err := run(cfg); err != nil {
		slog.Error("Application failed", "error", err)
		os.Exit(1)
	}
}

func run(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	router, err := tools.NewRouter(ctx, cfg)
	if err != nil {
		return fmt.Errorf("init router: %w", err)
	}
	defer router.Close()

	llmClient := llm.NewOpenAICompatibleClient(
		cfg.LiteLLMBaseURL,
		cfg.LiteLLMAPIKey,
	)

	var llmClientInterface llm.LLM = llmClient

	chatAgent := agent.NewAgent(
		router,
		llmClientInterface,
		cfg.LiteLLMModel,
	)

	if err := api.Run(ctx, cfg.Port, chatAgent); err != nil {
		return fmt.Errorf("run API: %w", err)
	}

	return nil
}
