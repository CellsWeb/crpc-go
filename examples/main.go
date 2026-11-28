package main

import (
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"github.com/CellsWeb/crpc-go/v2/pkg/schema"
	"log"
)

type Input struct {
	Name string `json:"name"`
}
type Output struct {
	Greeting string `json:"greeting"`
}

func main() {
	rpc.Register[Input, Output](rpc.FunctionConfig[Input, Output]{
		Namespace: "public", FunctionName: "hello",
		InputSchema: schema.Object(map[string]*schema.SchemaRule{"name": schema.String().Min(1)}),
		Handler: func(_ *rpc.Context, input Input) (*Output, error) {
			return &Output{Greeting: "Hello, " + input.Name + "!"}, nil
		},
	})
	app, err := rpc.New(rpc.Config{RpcPath: "/rpc", Port: 4000, DocsEnabled: true,
		CORS: &rpc.CorsConfig{AllowOrigins: []string{"http://localhost:5173"}},
	})
	if err != nil {
		log.Fatal(err)
	}
	app.UseGlobalRegistry()
	log.Fatal(app.ListenAndServe())
}
