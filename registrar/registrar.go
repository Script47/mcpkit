package registrar

import "github.com/modelcontextprotocol/go-sdk/mcp"

type registrar interface {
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

var (
	register = []registrar{}
)

func RegisterTool[In, Out any](tool *Tool[In, Out]) {
	register = append(register, tool)
}

func Get() []registrar {
	return register
}
