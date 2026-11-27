package rpc_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"github.com/CellsWeb/crpc-go/v2/pkg/schema"
	"github.com/valyala/fasthttp"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type brokenOutput struct{}

func (brokenOutput) MarshalJSON() ([]byte, error) {
	return nil, errors.New("private-serialization-secret")
}

type operationalMarshalError struct{}

func (operationalMarshalError) MarshalJSON() ([]byte, error) {
	return nil, rpc.NewError(rpc.ErrForbidden, "private-app-serializer-secret")
}

type panicOutput struct{}

func (panicOutput) MarshalJSON() ([]byte, error) { panic("private-marshaler-panic") }
func TestP2BSerializationTelemetry(t *testing.T) {
	for _, mapped := range []bool{false, true} {
		for _, output := range []any{make(chan int), math.Inf(1), brokenOutput{}, panicOutput{}, operationalMarshalError{}} {
			t.Run(strings.ReplaceAll(strings.TrimSpace(fmtType(output)), "/", "_")+map[bool]string{true: "mapped", false: "uniform"}[mapped], func(t *testing.T) {
				var events []rpc.TelemetryEvent
				app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}, UseHttpStatusCodes: mapped, TelemetryHooks: []rpc.TelemetryHook{func(e rpc.TelemetryEvent) { events = append(events, e) }}})
				if err != nil {
					t.Fatal(err)
				}
				app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "wire", FunctionName: "bad", Handler: func(*rpc.Context, any) (any, error) { return output, nil }})
				var ctx fasthttp.RequestCtx
				ctx.Request.Header.SetMethod("POST")
				ctx.Request.SetRequestURI("/rpc")
				ctx.Request.Header.SetContentType("application/json")
				ctx.Request.SetBodyString(`{"namespace":"wire","functionName":"bad"}`)
				app.Handler()(&ctx)
				var envelope rpc.ResponseEnvelope
				if err := json.Unmarshal(ctx.Response.Body(), &envelope); err != nil {
					t.Fatalf("invalid envelope: %s %v", ctx.Response.Body(), err)
				}
				expected := 200
				if mapped {
					expected = 500
				}
				if ctx.Response.StatusCode() != expected || envelope.Code != rpc.ErrInternal || envelope.Meta.RequestID == "" || strings.Contains(string(ctx.Response.Body()), "private-") {
					t.Errorf("unsafe/inaccurate HTTP%d %s", ctx.Response.StatusCode(), ctx.Response.Body())
				}
				if len(events) != 1 || events[0].Status != "error" || events[0].ErrorCode != rpc.ErrInternal || events[0].RequestID != envelope.Meta.RequestID {
					t.Errorf("inaccurate telemetry: %+v", events)
				}
			})
		}
	}
}
func fmtType(v any) string { return fmt.Sprintf("%T", v) }

func TestP2BErrorSerializationFallback(t *testing.T) {
	for _, mapped := range []bool{false, true} {
		var events []rpc.TelemetryEvent
		app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}, UseHttpStatusCodes: mapped, TelemetryHooks: []rpc.TelemetryHook{func(e rpc.TelemetryEvent) { events = append(events, e) }}})
		if err != nil {
			t.Fatal(err)
		}
		app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "wire", FunctionName: "invalid", Handler: func(*rpc.Context, any) (any, error) { return nil, rpc.NewError(rpc.ErrForbidden, string([]byte{0xff})) }})
		var ctx fasthttp.RequestCtx
		ctx.Request.Header.SetMethod("POST")
		ctx.Request.SetRequestURI("/rpc")
		ctx.Request.Header.SetContentType("application/json")
		ctx.Request.SetBodyString(`{"namespace":"wire","functionName":"invalid"}`)
		app.Handler()(&ctx)
		var out rpc.ResponseEnvelope
		if err := json.Unmarshal(ctx.Response.Body(), &out); err != nil {
			t.Fatal(err)
		}
		expected := 200
		if mapped {
			expected = 500
		}
		if out.Code != rpc.ErrInternal || ctx.Response.StatusCode() != expected || len(events) != 1 || events[0].ErrorCode != rpc.ErrInternal || events[0].RequestID != out.Meta.RequestID {
			t.Errorf("inaccurate fallback HTTP%d %+v events%+v", ctx.Response.StatusCode(), out, events)
		}
	}
}

func TestP2BOutputLiveHTTP(t *testing.T) {
	for _, mapped := range []bool{false, true} {
		for _, mode := range []string{"serialization", "required_nil", "optional_nil"} {
			t.Run(fmt.Sprint(mapped)+mode, func(t *testing.T) {
				events := make(chan rpc.TelemetryEvent, 2)
				app, e := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}, UseHttpStatusCodes: mapped, TelemetryHooks: []rpc.TelemetryHook{func(e rpc.TelemetryEvent) { events <- e }}})
				if e != nil {
					t.Fatal(e)
				}
				fn := &rpc.FunctionDefinition{Namespace: "wire", FunctionName: "read", Handler: func(*rpc.Context, any) (any, error) {
					if mode == "serialization" {
						return brokenOutput{}, nil
					}
					return nil, nil
				}}
				if mode != "serialization" {
					fn.OutputSchema = schema.String()
					if mode == "optional_nil" {
						fn.OutputSchema = schema.Optional(fn.OutputSchema)
					}
				}
				app.RegisterFunction(fn)
				server := httptest.NewServer(app.NetHTTPHandler())
				defer server.Close()
				response, e := http.Post(server.URL+"/rpc", "application/json", strings.NewReader(`{"namespace":"wire","functionName":"read","data":null}`))
				if e != nil {
					t.Fatal(e)
				}
				defer response.Body.Close()
				var out rpc.ResponseEnvelope
				if e := json.NewDecoder(response.Body).Decode(&out); e != nil {
					t.Fatal(e)
				}
				expected := 200
				if mapped && mode != "optional_nil" {
					expected = 500
				}
				if response.StatusCode != expected {
					t.Errorf("HTTP%d expected%d", response.StatusCode, expected)
				}
				var event rpc.TelemetryEvent
				select {
				case event = <-events:
				case <-time.After(time.Second):
					t.Fatal("missing telemetry")
				}
				if mode == "optional_nil" {
					if out.Status != "ok" || event.Status != "ok" {
						t.Errorf("optional null failed: %+v %+v", out, event)
					}
				} else {
					code := rpc.ErrInternal
					if mode == "required_nil" {
						code = rpc.ErrSchemaMismatch
					}
					if out.Code != code || event.Status != "error" || event.ErrorCode != code {
						t.Errorf("wrong final output result: %+v %+v", out, event)
					}
				}
				if event.RequestID != out.Meta.RequestID || len(events) != 0 {
					t.Error("uncorrelated/duplicate telemetry")
				}
			})
		}
	}
}
