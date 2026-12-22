package mcpkit

import (
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Tool[In, Out any] struct {
	Def     *mcp.Tool
	Handler mcp.ToolHandlerFor[In, Out]
	// TransformSchema allows you to override the definition of [mcp.Tool.InputSchema] and [mcp.Tool.OutputSchema].
	//
	// If defined, TransformSchema is called by [Tool.Register] and the schemas are built using [jsonschema.For]. If the
	// type parameter is a pointer it is dereferenced.
	//
	// If undefined, the schemas are built by [mcp.AddTool].
	TransformSchema func(inputSchema *jsonschema.Schema, outputSchema *jsonschema.Schema)
}

func (t Tool[In, Out]) Register(server *mcp.Server) error {
	if t.TransformSchema != nil {
		inputSchema, err := schemaFor[In]()

		if err != nil {
			return fmt.Errorf("Register %q: %w", t.Def.Name, err)
		}

		outputSchema, err := schemaFor[Out]()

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
