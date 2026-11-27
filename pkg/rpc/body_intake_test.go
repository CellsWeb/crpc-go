package rpc_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"github.com/valyala/fasthttp"
)

type countedBody struct {
	source string
	read   int
	reads  int
	fail   bool
}

func (b *countedBody) Read(p []byte) (int, error) {
	b.reads++
	if b.read == len(b.source) {
		if b.fail {
			return 0, io.ErrUnexpectedEOF
		}
		return 0, io.EOF
	}
	n := copy(p, b.source[b.read:])
	b.read += n
	return n, nil
}
func (b *countedBody) Close() error { return nil }

func TestP2ABodyLimitKeepsHeaderAuthorizationBeforeIntake(t *testing.T) {
	app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}, MaxRequestBodySize: 128})
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterMiddleware("deny", "", func(*rpc.Context, map[string]string, map[string]any) error {
		return rpc.NewError(rpc.ErrUnauthorized, "Denied")
	}, nil, nil)
	app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "limits", FunctionName: "upload", ContentType: "multipart/form-data", Middlewares: rpc.DefineMiddlewares(rpc.M("deny", nil)), Handler: func(*rpc.Context, any) (any, error) { t.Error("unauthorized handler invoked"); return nil, nil }})
	body := &countedBody{source: strings.Repeat("x", 4096)}
	req := httptest.NewRequest("POST", "http://localhost/rpc", body)
	req.ContentLength = 4096
	req.Header.Set("Content-Type", "multipart/form-data; boundary=probe")
	req.Header.Set("X-CRPC-Namespace", "limits")
	req.Header.Set("X-CRPC-Function", "upload")
	response := httptest.NewRecorder()
	app.NetHTTPHandler().ServeHTTP(response, req)
	var result rpc.ResponseEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if response.Code != 200 || result.Code != rpc.ErrUnauthorized || body.read != 0 {
		t.Errorf("read unauthorized body: HTTP%d %+v read%d", response.Code, result, body.read)
	}
}

func TestP2ABodyLimitsLiveHTTP(t *testing.T) {
	app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}, MaxRequestBodySize: 128})
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "limits", FunctionName: "echo", Handler: func(*rpc.Context, any) (any, error) { return "alive", nil }})
	server := httptest.NewServer(app.NetHTTPHandler())
	defer server.Close()
	for _, oversize := range []bool{true, false} {
		body := `{"namespace":"limits","functionName":"echo","data":null}`
		if oversize {
			body += strings.Repeat(" ", 4096)
		}
		req, err := http.NewRequest("POST", server.URL+"/rpc", io.NopCloser(strings.NewReader(body)))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.ContentLength = -1
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var result rpc.ResponseEnvelope
		err = json.NewDecoder(response.Body).Decode(&result)
		response.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != 200 {
			t.Errorf("default application error status changed: %d", response.StatusCode)
		}
		if oversize && result.Code != rpc.ErrPayloadTooLarge || !oversize && (result.Status != "ok" || result.Data != "alive") {
			t.Errorf("live intake/recovery failed: %+v", result)
		}
	}
}
func TestP2ABodyLimitsBeforeDispatch(t *testing.T) {
	const payload = `{"namespace":"limits","functionName":"echo","data":null}`
	for _, mode := range []string{"native", "unknown_length", "declared_oversize", "read_error", "exact"} {
		t.Run(mode, func(t *testing.T) {
			limit := 128
			if mode == "exact" {
				limit = len(payload)
			}
			app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}, MaxRequestBodySize: limit})
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "limits", FunctionName: "echo", Handler: func(_ *rpc.Context, input any) (any, error) {
				calls++
				if input != nil {
					t.Errorf("null changed: %#v", input)
				}
				return "ok", nil
			}})
			body := &countedBody{source: payload + strings.Repeat(" ", 4096), fail: mode == "read_error"}
			if mode == "read_error" || mode == "exact" {
				body.source = payload
			}
			var result rpc.ResponseEnvelope
			if mode == "native" {
				var ctx fasthttp.RequestCtx
				ctx.Request.SetRequestURI("/rpc")
				ctx.Request.Header.SetMethod("POST")
				ctx.Request.Header.SetContentType("application/json")
				ctx.Request.SetBodyString(body.source)
				app.Handler()(&ctx)
				if err := json.Unmarshal(ctx.Response.Body(), &result); err != nil {
					t.Fatal(err)
				}
			} else {
				req := httptest.NewRequest("POST", "http://localhost/rpc", body)
				req.Header.Set("Content-Type", "application/json")
				if mode == "declared_oversize" {
					req.ContentLength = 4096
				} else {
					req.ContentLength = -1
				}
				response := httptest.NewRecorder()
				app.NetHTTPHandler().ServeHTTP(response, req)
				if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
					t.Fatalf("response %s: %v", response.Body.String(), err)
				}
			}
			if mode == "exact" {
				if result.Status != "ok" || calls != 1 {
					t.Fatalf("exact limit rejected: %+v calls%d", result, calls)
				}
				return
			}
			expected := rpc.ErrPayloadTooLarge
			if mode == "read_error" {
				expected = rpc.ErrInvalidBody
			}
			if result.Status != "error" || result.Code != expected || calls != 0 {
				t.Errorf("body gate failed: %+v calls%d", result, calls)
			}
			if mode == "declared_oversize" && body.reads != 0 {
				t.Errorf("read declared oversized body: %d", body.read)
			}
			if mode == "unknown_length" && body.read > limit+1 {
				t.Errorf("overread: %d", body.read)
			}
		})
	}
}
