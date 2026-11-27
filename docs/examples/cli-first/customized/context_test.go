package application_test

import (
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	describe "my-api/functions/catalog/describe"
	requestmeta "my-api/middlewares/requestMeta"
	tenantresolver "my-api/middlewares/tenantResolver"
	"testing"
)

func TestTypedRetrievalIsRuntimeChecked(t *testing.T) {
	ctx := rpc.NewContext(nil, "test", false)
	ctx.Set("tenant", tenantresolver.Output{ID: "blue"})
	v, ok := rpc.GetContext[tenantresolver.Output](ctx, "tenant")
	if !ok || v.ID != "blue" {
		t.Fatal(v, ok)
	}
	if _, ok := rpc.GetContext[int](ctx, "tenant"); ok {
		t.Fatal("wrong type accepted")
	}
	if _, ok := rpc.GetContext[tenantresolver.Output](ctx, "missing"); ok {
		t.Fatal("missing key accepted")
	}
	ctx.Set("tenant", "replacement")
	if _, ok := rpc.GetContext[tenantresolver.Output](ctx, "tenant"); ok {
		t.Fatal("wrong dynamic value accepted")
	}
}
func TestOrderedPipelineAndMissingProducer(t *testing.T) {
	app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}})
	if err != nil {
		t.Fatal(err)
	}
	app.UseGlobalRegistry()
	app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "test", FunctionName: "reversed", Middlewares: rpc.DefineMiddlewares(rpc.M("requestMeta", nil), rpc.M("tenantResolver", nil)), Handler: func(*rpc.Context, any) (any, error) { t.Fatal("handler should not run"); return nil, nil }})
	caller := rpc.NewTestCaller(app)
	res, err := caller.CallRaw("catalog.describe", map[string]any{"id": "42"})
	if err != nil || res.Status != "ok" {
		t.Fatalf("%+v %v", res, err)
	}
	if res.Data.(*describe.Output).Status != "tenant:demo" {
		t.Fatal(res.Data)
	}
	res, err = caller.CallRaw("test.reversed", nil)
	if err != nil || res.Code != rpc.ErrInvalidBody {
		t.Fatalf("%+v %v", res, err)
	}
	missing, _ := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}})
	missing.RegisterFunction(&rpc.FunctionDefinition{Namespace: "test", FunctionName: "missing", Middlewares: rpc.DefineMiddlewares(rpc.M("notRegisteredAnywhere", nil)), Handler: func(*rpc.Context, any) (any, error) { return nil, nil }})
	if missing.ValidateIntegrity() == nil {
		t.Fatal("missing named definition accepted")
	}
	_ = requestmeta.Output{}
}
