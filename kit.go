package mcpkit

import (
	"context"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Registrar interface {
	Register(server *mcp.Server) error
}

type Tool[In, Out any] struct {
	Def     *mcp.Tool
	Handler mcp.ToolHandlerFor[In, Out]
	// TransformSchema allows you to override the definition of [mcp.Tool.InputSchema] and [mcp.Tool.OutputSchema].
	//
	// If defined, TransformSchema is called by [Tool.Register] and the schemas are built using [jsonschema.For]. If the
	// type parameter is a pointer it returns ["null", "object"] in the schema definition.
	//
	// If undefined, the schemas are built by [mcp.AddTool].
	TransformSchema func(inputSchema *jsonschema.Schema, outputSchema *jsonschema.Schema)
}

func (t Tool[In, Out]) Register(server *mcp.Server) error {
	if t.TransformSchema != nil {
		inputSchema, err := jsonschema.For[In](nil)

		if err != nil {
			return fmt.Errorf("Register %q: %w", t.Def.Name, err)
		}

		outputSchema, err := jsonschema.For[Out](nil)

		if err != nil {
			return fmt.Errorf("Register %q: %w", t.Def.Name, err)
		}

		t.TransformSchema(inputSchema, outputSchema)
		t.Def.InputSchema = inputSchema
		t.Def.OutputSchema = outputSchema
	}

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
			return fmt.Errorf("Run: %w", err)
		}
	}

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		return fmt.Errorf("Run: %w", err)
	}

	return nil
}
