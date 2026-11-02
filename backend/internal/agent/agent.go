package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/dumbcache/adeo-chat-assistant/internal/llm"
	"github.com/dumbcache/adeo-chat-assistant/internal/tools"
)

type AgentResponse struct {
	Text string           `json:"text"`
	Data []map[string]any `json:"data"`
}

type Agent struct {
	Router    *tools.Router
	LLMClient llm.LLM
	Model     string
}

func NewAgent(
	router *tools.Router,
	llmClient llm.LLM,
	model string,
) *Agent {
	return &Agent{
		Router:    router,
		LLMClient: llmClient,
		Model:     model,
	}
}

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

func (a *Agent) Chat(
	ctx context.Context,
	message string,
) (string, error) {
	messages := []llm.Message{
		{
			Role:    llm.RoleSystem,
			Content: prompt,
		},
		{
			Role:    llm.RoleUser,
			Content: message,
		},
	}

	tls, err := llm.BuildTools(a.Router.Tools())
	if err != nil {
		return "", fmt.Errorf("build tools: %w", err)
	}

	allowTools := true

	for round := 1; round <= maxToolRounds; round++ {
		slog.Info("", "==================", messages)
		req := &llm.ChatRequest{
			Model:    a.Model,
			Messages: messages,
			// ResponseFormat: llm.NewChatResponseFormat(),
		}

		if allowTools {
			req.Tools = tls
		}

		response, err := a.LLMClient.Complete(ctx, req)
		if err != nil {
			return "", fmt.Errorf("complete chat: %w", err)
		}

		if len(response.Choices) == 0 {
			return "", fmt.Errorf("LLM returned no choices")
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
				return "", fmt.Errorf("LLM returned no text response")
			}

			var result AgentResponse
			if err := json.Unmarshal([]byte(content), &result); err != nil {
				return "", fmt.Errorf("invalid LLM response: %w", err)
			}

			if result.Text == "" {
				return "", fmt.Errorf("LLM returned an empty response text")
			}

			if result.Data == nil {
				result.Data = []map[string]any{}
			}

			normalized, err := json.Marshal(result)
			if err != nil {
				return "", fmt.Errorf("marshal chat response: %w", err)
			}

			return string(normalized), nil
		}

		// Tools are disabled after an error.
		// The LLM should produce a final response instead.
		if !allowTools {
			fallback := AgentResponse{
				Text: "I couldn't complete your request because the connected service encountered an error. Please try again later.",
				Data: []map[string]any{},
			}

			response, err := json.Marshal(fallback)
			if err != nil {
				return "", fmt.Errorf("marshal fallback response: %w", err)
			}

			return string(response), nil
		}

		messages = append(messages, assistantMessage)

		toolFailed := false

		for _, call := range assistantMessage.ToolCalls {
			slog.Info("Executing tool",
				"round", round,
				"tool", call.Function.Name,
			)

			args := json.RawMessage(call.Function.Arguments)

			result, err := a.Router.Execute(ctx, tools.ToolCall{
				Name: call.Function.Name,
				Args: args,
			})

			// Handle Go-level execution errors.
			if err != nil {
				toolFailed = true

				messages = append(messages, llm.Message{
					Role:       llm.RoleTool,
					ToolCallID: call.ID,
					Content:    err.Error(),
				})

				slog.Error("Tool execution failed",
					"tool", call.Function.Name,
					"error", err,
				)

				continue
			}

			// Serialize the result for the LLM.
			resultJSON, err := json.Marshal(result)
			slog.Info("Tool Result", "result", string(resultJSON))
			if err != nil {
				return "", fmt.Errorf("marshal tool result: %w", err)
			}

			// Check MCP-level errors directly.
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

			messages = append(messages, llm.Message{
				Role:       llm.RoleTool,
				ToolCallID: call.ID,
				Content:    string(resultJSON),
			})
		}

		// If any tool failed, disable tools for the next LLM request.
		if toolFailed {
			allowTools = false
		}
	}

	return "", fmt.Errorf(
		"maximum tool rounds (%d) exceeded",
		maxToolRounds,
	)
}
