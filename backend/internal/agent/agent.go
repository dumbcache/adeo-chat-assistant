package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/dumbcache/adeo-chat-assistant/internal/llm"
	"github.com/dumbcache/adeo-chat-assistant/internal/tool"
)

type AgentResponse struct {
	Text string           `json:"text"`
	Data []map[string]any `json:"data"`
}

type Agent struct {
	Router    *tool.Router
	LLMClient llm.LLM
	Model     string
}

func NewAgent(
	router *tool.Router,
	llmClient llm.LLM,
	model string,
) *Agent {
	return &Agent{
		Router:    router,
		LLMClient: llmClient,
		Model:     model,
	}
}

type AgentEventType string

const (
	EventStatus            AgentEventType = "status"
	EventAssistantToolCall AgentEventType = "assistant_tool_call"
	EventToolResult        AgentEventType = "tool_result"
)

type AgentEvent struct {
	Type     AgentEventType
	Status   string
	ToolName string
	Message  *llm.Message
}

type AgentEventHandler func(AgentEvent) error

const maxToolRounds = 10

const prompt = `You are an AI assistant that uses the available tools to help users.

Rules:
1. Use available tools whenever external information or an action is required.
2. Never invent information or tool results.
3. Use successful tool results to answer the user. Avoid unnecessary repeated tool calls.
4. If a tool fails, explain the failure. Do not retry the failed operation.
5. If required information is missing, ask the user for it.
6. If a request is outside your available tools, politely explain that you cannot help with it.
7. Base your answers on tool results and available conversation context.

Response rules:
1. Always return valid JSON with exactly two properties: "text" and "data".
2. "text" must contain a concise, user-facing response.
3. "data" must contain only structured information that is relevant and useful to the user's request.
4. Return an empty array for "data" when structured information is unnecessary or unavailable.
5. When returning tool records, include only the relevant records and fields. Preserve their original field names, values, and nested structures.
6. Never invent, modify, or fabricate information.`

func (a *Agent) emit(
	handler AgentEventHandler,
	event AgentEvent,
) error {
	if handler == nil {
		return nil
	}

	return handler(event)
}

func (a *Agent) Chat(
	ctx context.Context,
	history []llm.Message,
	message string,
	onEvent AgentEventHandler,
) (*AgentResponse, error) {
	messages := make([]llm.Message, 0, len(history)+2)

	messages = append(messages, llm.Message{
		Role:    llm.RoleSystem,
		Content: prompt,
	})

	messages = append(messages, history...)

	messages = append(messages, llm.Message{
		Role:    llm.RoleUser,
		Content: message,
	})

	tls, err := llm.BuildTools(a.Router.Tools())
	if err != nil {
		return nil, fmt.Errorf("build tools: %w", err)
	}

	allowTools := true

	for round := 1; round <= maxToolRounds; round++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if err := a.emit(onEvent, AgentEvent{
			Type:   EventStatus,
			Status: "Thinking...",
		}); err != nil {
			return nil, fmt.Errorf("emit status: %w", err)
		}

		slog.Info("Sending LLM request",
			"round", round,
			"tools_enabled", allowTools,
		)

		req := &llm.ChatRequest{
			Model:    a.Model,
			Messages: messages,
		}

		if allowTools {
			req.Tools = tls
		}

		response, err := a.LLMClient.Complete(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("complete chat: %w", err)
		}

		if len(response.Choices) == 0 {
			return nil, fmt.Errorf("LLM returned no choices")
		}

		choice := response.Choices[0]
		assistantMessage := choice.Message

		slog.Info("LLM response",
			"round", round,
			"tool_calls", len(assistantMessage.ToolCalls),
			"finish_reason", choice.FinishReason,
			"tools_enabled", allowTools,
		)

		// No tool calls: process the final response.
		if len(assistantMessage.ToolCalls) == 0 {
			content, ok := assistantMessage.Content.(string)
			if !ok {
				return nil, fmt.Errorf("LLM returned no text response")
			}

			var result AgentResponse

			if err := json.Unmarshal([]byte(content), &result); err != nil {
				return nil, fmt.Errorf("invalid LLM response: %w", err)
			}

			if result.Text == "" {
				return nil, fmt.Errorf("LLM returned an empty response text")
			}

			if result.Data == nil {
				result.Data = []map[string]any{}
			}

			return &result, nil
		}

		// Tools are disabled after an error.
		// If the LLM still returns tool calls, stop.
		if !allowTools {
			return &AgentResponse{
				Text: "I couldn't complete your request because the connected service encountered an error. Please try again later.",
				Data: []map[string]any{},
			}, nil
		}

		// Preserve the assistant tool-call message.
		messages = append(messages, assistantMessage)

		// Notify the server to persist the assistant tool-call message.
		if err := a.emit(onEvent, AgentEvent{
			Type:    EventAssistantToolCall,
			Message: &assistantMessage,
		}); err != nil {
			return nil, fmt.Errorf("handle assistant tool calls: %w", err)
		}

		toolFailed := false

		for _, call := range assistantMessage.ToolCalls {
			if err := ctx.Err(); err != nil {
				return nil, err
			}

			// Send progress to the frontend.
			if err := a.emit(onEvent, AgentEvent{
				Type:     EventStatus,
				Status:   "Checking available tools ...",
				ToolName: call.Function.Name,
			}); err != nil {
				return nil, fmt.Errorf("emit tool status: %w", err)
			}

			slog.Info("Executing tool",
				"round", round,
				"tool", call.Function.Name,
			)

			args := json.RawMessage(call.Function.Arguments)

			result, err := a.Router.Execute(ctx, tool.ToolCall{
				Name: call.Function.Name,
				Args: args,
			})

			var resultContent string

			// Handle Go-level execution errors.
			if err != nil {
				toolFailed = true
				resultContent = err.Error()

				slog.Error("Tool execution failed",
					"tool", call.Function.Name,
					"error", err,
				)
			} else {
				resultJSON, marshalErr := json.Marshal(result)
				if marshalErr != nil {
					return nil, fmt.Errorf("marshal tool result: %w", marshalErr)
				}

				resultContent = string(resultJSON)

				slog.Info("Tool Result",
					"tool", call.Function.Name,
					"result", resultContent,
				)

				if result.IsError {
					toolFailed = true

					slog.Error("MCP tool returned an error",
						"tool", call.Function.Name,
					)
				} else {
					slog.Info("Tool executed",
						"tool", call.Function.Name,
					)
				}
			}

			// Create the tool response message.
			toolMessage := llm.Message{
				Role:       llm.RoleTool,
				ToolCallID: call.ID,
				Content:    resultContent,
			}

			messages = append(messages, toolMessage)

			// Notify the server to persist the tool result.
			if err := a.emit(onEvent, AgentEvent{
				Type:     EventToolResult,
				Message:  &toolMessage,
				ToolName: call.Function.Name,
			}); err != nil {
				return nil, fmt.Errorf("handle tool result: %w", err)
			}
		}

		// Disable tools after any tool failure.
		if toolFailed {
			allowTools = false
		}
	}

	return nil, fmt.Errorf(
		"maximum tool rounds (%d) exceeded",
		maxToolRounds,
	)
}
