package rpc_test

import (
	"encoding/json"
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"github.com/valyala/fasthttp"
	"testing"
)

func p1App(t *testing.T, mapped bool) *rpc.CoreRPC {
	t.Helper()
	app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{AllowOrigins: []string{"*"}}, UseHttpStatusCodes: mapped})
	if err != nil {
		t.Fatal(err)
	}
	return app
}
func p1Fn(name string, handler func(*rpc.Context, any) (any, error)) *rpc.FunctionDefinition {
	return &rpc.FunctionDefinition{Namespace: "security", FunctionName: name, Handler: handler}
}
func p1Recovered(fn func()) (panicValue any) { defer func() { panicValue = recover() }(); fn(); return }
func p1HTTP(app *rpc.CoreRPC, name string) (rpc.ResponseEnvelope, int) {
	var ctx fasthttp.RequestCtx
	ctx.Request.Header.SetMethod("POST")
	ctx.Request.SetRequestURI("/rpc")
	ctx.Request.Header.SetContentType("application/json")
	ctx.Request.SetBodyString(`{"namespace":"security","functionName":"` + name + `","data":{}}`)
	app.Handler()(&ctx)
	var envelope rpc.ResponseEnvelope
	if err := json.Unmarshal(ctx.Response.Body(), &envelope); err != nil {
		panic(err)
	}
	return envelope, ctx.Response.StatusCode()
}
