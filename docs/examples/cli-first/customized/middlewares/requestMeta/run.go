package requestmeta

import (
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	tenantresolver "my-api/middlewares/tenantResolver"
)

func init() {
	rpc.RegisterMiddleware("requestMeta", "Build a label from earlier middleware output", Run, OptionsSchema, HeadersSchema)
}
func Run(ctx *rpc.Context, _ map[string]string, _ map[string]any) error {
	tenant, ok := rpc.GetContext[tenantresolver.Output](ctx, "tenant")
	if !ok {
		return rpc.NewError(rpc.ErrInvalidBody, "tenantResolver must run before requestMeta")
	}
	ctx.Set("requestMeta", Output{Label: "tenant:" + tenant.ID})
	return nil
}
