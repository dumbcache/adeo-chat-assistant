package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dumbcache/adeo-chat-assistant/internal/llm"
	"github.com/dumbcache/adeo-chat-assistant/internal/mcpclient"
)

type Agent struct {
	Router    *mcpclient.Router
	LLMClient llm.LLM
	Model     string
}

func NewAgent(
	router *mcpclient.Router,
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

func (a *Agent) Chat(
	ctx context.Context,
	message string,
) (string, error) {
	messages := []llm.Message{
		{
			Role: llm.RoleSystem,
			Content: `You are a tool-only assistant.

Rules:
1. You MUST use an available tool to answer every user request.
2. Do not answer using your own general knowledge.
3. Do not answer questions unrelated to the capabilities of the available tools.
4. If no available tool can handle the request, politely say you cannot help with it.
5. Never invent tool results or claim a tool succeeded when it did not.
6. If a required tool argument is missing, ask the user for that information.
7. After receiving a tool result, respond using only information supported by that result.
8. Return your final answer as a JSON object with exactly these fields: - "text": a string containing the user-friendly answer. - "data": an array of objects containing structured results relevant to the answer. Rules: - Always include both fields. - If there are no structured results, return an empty array for "data". - Do not wrap the JSON in Markdown code fences. - Ensure the output is valid JSON. Example: { "text": "There are no pending leave requests.", "data": [] }`,
		},
		{
			Role:    llm.RoleUser,
			Content: message,
		},
	}

	tools, err := llm.BuildTools(a.Router.Tools())
	if err != nil {
		return "", fmt.Errorf("build tools: %w", err)
	}

	for round := 0; round < maxToolRounds; round++ {
		req := &llm.ChatRequest{
			Model:    a.Model,
			Messages: messages,
			Tools:    tools,
		}

		response, err := a.LLMClient.Complete(ctx, req)
		if err != nil {
			return "", fmt.Errorf("complete chat: %w", err)
		}

		if len(response.Choices) == 0 {
			return "", fmt.Errorf("LLM returned no choices")
		}

		assistantMessage := response.Choices[0].Message

		if len(assistantMessage.ToolCalls) == 0 {
			content, ok := assistantMessage.Content.(string)
			if !ok {
				return "", fmt.Errorf("LLM returned no text response")
			}

			return content, nil
		}

		messages = append(messages, assistantMessage)

		for _, call := range assistantMessage.ToolCalls {
			args := json.RawMessage(call.Function.Arguments)

			result, err := a.Router.Execute(ctx, mcpclient.ToolCall{
				Name: call.Function.Name,
				Args: args,
			})
			if err != nil {
				return "", fmt.Errorf(
					"execute tool %q: %w",
					call.Function.Name,
					err,
				)
			}

			resultJSON, err := json.Marshal(result)
			if err != nil {
				return "", fmt.Errorf("marshal tool result: %w", err)
			}

			messages = append(messages, llm.Message{
				Role:       llm.RoleTool,
				ToolCallID: call.ID,
				Content:    string(resultJSON),
			})
		}
	}

	return "", fmt.Errorf(
		"maximum tool rounds (%d) exceeded",
		maxToolRounds,
	)
}
