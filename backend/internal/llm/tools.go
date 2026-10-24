package llm

import (
	"github.com/dumbcache/adeo-chat-assistant/internal/mcpclient"
)

func BuildTools(
	routerTools map[string]mcpclient.ToolInfo,
) ([]Tool, error) {
	tools := make([]Tool, 0, len(routerTools))

	for _, t := range routerTools {
		tools = append(tools, Tool{
			Type: "function",
			Function: LLMTool{
				Name:        t.Definition.Id,
				Description: t.Definition.Description,
				InputSchema: t.Definition.InputSchema.Clone(),
			},
		})
	}

	return tools, nil
}
