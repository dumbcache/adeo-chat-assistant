package server

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dumbcache/adeo-chat-assistant/internal/agent"
	"github.com/dumbcache/adeo-chat-assistant/internal/db"
	"github.com/dumbcache/adeo-chat-assistant/internal/llm"
	"github.com/dumbcache/adeo-chat-assistant/internal/util"
)

type eventStream interface {
	Send(event string, data any) error
}

func newAgentEventHandler(
	ctx context.Context,
	stream eventStream,
	d *db.Client,
	conversationID string,
	userID string,
) agent.AgentEventHandler {
	return func(event agent.AgentEvent) error {
		switch event.Type {

		case agent.EventStatus:
			return stream.Send("status", SSEEvent{
				ChatID: conversationID,
				Status: event.Status,
			})

		case agent.EventAssistantToolCall:
			if event.Message == nil {
				return fmt.Errorf("assistant tool-call event has no message")
			}

			message := event.Message

			toolCalls, err := json.Marshal(message.ToolCalls)
			if err != nil {
				return fmt.Errorf("marshal assistant tool calls: %w", err)
			}

			_, err = d.CreateMessage(
				ctx,
				conversationID,
				userID,
				db.CreateMessageRequest{
					ID:        util.NewID(),
					Role:      string(llm.RoleAssistant),
					ToolCalls: toolCalls,
				},
			)
			if err != nil {
				return fmt.Errorf("persist assistant tool calls: %w", err)
			}

			return nil

		case agent.EventToolResult:
			if event.Message == nil {
				return fmt.Errorf("tool-result event has no message")
			}

			message := event.Message

			content, ok := message.Content.(string)
			if !ok {
				return fmt.Errorf("tool result content is not a string")
			}

			toolCallID := message.ToolCallID

			_, err := d.CreateMessage(
				ctx,
				conversationID,
				userID,
				db.CreateMessageRequest{
					ID:         util.NewID(),
					Role:       string(llm.RoleTool),
					Content:    &content,
					ToolCallID: &toolCallID,
				},
			)
			if err != nil {
				return fmt.Errorf("persist tool result: %w", err)
			}

			return nil

		default:
			return fmt.Errorf("unknown agent event type: %q", event.Type)
		}
	}
}
