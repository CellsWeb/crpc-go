package describe

import (
	"time"

	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
)

func init() {
	rpc.Register(rpc.FunctionConfig[Input, Output]{
		Namespace:    Namespace,
		FunctionName: FunctionName,
		ContentType:  ContentType,
		Metadata:     Metadata,
		Middlewares:  Middlewares,
		Handler:      Run,
	})
}

func Run(ctx *rpc.Context, input Input) (*Output, error) {
	_ = time.Now()
	return &Output{
		ID:        input.ID,
		Status:    "active",
		Timestamp: time.Now().Unix(),
	}, nil
}
