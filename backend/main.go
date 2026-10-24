package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/dumbcache/adeo-chat-assistant/internal/agent"
	"github.com/dumbcache/adeo-chat-assistant/internal/api"
	"github.com/dumbcache/adeo-chat-assistant/internal/llm"
	"github.com/dumbcache/adeo-chat-assistant/internal/mcpclient"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	router, err := mcpclient.NewRouter(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer router.Close()

	llmClient := llm.NewOpenAICompatibleClient(
		os.Getenv("LITELLM_BASE_URL"),
		os.Getenv("LITELLM_API_KEY"),
	)

	var llmClientInterface llm.LLM = llmClient

	chatAgent := agent.NewAgent(
		router,
		llmClientInterface,
		os.Getenv("LITELLM_MODEL"),
	)

	if err := api.Run(ctx, chatAgent); err != nil {
		log.Fatal(err)
	}
}
