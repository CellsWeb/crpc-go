package recipes

import (
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"github.com/CellsWeb/crpc-go/v2/pkg/schema"
	"testing"
)

func TestRecipeSchemaSemantics(t *testing.T) {
	for _, v := range []any{map[string]any{}, map[string]any{"name": nil}, map[string]any{"name": "Ada"}} {
		if e := schema.Validate(OptionalName(), v, ""); len(e) != 0 {
			t.Fatalf("optional %v: %v", v, e)
		}
	}
	if e := schema.Validate(OptionalName(), map[string]any{"name": 42}, ""); len(e) == 0 {
		t.Fatal("invalid type accepted")
	}
	rule := schema.Object(map[string]*schema.SchemaRule{"count": schema.Integer(), "enabled": schema.Boolean()})
	data := map[string]any{"count": "2", "enabled": "false"}
	schema.CoerceMultipartData(rule, data)
	if data["count"] != int64(2) || data["enabled"] != false {
		t.Fatalf("coercion: %#v", data)
	}
	if len(schema.Validate(rule, data, "")) != 0 {
		t.Fatal("coerced data failed")
	}
	withDefault := schema.Object(map[string]*schema.SchemaRule{"name": schema.String().WithDefault("Ada")})
	if len(schema.Validate(withDefault, map[string]any{}, "")) == 0 {
		t.Fatal("unexpected default application")
	}
}
func TestServiceAuthenticationAndCapacity(t *testing.T) {
	t.Setenv("APP_API_TOKEN", "docs-example-test-token")
	app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}})
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterMiddleware("service", "Service API key", APIKey, nil, nil)
	app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "public", FunctionName: "actor", Middlewares: []rpc.MiddlewareAttachment{{Name: "service"}}, Handler: func(ctx *rpc.Context, _ any) (any, error) { return Actor(ctx) }})
	caller := rpc.NewTestCaller(app)
	denied, err := caller.CallRaw("public.actor", map[string]any{})
	if err != nil || denied.Code != rpc.ErrUnauthorized {
		t.Fatalf("denied: %#v %v", denied, err)
	}
	result, err := caller.CallRaw("public.actor", map[string]any{}, rpc.TestOptions{Headers: map[string]string{"authorization": "Bearer docs-example-test-token"}})
	if err != nil || result.Status != "ok" {
		t.Fatalf("authorized: %#v %v", result, err)
	}
	value := result.Data.(map[string]any)
	if value["actor"] != "service" {
		t.Fatalf("context: %#v", value)
	}
	limit := RateLimit()
	for i := 0; i < 100; i++ {
		if err := limit(nil, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := limit(nil, nil, nil); err == nil {
		t.Fatal("capacity not bounded")
	}
}
