package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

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
	tools := router.Tools()
	for t, i := range tools {
		fmt.Println("======")
		fmt.Println(t, i)
	}

	// if err := api.Run(ctx, router); err != nil {
	// 	log.Fatal(err)
	// }
}
