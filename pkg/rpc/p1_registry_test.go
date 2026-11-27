package rpc_test

import (
	"fmt"
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"net"
	"strings"
	"testing"
)

func TestP1RegistryAutomaticReadiness(t *testing.T) {
	for _, entry := range []string{"Handler", "NetHTTPHandler", "CallInMemory", "CallRaw"} {
		t.Run(entry, func(t *testing.T) {
			app := p1App(t, false)
			fn := p1Fn("read", func(*rpc.Context, any) (any, error) { t.Error("handler ran with invalid graph"); return nil, nil })
			fn.Middlewares = rpc.DefineMiddlewares(rpc.M("missing-auth", nil))
			app.RegisterFunction(fn)
			switch entry {
			case "Handler":
				if r := p1Recovered(func() { app.Handler() }); r == nil || !strings.Contains(fmt.Sprint(r), "missing-auth") {
					t.Errorf("Handler ready with invalid registry: %v", r)
				}
			case "NetHTTPHandler":
				if r := p1Recovered(func() { app.NetHTTPHandler() }); r == nil {
					t.Error("HTTP adaptor ready with invalid registry")
				}
			case "CallInMemory":
				if err := app.CallInMemory("security.read", nil, nil); err == nil || !strings.Contains(strings.ToLower(err.Error()), "unexpected") {
					t.Errorf("unsanitized/unvalidated in-memory call: %v", err)
				}
			case "CallRaw":
				out, err := rpc.NewTestCaller(app).CallRaw("security.read", nil)
				if err != nil || out == nil || out.Code != rpc.ErrInternal || !strings.Contains(strings.ToLower(out.Message), "unexpected") {
					t.Errorf("unvalidated raw call: %+v %v", out, err)
				}
			}
		})
	}
	t.Run("normal_startup_order_and_automatic_revalidation", func(t *testing.T) {
		app := p1App(t, false)
		fn := p1Fn("read", func(ctx *rpc.Context, input any) (any, error) { trace, _ := ctx.Get("trace"); return trace, nil })
		fn.Middlewares = rpc.DefineMiddlewares(rpc.M("first", nil), rpc.M("second", nil))
		app.RegisterFunction(fn)
		for _, name := range []string{"first", "second"} {
			app.RegisterMiddleware(name, "", func(ctx *rpc.Context, _ map[string]string, _ map[string]any) error {
				prior, _ := ctx.Get("trace")
				ctx.Set("trace", fmt.Sprint(prior)+"/"+name)
				return nil
			}, nil, nil)
		}
		var result string
		if err := app.CallInMemory("security.read", nil, &result); err != nil || result != "<nil>/first/second" {
			t.Fatalf("startup registration/order: %q %v", result, err)
		}
		// In-process tests may finish startup configuration between calls.
		// Such registration must invalidate the cached validation result.
		broken := p1Fn("broken", func(*rpc.Context, any) (any, error) { return "fixed", nil })
		broken.Middlewares = rpc.DefineMiddlewares(rpc.M("late", nil))
		app.RegisterFunction(broken)
		if err := app.CallInMemory("security.read", nil, nil); err == nil || !strings.Contains(err.Error(), "unexpected") {
			t.Errorf("registry change did not invalidate readiness: %v", err)
		}
		app.RegisterMiddleware("late", "", func(*rpc.Context, map[string]string, map[string]any) error { return nil }, nil, nil)
		if err := app.CallInMemory("security.broken", nil, nil); err != nil {
			t.Errorf("corrected startup registry cannot initialize automatically: %v", err)
		}

	})
	t.Run("validate_before_port_binding", func(t *testing.T) {
		ln, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		app, err := rpc.New(rpc.Config{Host: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port, RpcPath: "/rpc", CORS: &rpc.CorsConfig{}})
		if err != nil {
			t.Fatal(err)
		}
		fn := p1Fn("read", func(*rpc.Context, any) (any, error) { return nil, nil })
		fn.Middlewares = rpc.DefineMiddlewares(rpc.M("missing-auth", nil))
		app.RegisterFunction(fn)
		if err := app.ListenAndServe(); err == nil || !strings.Contains(err.Error(), "missing-auth") {
			t.Errorf("listener attempted before validation: %v", err)
		}
	})
}
