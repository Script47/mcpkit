package mcpkit

import "github.com/modelcontextprotocol/go-sdk/mcp"

type Direction = string

const (
	DirectionIncoming Direction = "incoming"
	DirectionOutgoing Direction = "outgoing"
)

type Middleware struct {
	Direction Direction
	Handler   mcp.Middleware
}

func (m Middleware) Register(server *mcp.Server) error {
	if m.Direction == DirectionIncoming {
		server.AddReceivingMiddleware(m.Handler)
	}

	if m.Direction == DirectionOutgoing {
		server.AddSendingMiddleware(m.Handler)
	}

	return nil
}
