package rpc

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"runtime"
	"testing"

	"github.com/valyala/fasthttp"
)

func cachedMultipart(t testing.TB, fileBytes int) *fasthttp.RequestCtx {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("namespace", "limits"); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("functionName", "upload"); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreateFormFile("file", "sample.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = part.Write(bytes.Repeat([]byte{'x'}, fileBytes)); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	var wire bytes.Buffer
	fmt.Fprintf(&wire, "POST /rpc HTTP/1.1\r\nHost: localhost\r\nContent-Type: %s\r\nContent-Length: %d\r\n\r\n", writer.FormDataContentType(), body.Len())
	wire.Write(body.Bytes())
	ctx := new(fasthttp.RequestCtx)
	if err = ctx.Request.Read(bufio.NewReader(&wire)); err != nil {
		t.Fatal(err)
	}
	form, err := ctx.MultipartForm()
	if err != nil || len(form.File["file"]) != 1 {
		t.Fatalf("cached multipart: %v", err)
	}
	t.Cleanup(ctx.Request.RemoveMultipartFormFiles)
	return ctx
}

func TestMultipartSizeCheckDoesNotAllocateFileSizedBuffer(t *testing.T) {
	const fileBytes = 1024 * 1024
	ctx := cachedMultipart(t, fileBytes)
	app, err := New(Config{RpcPath: "/rpc", CORS: &CorsConfig{}, MaxRequestBodySize: 2 * fileBytes})
	if err != nil {
		t.Fatal(err)
	}
	if err = app.readRPCBody(ctx); err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	const checks = 8
	for i := 0; i < checks; i++ {
		if err = app.readRPCBody(ctx); err != nil {
			t.Fatal(err)
		}
	}
	runtime.ReadMemStats(&after)
	perCheck := (after.TotalAlloc - before.TotalAlloc) / checks
	t.Logf("size-check allocated bytes/op: %d", perCheck)
	// A size check must not reconstruct another full upload in memory. Allow
	// generous fixed metadata/copy-buffer overhead; this is not a timing test.
	if perCheck > fileBytes/2 {
		t.Fatalf("size check allocated another file-sized buffer: %d bytes/op", perCheck)
	}
}

func TestMultipartSizeCheckCachedFormBounds(t *testing.T) {
	for _, length := range []int{-1, 1, 8192} {
		t.Run(fmt.Sprint(length), func(t *testing.T) {
			ctx := cachedMultipart(t, 4096)
			exact := len(ctx.PostBody())
			ctx.Request.Header.SetContentLength(length)
			for _, limit := range []int{exact - 1, exact, exact + 1} {
				app, err := New(Config{RpcPath: "/rpc", CORS: &CorsConfig{}, MaxRequestBodySize: limit})
				if err != nil {
					t.Fatal(err)
				}
				err = app.readRPCBody(ctx)
				if length > limit || limit < exact {
					var appErr *AppError
					if !errors.As(err, &appErr) || appErr.Code != ErrPayloadTooLarge {
						t.Fatalf("length%d limit%d: expected payload_too_large, got %v", length, limit, err)
					}
				} else if err != nil {
					t.Fatalf("length%d exact%d limit%d rejected: %v", length, exact, limit, err)
				}
			}
		})
	}
}

// A source-file failure is a server error, not a client framing error. Retain
// the existing envelope/status classification even when counting detects it
// earlier than Phase2's attempt to open the cached multipart file.
func TestMultipartCountingPreservesSourceFailureEnvelope(t *testing.T) {
	for _, statusMode := range []bool{false, true} {
		t.Run(fmt.Sprint(statusMode), func(t *testing.T) {
			ctx := cachedMultipart(t, 17*1024*1024)
			form, err := ctx.MultipartForm()
			if err != nil {
				t.Fatal(err)
			}
			source, err := form.File["file"][0].Open()
			if err != nil {
				t.Fatal(err)
			}
			named, ok := source.(interface{ Name() string })
			if !ok {
				source.Close()
				t.Fatal("expected disk-spilled source")
			}
			path := named.Name()
			source.Close()
			if err = os.Remove(path); err != nil {
				t.Fatal(err)
			}
			events := []TelemetryEvent{}
			app, err := New(Config{RpcPath: "/rpc", CORS: &CorsConfig{}, MaxRequestBodySize: 20 * 1024 * 1024, UseHttpStatusCodes: statusMode, TelemetryHooks: []TelemetryHook{func(e TelemetryEvent) { events = append(events, e) }}})
			if err != nil {
				t.Fatal(err)
			}
			app.RegisterFunction(&FunctionDefinition{Namespace: "limits", FunctionName: "upload", ContentType: "multipart/form-data", Handler: func(*Context, any) (any, error) { t.Error("handler executed after source failure"); return nil, nil }})
			ctx.Request.Header.Set("X-CRPC-Namespace", "limits")
			ctx.Request.Header.Set("X-CRPC-Function", "upload")
			app.Handler()(ctx)
			var result ResponseEnvelope
			if err = json.Unmarshal(ctx.Response.Body(), &result); err != nil {
				t.Fatal(err)
			}
			expectedStatus := 200
			if statusMode {
				expectedStatus = 500
			}
			if result.Status != "error" || result.Code != ErrInternal || ctx.Response.StatusCode() != expectedStatus || len(events) != 1 || events[0].Status != "error" || events[0].ErrorCode != ErrInternal {
				t.Fatalf("source failure envelope/status/telemetry changed: %s status%d events%+v", ctx.Response.Body(), ctx.Response.StatusCode(), events)
			}
			if bytes.Contains(ctx.Response.Body(), []byte(path)) {
				t.Fatal("private source path exposed")
			}
		})
	}
}
