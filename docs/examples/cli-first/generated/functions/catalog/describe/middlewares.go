package describe

import "github.com/CellsWeb/crpc-go/v2/pkg/rpc"

var Middlewares = rpc.DefineMiddlewares(
		rpc.M("tenantResolver", map[string]any{}),
		rpc.M("requestMeta", map[string]any{}),
	)
