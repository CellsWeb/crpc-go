package rpc_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestP1PanicContainment(t *testing.T) {
	for _, stage := range []string{"handler", "middleware"} {
		for _, value := range []any{"panic-secret", errors.New("panic-secret"), nil, rpc.NewError(rpc.ErrForbidden, "panic-secret")} {
			t.Run(fmt.Sprintf("%s/%T", stage, value), func(t *testing.T) {
				app := p1App(t, false)
				fn := p1Fn("panic", func(*rpc.Context, any) (any, error) {
					if stage == "handler" {
						panic(value)
					}
					t.Error("handler reached after middleware panic")
					return nil, nil
				})
				if stage == "middleware" {
					app.RegisterMiddleware("panic", "", func(*rpc.Context, map[string]string, map[string]any) error { panic(value) }, nil, nil)
					fn.Middlewares = rpc.DefineMiddlewares(rpc.M("panic", nil))
				}
				app.RegisterFunction(fn)
				assert := func(out rpc.ResponseEnvelope) {
					t.Helper()
					if out.Status != "error" || out.Code != rpc.ErrInternal || out.Message != "An unexpected error occurred on the server." || out.Meta.RequestID == "" {
						t.Errorf("panic envelope: %+v", out)
					}
				}
				if r := p1Recovered(func() {
					out, status := p1HTTP(app, "panic")
					assert(out)
					if status != 200 {
						t.Error(status)
					}
				}); r != nil {
					t.Errorf("HTTP panic escaped: %v", r)
				}
				if r := p1Recovered(func() {
					err := app.CallInMemory("security.panic", nil, nil)
					var ae *rpc.AppError
					if !errors.As(err, &ae) || ae.Code != rpc.ErrInternal || strings.Contains(ae.Message, "panic-secret") {
						t.Errorf("in-memory panic result %v", err)
					}
				}); r != nil {
					t.Errorf("CallInMemory panic escaped: %v", r)
				}
				if r := p1Recovered(func() {
					out, err := rpc.NewTestCaller(app).CallRaw("security.panic", nil)
					if err != nil || out == nil {
						t.Fatalf("raw panic result %+v %v", out, err)
					}
					assert(*out)
				}); r != nil {
					t.Errorf("CallRaw panic escaped: %v", r)
				}
			})
		}
	}
}

func TestP1PanicLiveHTTP(t *testing.T) {
	app := p1App(t, true)
	app.RegisterFunction(p1Fn("panic", func(*rpc.Context, any) (any, error) { panic("private-panic") }))
	app.RegisterFunction(p1Fn("healthy", func(*rpc.Context, any) (any, error) { return "alive", nil }))
	if r := p1Recovered(func() { _, _ = p1HTTP(app, "panic") }); r != nil {
		t.Fatalf("baseline panic escapes dispatcher; unsafe to start listener: %v", r)
	}
	server := httptest.NewServer(app.NetHTTPHandler())
	defer server.Close()
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, name := range []string{"panic", "healthy"} {
				resp, err := http.Post(server.URL+"/rpc", "application/json", strings.NewReader(`{"namespace":"security","functionName":"`+name+`"}`))
				if err != nil {
					t.Error(err)
					return
				}
				body, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				var out rpc.ResponseEnvelope
				if err := json.Unmarshal(body, &out); err != nil {
					t.Error(err)
					return
				}
				if name == "panic" {
					if resp.StatusCode != 500 || out.Code != rpc.ErrInternal || strings.Contains(string(body), "private-panic") {
						t.Errorf("panic response: %s HTTP%d", body, resp.StatusCode)
					}
				} else if out.Status != "ok" || out.Data != "alive" {
					t.Errorf("healthy response: %s", body)
				}
			}
		}()
	}
	wg.Wait()
}
