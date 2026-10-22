package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/dumbcache/adeo-chat-assistant/internal/config"
	"github.com/dumbcache/adeo-chat-assistant/internal/mcpclient"
)

func NewHandler(router *mcpclient.Router) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
		})
	})

	mux.HandleFunc("POST /api/chat", func(w http.ResponseWriter, r *http.Request) {
		handleChat(w, r, router)
	})

	return loggingMiddleware(mux)
}

func Run(ctx context.Context, router *mcpclient.Router) error {

	port, err := config.GetPort()
	if err != nil {
		return fmt.Errorf("get API port: %w", err)

	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           NewHandler(router),
		ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      5 * time.Second,
	}

	log.Printf("ADEO chat assistant server is listening at port %s", port)

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server failed: %v", err)
		}
	case <-ctx.Done():
		log.Println("Shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)

		if err := server.Close(); err != nil {
			log.Printf("Force close failed: %v", err)
		}
	}
	return nil
}
