package llm

import (
	"github.com/dumbcache/adeo-chat-assistant/internal/mcpclient"
)

func BuildTools(routerTools map[string]mcpclient.ToolInfo) ([]LLMTool, error) {
	tools := make([]LLMTool, 0, len(routerTools))

	for _, t := range routerTools {
		tools = append(tools, LLMTool{
			Name:        t.Definition.Id,
			Description: t.Definition.Description,
			InputSchema: t.Definition.InputSchema.Clone(),
		})
	}

	return tools, nil
}
