package mcpkit

import (
	"context"
	"fmt"
	"reflect"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Registrar interface {
	Register(server *mcp.Server) error
}

type ServerConfig struct {
	Implementation *mcp.Implementation
	Options        *mcp.ServerOptions
}

type Kit struct {
	Server      ServerConfig
	Tools       []Registrar
	Middlewares []Registrar
}

func (k *Kit) Run() error {
	server := mcp.NewServer(k.Server.Implementation, k.Server.Options)

	server.AddReceivingMiddleware(mcp.Middleware(func(handler mcp.MethodHandler) mcp.MethodHandler {

		return handler
	}))

	for _, m := range k.Middlewares {
		err := m.Register(server)

		if err != nil {
			return fmt.Errorf("Run: %w", err)
		}
	}

	for _, t := range k.Tools {
		err := t.Register(server)

		if err != nil {
			return fmt.Errorf("Run: %w", err)
		}
	}

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		return fmt.Errorf("Run: %w", err)
	}

	return nil
}

func schemaFor[T any]() (*jsonschema.Schema, error) {
	t := reflect.TypeFor[T]()

	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	return jsonschema.ForType(t, nil)
}
