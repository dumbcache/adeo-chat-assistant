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
	"github.com/dumbcache/adeo-chat-assistant/internal/db"
	"github.com/dumbcache/adeo-chat-assistant/internal/llm"
	"github.com/dumbcache/adeo-chat-assistant/internal/server"
	"github.com/dumbcache/adeo-chat-assistant/internal/tool"
	"github.com/dumbcache/adeo-chat-assistant/internal/util"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		slog.Error("Failed to load .env file", "error", err)
	}

	cfg, err := util.Load()
	if err != nil {
		slog.Error("Load config:", "error", err)
		os.Exit(1)

	}
	util.SetLogger(cfg.Environment)
	slog.Info("Application starting", "environment", cfg.Environment)

	if err := run(cfg); err != nil {
		slog.Error("Application failed", "error", err)
		os.Exit(1)
	}
}

func run(cfg util.Config) error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	router, err := tool.NewRouter(ctx, cfg)
	if err != nil {
		return fmt.Errorf("init tool router: %w", err)
	}
	defer func() {
		if err := router.Close(); err != nil {
			slog.Error("Failed to close tool router", "error", err)
		}
	}()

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

	oauthClient := db.NewOAuthClient(
		cfg.ORDSOAuthURL,
		cfg.ORDSClientID,
		cfg.ORDSClientSecret,
		cfg.ORDSScope,
	)

	dbClient := db.NewClient(
		cfg.ORDSBaseURL,
		oauthClient,
	)

	_, err = llm.GenerateActionCatalog(
		ctx,
		router.Tools(),
		llmClient,
		dbClient,
		cfg.LiteLLMModel,
	)

	if err != nil {
		return fmt.Errorf("initialize action catalog: %w", err)
	}
	server.Run(ctx, cfg.Port, chatAgent, dbClient)

	return nil
}
