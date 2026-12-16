package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/script47/mcpkit/registrar"
)

func Start(impl *mcp.Implementation, opts *mcp.ServerOptions) (*mcp.Server, error) {
	server := mcp.NewServer(impl, opts)

	for _, t := range registrar.Get() {
		err := t.Register(server)

		if err != nil {
			return nil, fmt.Errorf("failed to register tool: %w", err)
		}
	}

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		return nil, fmt.Errorf("failed to start server: %w", err)
	}

	return server, nil
}
