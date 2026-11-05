package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/dumbcache/adeo-chat-assistant/internal/agent"
	"github.com/dumbcache/adeo-chat-assistant/internal/db"
	"github.com/dumbcache/adeo-chat-assistant/internal/llm"
	"github.com/dumbcache/adeo-chat-assistant/internal/util"
)

type chatRequest struct {
	ChatId  string `json:"chatId"`
	Message string `json:"message"`
}

type SSEEvent struct {
	ChatID  string       `json:"chatId,omitempty"`
	Status  string       `json:"status,omitempty"`
	Error   string       `json:"error,omitempty"`
	Message *ChatMessage `json:"message,omitempty"`
}

type ChatMessage struct {
	ID        string           `json:"id,omitempty"`
	Role      llm.Role         `json:"role,omitempty"`
	Text      string           `json:"text,omitempty"`
	Data      []map[string]any `json:"data,omitempty"`
	CreatedAt string           `json:"createdAt"`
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

func handleGetActionCatalog(
	w http.ResponseWriter,
	r *http.Request,
	d *db.Client,
) {
	catalog, err := d.GetActionCatalog(r.Context())
	if err != nil {
		slog.Error("Failed to get action catalog", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve action catalog",
		})
		return
	}

	writeJSON(w, http.StatusOK, catalog)
}

func handleChat(
	w http.ResponseWriter,
	r *http.Request,
	a *agent.Agent,
	d *db.Client,
	userID string,
) {
	ctx := r.Context()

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

	if strings.TrimSpace(userID) == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Unauthenticated",
		})
		return
	}

	// Create a conversation if this is a new chat.
	isNewChat := strings.TrimSpace(reqBody.ChatId) == ""

	var conversation *db.Conversation

	if isNewChat {
		reqBody.ChatId = util.NewID()

		var err error

		conversation, err = d.CreateConversation(
			ctx,
			db.CreateConversationRequest{
				ID:     reqBody.ChatId,
				UserID: userID,
				Title:  "New chat",
			},
		)
		if err != nil {
			slog.Error("Failed to create conversation", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to create conversation",
			})
			return
		}

		if conversation == nil {
			slog.Error("CreateConversation returned nil conversation")
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to create conversation",
			})
			return
		}

		reqBody.ChatId = conversation.ID
	}

	// Load previous messages BEFORE saving the current user message.

	turns := 10
	storedMessages, err := d.GetMessages(ctx, reqBody.ChatId, userID, &turns)

	if err != nil {
		slog.Error("Failed to load conversation history", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to load conversation history",
		})
		return
	}

	history, err := convertMessages(storedMessages)
	if err != nil {
		slog.Error("Failed to convert conversation history", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to convert conversation history",
		})
		return
	}

	// Persist the current user's message.
	messageID := util.NewID()
	userMessage := reqBody.Message

	createdUserMessage, err := d.CreateMessage(
		ctx,
		reqBody.ChatId,
		userID,
		db.CreateMessageRequest{
			ID:      messageID,
			Role:    string(llm.RoleUser),
			Content: &userMessage,
		},
	)
	if err != nil {
		slog.Error("Failed to save user message", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to save message",
		})
		return
	}

	// Initialize SSE.
	stream, err := NewResponseController(w)
	if err != nil {
		slog.Error("Failed to initialize SSE", "error", err)
		return
	}

	// Notify frontend about a newly created conversation.
	if isNewChat {
		if err := stream.Send("create", SSEEvent{
			ChatID: reqBody.ChatId,
			Status: conversation.Title,
		}); err != nil {
			return
		}
	}

	// Notify frontend that the user message was accepted.
	if err := stream.Send("start", SSEEvent{
		ChatID: reqBody.ChatId,
		Message: &ChatMessage{
			ID:        messageID,
			Role:      llm.RoleUser,
			Text:      reqBody.Message,
			CreatedAt: createdUserMessage.CreatedAt,
		},
	}); err != nil {
		return
	}

	// Initial status.
	if err := stream.Send("status", SSEEvent{
		Status: "Processing your request...",
	}); err != nil {
		return
	}

	// Create the event callback separately.
	onAgentEvent := newAgentEventHandler(
		ctx,
		stream,
		d,
		reqBody.ChatId,
		userID,
	)

	// Run the agent with previous conversation history.
	reply, err := a.Chat(
		ctx,
		history,
		reqBody.Message,
		onAgentEvent,
	)
	if err != nil {
		slog.Error("Agent failed", "error", err)

		if errors.Is(err, context.Canceled) {
			slog.Info("Request cancelled by user")
			return
		}

		_ = stream.Send("error", SSEEvent{
			ChatID: reqBody.ChatId,
			Error:  "I couldn't process your request. Please try again.",
		})

		_ = stream.Send("complete", nil)
		return
	}

	// Serialize the complete assistant response.
	responseContent, err := json.Marshal(reply)
	if err != nil {
		slog.Error("Failed to encode assistant response", "error", err)

		_ = stream.Send("error", SSEEvent{
			ChatID: reqBody.ChatId,
			Error:  "Failed to process the response.",
		})

		_ = stream.Send("complete", nil)
		return
	}

	assistantMessageID := util.NewID()
	assistantContent := string(responseContent)

	// Persist the final assistant response before sending it.
	createdAssistantMessage, err := d.CreateMessage(
		ctx,
		reqBody.ChatId,
		userID,
		db.CreateMessageRequest{
			ID:      assistantMessageID,
			Role:    string(llm.RoleAssistant),
			Content: &assistantContent,
		},
	)
	if err != nil {
		slog.Error("Failed to save assistant response", "error", err)

		_ = stream.Send("error", SSEEvent{
			ChatID: reqBody.ChatId,
			Error:  "Failed to save the response.",
		})

		_ = stream.Send("complete", nil)
		return
	}

	// Send final response to frontend.
	if err := stream.Send("response", SSEEvent{
		ChatID: reqBody.ChatId,
		Message: &ChatMessage{
			ID:        assistantMessageID,
			Role:      llm.RoleAssistant,
			Text:      reply.Text,
			Data:      reply.Data,
			CreatedAt: createdAssistantMessage.CreatedAt,
		},
	}); err != nil {
		return
	}

	_ = stream.Send("complete", nil)
}

// convertMessages reconstructs the LLM conversation history from DB messages.
func convertMessages(stored []db.Message) ([]llm.Message, error) {
	messages := make([]llm.Message, 0, len(stored))

	for _, storedMessage := range stored {
		message := llm.Message{
			Role: llm.Role(storedMessage.Role),
		}

		if storedMessage.Content != nil {
			message.Content = *storedMessage.Content
		}

		if len(storedMessage.ToolCalls) > 0 {
			toolCallsJSON := []byte(storedMessage.ToolCalls)

			// Check whether the JSON array is wrapped in a JSON string.
			if toolCallsJSON[0] == '"' {
				var decoded string

				if err := json.Unmarshal(toolCallsJSON, &decoded); err != nil {
					return nil, fmt.Errorf(
						"decode tool calls string for message %s: %w",
						storedMessage.ID,
						err,
					)
				}

				toolCallsJSON = []byte(decoded)
			}

			if err := json.Unmarshal(toolCallsJSON, &message.ToolCalls); err != nil {
				return nil, fmt.Errorf(
					"decode tool calls for message %s: %w",
					storedMessage.ID,
					err,
				)
			}
		}

		if storedMessage.ToolCallID != nil {
			message.ToolCallID = *storedMessage.ToolCallID
		}

		messages = append(messages, message)
	}

	return messages, nil
}

func handleGetConversations(
	w http.ResponseWriter,
	r *http.Request,
	d *db.Client,
	userID string,
) {
	conversations, err := d.ListConversations(r.Context(), userID)
	if err != nil {
		slog.Error("Failed to retrieve conversations", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve conversations",
		})
		return
	}

	writeJSON(w, http.StatusOK, conversations)
}

func handleUpdateConversation(
	w http.ResponseWriter,
	r *http.Request,
	d *db.Client,
	userID string,
) {
	conversationID := r.PathValue("id")

	var input db.UpdateConversationRequest

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	if strings.TrimSpace(input.Title) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Title cannot be empty",
		})
		return
	}

	conversation, err := d.UpdateConversation(
		r.Context(),
		conversationID,
		userID,
		input,
	)
	if err != nil {
		slog.Error("Failed to update conversation", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to update conversation",
		})
		return
	}

	writeJSON(w, http.StatusOK, conversation)
}

func handleDeleteConversation(
	w http.ResponseWriter,
	r *http.Request,
	d *db.Client,
	userID string,
) {
	conversationID := r.PathValue("id")

	if err := d.DeleteConversation(
		r.Context(),
		conversationID,
		userID,
	); err != nil {
		slog.Error("Failed to delete conversation", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to delete conversation",
		})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleGetMessages(
	w http.ResponseWriter,
	r *http.Request,
	d *db.Client,
	userID string,
) {
	conversationID := r.PathValue("id")

	messages, err := d.GetMessages(
		r.Context(),
		conversationID,
		userID,
		nil,
	)
	if err != nil {
		slog.Error("Failed to retrieve messages", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve messages",
		})
		return
	}

	response := make([]ChatMessage, 0, len(messages))

	for _, message := range messages {
		// Only return user and assistant messages.
		if message.Role != "user" && message.Role != "assistant" {
			continue
		}

		item := ChatMessage{
			ID:        message.ID,
			Role:      llm.Role(message.Role),
			CreatedAt: message.CreatedAt,
		}

		if message.Content != nil {
			if message.Role == "user" {
				item.Text = *message.Content
			} else {
				var content struct {
					Text string           `json:"text"`
					Data []map[string]any `json:"data"`
				}

				if err := json.Unmarshal([]byte(*message.Content), &content); err != nil {
					slog.Error(
						"Failed to parse assistant message",
						"messageID", message.ID,
						"error", err,
					)

					writeJSON(w, http.StatusInternalServerError, map[string]string{
						"error": "Failed to parse assistant message",
					})
					return
				}

				item.Text = content.Text
				item.Data = content.Data
			}
		}

		response = append(response, item)
	}

	writeJSON(w, http.StatusOK, response)
}
