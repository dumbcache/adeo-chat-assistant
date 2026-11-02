package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/dumbcache/adeo-chat-assistant/internal/agent"
	"github.com/dumbcache/adeo-chat-assistant/internal/llm"
	"github.com/dumbcache/adeo-chat-assistant/internal/util"
)

type chatRequest struct {
	ChatId  string `json:"chatId"`
	Message string `json:"message"`
}

type SSEEvent struct {
	ChatID    string           `json:"chatId,omitempty"`
	MessageID string           `json:"messageId,omitempty"`
	Role      llm.Role         `json:"role,omitempty"`
	Text      string           `json:"text,omitempty"`
	Data      []map[string]any `json:"data,omitempty"`
	Done      *bool            `json:"done,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	var buf bytes.Buffer

	if err := json.NewEncoder(&buf).Encode(data); err != nil {
		slog.Error("encode JSON response", "error", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if _, err := w.Write(buf.Bytes()); err != nil {
		slog.Error("write JSON response", "error", err)
	}
}

func handleChat(w http.ResponseWriter, r *http.Request, a *agent.Agent) {
	reqBody := chatRequest{}

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request",
		})
		return
	}

	if strings.TrimSpace(reqBody.Message) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Message cannot be empty",
		})
		return
	}

	stream, err := NewResponseController(w)
	if err != nil {
		slog.Error("Failed to initialize SSE", "error", err)
		return
	}

	chatID := util.NewID()
	if strings.TrimSpace(reqBody.ChatId) == "" {
		createdChatID := chatID
		createdChatTitle := "New chat1"

		reqBody.ChatId = createdChatID

		if err := stream.Send("create", SSEEvent{
			ChatID: reqBody.ChatId,
			Text:   createdChatTitle,
		}); err != nil {
			return
		}
	}
	messageID := util.NewID()
	if err := stream.Send("start", SSEEvent{
		ChatID:    reqBody.ChatId,
		MessageID: messageID,
		Role:      llm.RoleUser,
		Text:      reqBody.Message,
	}); err != nil {
		return
	}

	if err := stream.Send("status", SSEEvent{
		Text: "Processing your request...",
	}); err != nil {
		return
	}

	reply, err := a.Chat(r.Context(), reqBody.Message)
	assistantMessageID := util.NewID()
	if err != nil {
		slog.Error("Agent failed", "error", err)
		if errors.Is(err, context.Canceled) {
			slog.Info("request cancelled by user.")
		}
		_ = stream.Send("error", SSEEvent{
			ChatID:    reqBody.ChatId,
			MessageID: assistantMessageID,
			Role:      llm.RoleAssistant,
			Text:      "I couldn't process your request. Please try again.",
		})

		_ = stream.Send("complete", nil)
		return
	}

	if err := stream.Send("response", SSEEvent{
		ChatID:    reqBody.ChatId,
		MessageID: assistantMessageID,
		Role:      llm.RoleAssistant,
		Text:      reply.Text,
		Data:      reply.Data,
	}); err != nil {
		return
	}

	_ = stream.Send("complete", nil)
}
