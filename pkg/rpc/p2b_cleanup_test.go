package rpc_test

import (
	"encoding/json"
	"errors"
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"github.com/valyala/fasthttp"
	"os"
	"path/filepath"
	"testing"
)

func TestP2BResourceCleanupOwnership(t *testing.T) {
	for _, entry := range []string{"http", "memory", "raw"} {
		for _, mode := range []string{"success", "error", "panic", "middleware_error", "middleware_panic", "manual_cleanup"} {
			t.Run(entry+"_"+mode, func(t *testing.T) {
				app := p1App(t, false)
				root := t.TempDir()
				owned := filepath.Join(root, "owned")
				caller := filepath.Join(root, "caller")
				if err := os.WriteFile(caller, []byte("caller"), 0600); err != nil {
					t.Fatal(err)
				}
				created := false
				track := func(ctx *rpc.Context) {
					if err := os.WriteFile(owned, []byte("owned"), 0600); err != nil {
						panic(err)
					}
					ctx.TrackFile(rpc.NewUploadedFile("owned", "text/plain", nil, owned))
					created = true
				}
				if mode == "middleware_error" || mode == "middleware_panic" {
					app.RegisterMiddleware("own", "", func(ctx *rpc.Context, _ map[string]string, _ map[string]any) error {
						track(ctx)
						if mode == "middleware_panic" {
							panic("private cleanup panic")
						}
						return errors.New("private cleanup failure")
					}, nil, nil)
				}
				fn := p1Fn("cleanup", func(ctx *rpc.Context, _ any) (any, error) {
					track(ctx)
					switch mode {
					case "error":
						return nil, errors.New("private error")
					case "panic":
						panic("private panic")
					case "manual_cleanup":
						ctx.Cleanup()
						if err := os.WriteFile(owned, []byte("caller replacement"), 0600); err != nil {
							panic(err)
						}
					}
					return true, nil
				})
				if mode == "middleware_error" || mode == "middleware_panic" {
					fn.Middlewares = rpc.DefineMiddlewares(rpc.M("own", nil))
				}
				app.RegisterFunction(fn)
				input := map[string]any{"caller": rpc.NewUploadedFile("caller", "text/plain", nil, caller)}
				switch entry {
				case "memory":
					_ = app.CallInMemory("security.cleanup", input, nil)
				case "raw":
					_, _ = rpc.NewTestCaller(app).CallRaw("security.cleanup", input)
				case "http":
					var ctx fasthttp.RequestCtx
					ctx.Request.Header.SetMethod("POST")
					ctx.Request.SetRequestURI("/rpc")
					ctx.Request.Header.SetContentType("application/json")
					ctx.Request.SetBodyString(`{"namespace":"security","functionName":"cleanup"}`)
					app.Handler()(&ctx)
					var e rpc.ResponseEnvelope
					if err := json.Unmarshal(ctx.Response.Body(), &e); err != nil {
						t.Fatal(err)
					}
				}
				if !created {
					t.Error("resource-owning path did not execute")
				}
				if _, err := os.Stat(caller); err != nil {
					t.Error("deleted caller-owned file", err)
				}
				data, err := os.ReadFile(owned)
				if mode == "manual_cleanup" {
					if err != nil || string(data) != "caller replacement" {
						t.Error("double cleanup deleted untracked replacement", err)
					}
				} else if !os.IsNotExist(err) {
					t.Error("owned resource leaked", err)
				}
			})
		}
	}
}
