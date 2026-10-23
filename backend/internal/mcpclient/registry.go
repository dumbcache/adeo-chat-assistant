package mcpclient

import (
	"context"
	"encoding/json"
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

type ToolRegistry struct {
	Tools map[string]ToolInfo
}

func NewRegistry() *ToolRegistry {
	return &ToolRegistry{
		Tools: make(map[string]ToolInfo),
	}
}

func (r *ToolRegistry) Register(
	def ToolDefinition,
	exec Executor,
) {
	r.Tools[def.Id] = ToolInfo{
		Definition: def,
		Executor:   exec,
	}
}

func (r *ToolRegistry) Get(
	name string,
) (ToolInfo, bool) {
	info, ok := r.Tools[name]
	return info, ok
}
