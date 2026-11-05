package server

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/dumbcache/adeo-chat-assistant/internal/agent"
	"github.com/dumbcache/adeo-chat-assistant/internal/db"
)

func NewHandler(a *agent.Agent, d *db.Client) http.Handler {
	mux := http.NewServeMux()
	user := "user123"

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
		})
	})

	mux.HandleFunc("GET /api/action-catalog", func(w http.ResponseWriter, r *http.Request) {
		handleGetActionCatalog(w, r, d)
	})

	mux.HandleFunc("POST /api/chat", func(w http.ResponseWriter, r *http.Request) {
		handleChat(w, r, a, d, user)
	})

	mux.HandleFunc("GET /api/conversations", func(w http.ResponseWriter, r *http.Request) {
		handleGetConversations(w, r, d, user)
	})

	mux.HandleFunc("PATCH /api/conversations/{id}", func(w http.ResponseWriter, r *http.Request) {
		handleUpdateConversation(w, r, d, user)
	})

	mux.HandleFunc("DELETE /api/conversations/{id}", func(w http.ResponseWriter, r *http.Request) {
		handleDeleteConversation(w, r, d, user)
	})

	mux.HandleFunc("GET /api/conversations/{id}/messages", func(w http.ResponseWriter, r *http.Request) {
		handleGetMessages(w, r, d, user)
	})

	return loggingMiddleware(mux)
}

func Run(ctx context.Context, port string, agent *agent.Agent, dbClient *db.Client) {

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           NewHandler(agent, dbClient),
		ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout:       30 * time.Second,
		// WriteTimeout:      0,
	}

	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		slog.Error("Failed to start HTTP server", "error", err)
		return
	}
	slog.Info("HTTP server is listening", "port", port)

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.Serve(listener)
	}()

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("HTTP server failed", "error", err)
		}
	case <-ctx.Done():
		slog.Info("shutdown signal reveived")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)

		if err := server.Close(); err != nil {
			slog.Error("Force close failed", "error", err)
		}
	}
}
