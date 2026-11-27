package rpc_test

import (
	"encoding/json"
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"github.com/CellsWeb/crpc-go/v2/pkg/schema"
	"github.com/valyala/fasthttp"
	"testing"
)

func TestP2BNilOutputContracts(t *testing.T) {
	var pointer *string
	for _, optional := range []bool{false, true} {
		for _, value := range []struct {
			name  string
			value any
		}{{"nil", nil}, {"pointer", pointer}} {
			t.Run(value.name+map[bool]string{false: "required", true: "optional"}[optional], func(t *testing.T) {
				app := p1App(t, false)
				rule := schema.String()
				if optional {
					rule = schema.Optional(rule)
				}
				fn := p1Fn("output", func(*rpc.Context, any) (any, error) { return value.value, nil })
				fn.OutputSchema = rule
				app.RegisterFunction(fn)
				var ctx fasthttp.RequestCtx
				ctx.Request.Header.SetMethod("POST")
				ctx.Request.SetRequestURI("/rpc")
				ctx.Request.Header.SetContentType("application/json")
				ctx.Request.SetBodyString(`{"namespace":"security","functionName":"output"}`)
				app.Handler()(&ctx)
				var envelope rpc.ResponseEnvelope
				if err := json.Unmarshal(ctx.Response.Body(), &envelope); err != nil {
					t.Fatal(err)
				}
				if optional && envelope.Status != "ok" || !optional && envelope.Code != rpc.ErrSchemaMismatch {
					t.Errorf("HTTP optional=%v output=%s", optional, ctx.Response.Body())
				}
				var output any
				err := app.CallInMemory("security.output", nil, &output)
				if optional && err != nil || !optional && err == nil {
					t.Errorf("memory optional=%v err=%v", optional, err)
				}
				// CallRaw deliberately exposes native handler output without output validation.
				raw, err := rpc.NewTestCaller(app).CallRaw("security.output", nil)
				if err != nil || raw.Status != "ok" {
					t.Errorf("CallRaw contract changed: %+v %v", raw, err)
				}
			})
		}
	}
	t.Run("omitted_without_schema", func(t *testing.T) {
		app := p1App(t, false)
		app.RegisterFunction(p1Fn("none", func(*rpc.Context, any) (any, error) { return nil, nil }))
		var output any = "previous"
		if err := app.CallInMemory("security.none", nil, &output); err != nil {
			t.Fatal(err)
		}
		if output != "previous" {
			t.Errorf("untyped absent result unexpectedly overwrote target: %v", output)
		}
	})
}

func TestP2BNilContainerAndNullMarshaler(t *testing.T) {
	var m map[string]any
	var a []string
	for _, tc := range []struct {
		name  string
		value any
		rule  *schema.SchemaRule
	}{{"nil_map", m, schema.Object(nil)}, {"nil_slice", a, schema.Array(schema.String())}, {"custom_null", nullOutput{}, schema.Optional(schema.String())}} {
		t.Run(tc.name, func(t *testing.T) {
			app := p1App(t, false)
			fn := p1Fn("container", func(*rpc.Context, any) (any, error) { return tc.value, nil })
			fn.OutputSchema = tc.rule
			app.RegisterFunction(fn)
			if err := app.CallInMemory("security.container", nil, nil); err != nil {
				t.Error(err)
			}
			var ctx fasthttp.RequestCtx
			ctx.Request.Header.SetMethod("POST")
			ctx.Request.SetRequestURI("/rpc")
			ctx.Request.Header.SetContentType("application/json")
			ctx.Request.SetBodyString(`{"namespace":"security","functionName":"container"}`)
			app.Handler()(&ctx)
			var out rpc.ResponseEnvelope
			if err := json.Unmarshal(ctx.Response.Body(), &out); err != nil || out.Status != "ok" {
				t.Errorf("valid nil-container/null output rejected: %s %v", ctx.Response.Body(), err)
			}
		})
	}
}

type nullOutput struct{}

func (nullOutput) MarshalJSON() ([]byte, error) { return []byte("null"), nil }
