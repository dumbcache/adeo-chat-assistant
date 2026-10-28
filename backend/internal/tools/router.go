package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dumbcache/adeo-chat-assistant/internal/config"
)

type ToolDefinition struct {
	Name        string
	Description string
	Module      string
	Id          string
	InputSchema json.RawMessage
}

type ToolContent struct {
	Type string
	Text string
}

type ToolCall struct {
	Name string
	Args json.RawMessage
}

type ToolResult struct {
	Content []ToolContent
	IsError bool
}

type Executor interface {
	Execute(
		ctx context.Context,
		call ToolCall,
	) (*ToolResult, error)
}

type ToolInfo struct {
	Definition ToolDefinition
	Executor   Executor
}

type Router struct {
	tools map[string]ToolInfo
	mcp   *MCPManager
}

func (r *Router) Register(
	def ToolDefinition,
	exec Executor,
) {
	r.tools[def.Id] = ToolInfo{
		Definition: def,
		Executor:   exec,
	}
}

func (r *Router) Get(
	name string,
) (ToolInfo, bool) {
	info, ok := r.tools[name]
	return info, ok
}

func (r *Router) Tools() map[string]ToolInfo {
	return r.tools
}

func (r *Router) Close() error {
	return r.mcp.Close()
}

func (r *Router) Execute(
	ctx context.Context,
	call ToolCall,
) (*ToolResult, error) {
	info, ok := r.Get(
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

func NewRouter(ctx context.Context, cfg config.Config) (*Router, error) {
	server, err := Connect(ctx, "oic-mcp", cfg.OICMCPURL, cfg.OICMCPAccessToken)
	if err != nil {
		return nil, fmt.Errorf("init MCP Server: %w", err)
	}

	manager := NewMCPManager()
	manager.AddMCPServer(server)

	r := &Router{
		tools: make(map[string]ToolInfo),
		mcp:   manager,
	}

	if err := manager.RegisterTools(ctx, r); err != nil {
		_ = manager.Close()
		return nil, fmt.Errorf("register MCP tools: %w", err)
	}

	return r, nil
}
