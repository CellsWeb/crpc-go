package tenantresolver

import (
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
)

func init() {
	rpc.RegisterMiddleware("tenantResolver", "Application tenantResolver", Run, OptionsSchema, HeadersSchema)
}

func Run(ctx *rpc.Context, headers map[string]string, options map[string]any) error {
	// Middleware business logic: validate headers or inject context
	// Return rpc.NewError(rpc.ErrUnauthorized, "...") to fail closed immediately
	return nil
}
