package mcpclient

import (
	"context"
	"fmt"
)

type Router struct {
	registry *ToolRegistry
	mcp      *MCPManager
}

func (r *Router) Tools() map[string]ToolInfo {
	return r.registry.Tools
}

func (r *Router) Close() error {
	return r.mcp.Close()
}

func (r *Router) Execute(
	ctx context.Context,
	call ToolCall,
) (*ToolResult, error) {
	info, ok := r.registry.Get(
		call.Name,
	)
	if !ok {
		return nil, fmt.Errorf(
			"unknown tool: %s",
			call.Name,
		)
	}
	return info.Executor.Execute(
		ctx,
		ToolCall{
			Name: info.Definition.Name,
			Args: call.Args,
		},
	)
}

func NewRouter(ctx context.Context) (*Router, error) {
	server, err := ConnectOICMCP(ctx)
	if err != nil {
		return nil, fmt.Errorf("initialize OIC MCP: %w", err)
	}

	registry := NewRegistry()
	manager := NewMCPManager()
	manager.AddMCPServer(server)

	if err := manager.RegisterTools(ctx, registry); err != nil {
		_ = server.Session.Close()
		return nil, fmt.Errorf("register MCP tools: %w", err)
	}

	return &Router{
		registry: registry,
		mcp:      manager,
	}, nil
}
