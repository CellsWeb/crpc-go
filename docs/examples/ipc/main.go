package main

import (
	"context"
	"github.com/CellsWeb/crpc-go/v2/pkg/nodebridge"
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"github.com/CellsWeb/crpc-go/v2/pkg/schema"
	"log"
	"os"
)

func main() {
	app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}})
	if err != nil {
		log.Fatal(err)
	}
	app.RegisterFunction(&rpc.FunctionDefinition{
		Namespace: "public", FunctionName: "hello",
		InputSchema:  schema.Object(map[string]*schema.SchemaRule{"name": schema.String()}),
		OutputSchema: schema.Object(map[string]*schema.SchemaRule{"greeting": schema.String()}),
		Handler: func(_ *rpc.Context, input any) (any, error) {
			return map[string]any{"greeting": "Hello, " + input.(map[string]any)["name"].(string) + "!"}, nil
		},
	})
	if err := os.WriteFile("crpc.d.ts", []byte(nodebridge.GenerateTypeScriptDeclarations(app.Functions())), 0644); err != nil {
		log.Fatal(err)
	}
	path := os.Getenv("CRPC_IPC_SOCKET")
	if path == "" {
		path = "/tmp/cellsweb-docs.sock"
	}
	if err := nodebridge.ServeUnixSocketContext(context.Background(), app, path); err != nil {
		log.Fatal(err)
	}
}
