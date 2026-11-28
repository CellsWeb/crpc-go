package testing_test

import (
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"github.com/CellsWeb/crpc-go/v2/pkg/schema"
	"testing"
)

func TestHello(t *testing.T) {
	app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}})
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "public", FunctionName: "hello", InputSchema: schema.Object(map[string]*schema.SchemaRule{"name": schema.String()}), Handler: func(_ *rpc.Context, input any) (any, error) {
		return map[string]any{"greeting": "Hello, " + input.(map[string]any)["name"].(string) + "!"}, nil
	}})
	caller := rpc.NewTestCaller(app)
	response, err := caller.CallRaw("public.hello", map[string]any{"name": "Ada"})
	if err != nil || response.Status != "ok" {
		t.Fatalf("%+v %v", response, err)
	}
	response, err = caller.CallRaw("public.hello", map[string]any{"name": 123})
	if err != nil || response.Code != rpc.ErrValidation {
		t.Fatalf("%+v %v", response, err)
	}
}
