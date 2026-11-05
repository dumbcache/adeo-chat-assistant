package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/dumbcache/adeo-chat-assistant/internal/db"
	"github.com/dumbcache/adeo-chat-assistant/internal/tool"
)

const catalogPrompt = `You are an assistant that organizes available tools into user-friendly business modules.

Your task is to create an action catalog from the provided tools.

For every action, generate these two fields:

1. "label":
   - A short, clear, user-friendly description.
   - Suitable for display as a button in a chat interface.
   - Use simple language that users can easily understand.
   - Avoid technical terms, API names, tool names, and implementation details.
   - Prefer action-oriented wording.

2. "prompt":
   - A natural-language message that a user would send to the assistant to perform the action.
   - Write it in the first person, as if the user is speaking.
   - Be explicit about the user's intent.
   - Do not include implementation details, tool names, or API instructions.
   - Do not simply repeat the label.

Organize related actions into meaningful business modules.
Use module names that are understandable to business users.

Include every available tool in the catalog. Do not omit tools.

Return ONLY a valid JSON object in this exact structure:

{
  "Module Name": [
    {
      "label": "User-friendly action label",
      "prompt": "Natural-language user request"
    }
  ]
}

Do not include Markdown formatting, code fences, explanations, or any text outside the JSON object.`

func GenerateActionCatalog(
	ctx context.Context,
	routerTools map[string]tool.ToolInfo,
	client LLM,
	dbClient *db.Client,
	model string,
) (db.ActionCatalog, error) {
	slog.Info("Starting action catalog generation")

	tools, err := BuildTools(routerTools)
	if err != nil {
		slog.Error("Failed to build action catalog tools", "error", err)
		return nil, fmt.Errorf("build tools: %w", err)
	}

	if len(tools) == 0 {
		err := fmt.Errorf("no tools available")
		slog.Warn("Action catalog generation skipped", "reason", err)
		return nil, err
	}

	slog.Info("Generating action catalog", "tool_count", len(tools))

	toolsJSON, err := json.Marshal(tools)
	if err != nil {
		slog.Error("Failed to marshal action catalog tools", "error", err)
		return nil, fmt.Errorf("marshal tools: %w", err)
	}

	req := &ChatRequest{
		Model: model,
		Messages: []Message{
			{Role: RoleSystem, Content: catalogPrompt},
			{
				Role:    RoleUser,
				Content: "Available tools:\n" + string(toolsJSON),
			},
		},
	}

	response, err := client.Complete(ctx, req)
	if err != nil {
		slog.Error("LLM action catalog generation failed", "error", err)
		return nil, fmt.Errorf("generate action catalog: %w", err)
	}

	if len(response.Choices) == 0 {
		err := fmt.Errorf("LLM returned no choices")
		slog.Error("Action catalog generation failed", "error", err)
		return nil, err
	}

	content, ok := response.Choices[0].Message.Content.(string)
	if !ok {
		err := fmt.Errorf("LLM returned no text response")
		slog.Error("Action catalog generation failed", "error", err)
		return nil, err
	}

	var catalog db.ActionCatalog
	if err := json.Unmarshal([]byte(content), &catalog); err != nil {
		slog.Error("Failed to decode generated action catalog", "error", err)
		return nil, fmt.Errorf("decode action catalog: %w", err)
	}

	if err := validateActionCatalog(catalog); err != nil {
		slog.Error("Generated action catalog validation failed", "error", err)
		return nil, err
	}

	slog.Info(
		"Action catalog generated successfully",
		"module_count", len(catalog),
	)

	if err := dbClient.SaveActionCatalog(ctx, catalog); err != nil {
		slog.Error("Failed to save action catalog to ORDS", "error", err)
		return nil, fmt.Errorf("save action catalog: %w", err)
	}

	slog.Info("Action catalog saved successfully")

	return catalog, nil
}

func validateActionCatalog(catalog db.ActionCatalog) error {
	if len(catalog) == 0 {
		return fmt.Errorf("catalog contains no modules")
	}

	for module, suggestions := range catalog {
		if strings.TrimSpace(module) == "" {
			return fmt.Errorf("catalog contains an empty module name")
		}

		if len(suggestions) == 0 {
			return fmt.Errorf("module %q has no suggestions", module)
		}

		for _, action := range suggestions {
			if strings.TrimSpace(action.Label) == "" {
				return fmt.Errorf("module %q contains an action with an empty label", module)
			}

			if strings.TrimSpace(action.Prompt) == "" {
				return fmt.Errorf("module %q contains an action with an empty prompt", module)
			}
		}
	}

	return nil
}
