package tools

import (
	"context"
	"fmt"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type authTransport struct {
	token string
	next  http.RoundTripper
}

func (a authTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	req := r.Clone(r.Context())
	req.Header.Set("Authorization", "Bearer "+a.token)
	rt := a.next
	if rt == nil {
		rt = http.DefaultTransport
	}
	return rt.RoundTrip(req)
}

func Connect(ctx context.Context, name string,
	endpoint string,
	accessToken string) (*MCPServer, error) {

	client := mcp.NewClient(
		&mcp.Implementation{
			Name:    name,
			Version: "1.0.0",
		},
		nil,
	)
	transport := &mcp.StreamableClientTransport{
		Endpoint: endpoint,
		HTTPClient: &http.Client{
			Transport: authTransport{
				token: accessToken,
			},
		},
	}
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return nil, fmt.Errorf("connect MCP Server: %w", err)
	}
	return &MCPServer{Name: name, Session: session}, nil
}
