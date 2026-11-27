package uploadavatar

import "github.com/CellsWeb/crpc-go/v2/pkg/rpc"

var Middlewares = rpc.DefineMiddlewares(
	rpc.M("auth", map[string]any{"roles": []string{"user", "admin"}}),
)
