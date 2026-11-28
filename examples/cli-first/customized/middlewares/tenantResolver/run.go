package tenantresolver

import "github.com/CellsWeb/crpc-go/v2/pkg/rpc"

func init() {
	rpc.RegisterMiddleware("tenantResolver", "Resolve application tenant metadata", Run, OptionsSchema, HeadersSchema)
}
func Run(ctx *rpc.Context, headers map[string]string, options map[string]any) error {
	id := headers["x-tenant-id"]
	if id == "" {
		id, _ = options["fallbackTenant"].(string)
	}
	if id == "" {
		id = "demo"
	}
	ctx.Set("tenant", Output{ID: id})
	return nil
}
