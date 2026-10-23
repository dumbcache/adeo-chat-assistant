package mcpclient

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type MCPServer struct {
	Name    string
	Session *mcp.ClientSession
}

func (s *MCPServer) ListTools(
	ctx context.Context,
) ([]ToolDefinition, error) {
	resp, err := s.Session.ListTools(ctx, nil)
	if err != nil {
		return nil, err
	}
	var tools []ToolDefinition
	for _, t := range resp.Tools {
		bytes, err := json.Marshal(t.InputSchema)
		if err != nil {
			return nil, fmt.Errorf(
				"server %q, tool %q: marshal input schema: %w",
				s.Name,
				t.Name,
				err,
			)
		}
		tools = append(tools, ToolDefinition{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: bytes,
			Module:      s.Name,
			Id:          s.Name + "___" + t.Name,
		})
	}
	return tools, nil
}

func (s *MCPServer) Execute(
	ctx context.Context,
	call ToolCall,
) (*ToolResult, error) {
	resp, err := s.Session.CallTool(
		ctx,
		&mcp.CallToolParams{

			Name:      call.Name,
			Arguments: call.Args,
		},
	)
	if err != nil {
		return nil, err
	}

	var content []ToolContent

	for _, item := range resp.Content {
		switch item := item.(type) {
		case *mcp.TextContent:
			content = append(content, ToolContent{
				Type: "text",
				Text: item.Text,
			})
		}
	}

	return &ToolResult{
		Content: content,
		IsError: resp.IsError,
	}, nil
}

type MCPManager struct {
	servers []*MCPServer
}

func NewMCPManager() *MCPManager {
	return &MCPManager{}
}

func (m *MCPManager) AddMCPServer(server *MCPServer) {
	m.servers = append(m.servers, server)
}

func (m *MCPManager) RegisterTools(
	ctx context.Context,
	registry *ToolRegistry,
) error {
	for _, server := range m.servers {
		tools, err := server.ListTools(ctx)
		if err != nil {
			return err
		}
		for _, tool := range tools {
			registry.Register(
				tool,
				server,
			)
		}
	}
	return nil
}

func (m *MCPManager) Close() error {
	var firstErr error

	for _, server := range m.servers {
		if err := server.Session.Close(); err != nil &&
			firstErr == nil {
			firstErr = err
		}
	}

	return firstErr
}
