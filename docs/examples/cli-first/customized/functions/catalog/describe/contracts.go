package describe

import "github.com/CellsWeb/crpc-go/v2/pkg/rpc"

const (
	Namespace    = "catalog"
	FunctionName = "describe"
	ContentType  = "application/json"
)

var Metadata = rpc.FunctionMetadata{
	Description: "Handler for catalog.describe",
	Tags:        []string{"catalog"},
}

type Input struct {
	ID string `json:"id" doc:"Target resource identifier"`
}

type Output struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	Timestamp int64  `json:"timestamp"`
}
