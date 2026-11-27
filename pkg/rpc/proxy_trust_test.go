package rpc_test

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"github.com/valyala/fasthttp"
)

func TestP2ATrustedProxyFixtures(t *testing.T) {
	var fixtures []struct {
		Name, Peer      string
		Trust           bool
		Trusted         []string
		Forwarded, Real *string
		Expected        string
	}
	data, err := os.ReadFile("testdata/trusted-proxies.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	for _, fixture := range fixtures {
		t.Run(fixture.Name, func(t *testing.T) {
			app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}, TrustProxy: fixture.Trust, TrustedProxies: fixture.Trusted})
			if err != nil {
				t.Fatal(err)
			}
			app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "proxy", FunctionName: "echo", Handler: func(ctx *rpc.Context, _ any) (any, error) { return ctx.ClientIP(), nil }})
			var ctx fasthttp.RequestCtx
			ctx.SetRemoteAddr(&net.TCPAddr{IP: net.ParseIP(fixture.Peer), Port: 12345})
			ctx.Request.Header.SetMethod("POST")
			ctx.Request.SetRequestURI("/rpc")
			ctx.Request.Header.SetContentType("application/json")
			if fixture.Forwarded != nil {
				ctx.Request.Header.Set("X-Forwarded-For", *fixture.Forwarded)
			}
			if fixture.Real != nil {
				ctx.Request.Header.Set("X-Real-IP", *fixture.Real)
			}
			ctx.Request.SetBodyString(`{"namespace":"proxy","functionName":"echo","data":null}`)
			app.Handler()(&ctx)
			var result rpc.ResponseEnvelope
			if err := json.Unmarshal(ctx.Response.Body(), &result); err != nil {
				t.Fatal(err)
			}
			if ctx.Response.StatusCode() != 200 || result.Status != "ok" || result.Data != fixture.Expected {
				t.Errorf("want %s, got HTTP%d %s", fixture.Expected, ctx.Response.StatusCode(), ctx.Response.Body())
			}
		})
	}
}

func TestP2AProxyNetHTTPPeerAndTelemetry(t *testing.T) {
	observed := make(chan string, 1)
	app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}, TrustProxy: true, TrustedProxies: []string{"127.0.0.0/8"}, TelemetryHooks: []rpc.TelemetryHook{func(event rpc.TelemetryEvent) { observed <- event.ClientIP }}})
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "proxy", FunctionName: "echo", Handler: func(ctx *rpc.Context, _ any) (any, error) { return ctx.ClientIP(), nil }})
	server := httptest.NewServer(app.NetHTTPHandler())
	defer server.Close()
	req, err := http.NewRequest("POST", server.URL+"/rpc", strings.NewReader(`{"namespace":"proxy","functionName":"echo"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "198.51.100.1, 203.0.113.7")
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result rpc.ResponseEnvelope
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.Data != "203.0.113.7" {
		t.Errorf("HTTP peer not propagated: %+v", result)
	}
	if got := <-observed; got != "203.0.113.7" {
		t.Errorf("telemetry identity differs: %s", got)
	}
}

func TestP2AInvalidTrustedProxies(t *testing.T) {
	for _, rule := range []string{"localhost", "10.0.0.0/33", "10.0.0.0/8junk", "", "::ffff:10.0.0.0/104"} {
		t.Run(rule, func(t *testing.T) {
			if _, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}, TrustProxy: true, TrustedProxies: []string{rule}}); err == nil {
				t.Error("invalid proxy rule accepted")
			}
		})
	}
}
