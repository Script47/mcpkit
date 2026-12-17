package mcpkit

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Registrar interface {
	Register(server *mcp.Server) error
}

type Tool[In, Out any] struct {
	Def     *mcp.Tool
	Handler mcp.ToolHandlerFor[In, Out]
}

func (t Tool[In, Out]) Register(server *mcp.Server) error {
	mcp.AddTool(server, t.Def, t.Handler)
	return nil
}

type ServerConfig struct {
	Implementation *mcp.Implementation
	Options        *mcp.ServerOptions
}

type Kit struct {
	Server ServerConfig
	Tools  []Registrar
}

func (k *Kit) Run() error {
	server := mcp.NewServer(k.Server.Implementation, k.Server.Options)

	for _, t := range k.Tools {
		err := t.Register(server)

		if err != nil {
			return fmt.Errorf("failed to register tool: %w", err)
		}
	}

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		return fmt.Errorf("run failed: %w", err)
	}

	return nil
}
