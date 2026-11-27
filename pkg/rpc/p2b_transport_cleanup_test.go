package rpc_test

import (
	"bytes"
	"errors"
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestP2BMultipartTransportOwnership(t *testing.T) {
	for _, transport := range []string{"nethttp", "native"} {
		for _, mode := range []string{"success", "error", "panic"} {
			t.Run(transport+"_"+mode, func(t *testing.T) {
				app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}, MaxRequestBodySize: 32 * 1024 * 1024})
				if err != nil {
					t.Fatal(err)
				}
				paths := make(chan [2]string, 1)
				app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "cleanup", FunctionName: "large", ContentType: "multipart/form-data", Handler: func(ctx *rpc.Context, input any) (any, error) {
					form, err := ctx.Raw().Request.MultipartForm()
					if err != nil {
						return nil, err
					}
					source, err := form.File["file"][0].Open()
					if err != nil {
						return nil, err
					}
					defer source.Close()
					// The adaptor's bounded read creates an in-memory form; native fasthttp
					// may already have spilled it. Test the actual backing, not an assumption.
					backing := ""
					if disk, ok := source.(*os.File); ok {
						backing = disk.Name()
					}
					owned := input.(map[string]any)["file"].(*rpc.UploadedFile).TempPath()
					if _, err := os.Stat(owned); err != nil {
						t.Error("missing app-owned file during handler", err)
					}
					t.Logf("backing=%T fileBytes=%d transportDisk=%t", source, form.File["file"][0].Size, backing != "")
					paths <- [2]string{backing, owned}
					if mode == "error" {
						return nil, errors.New("private resource fixture")
					}
					if mode == "panic" {
						panic("private resource fixture")
					}
					return true, nil
				}})
				var base string
				if transport == "nethttp" {
					server := httptest.NewServer(app.NetHTTPHandler())
					defer server.Close()
					base = server.URL
				} else {
					ln, err := net.Listen("tcp4", "127.0.0.1:0")
					if err != nil {
						t.Fatal(err)
					}
					done := make(chan error, 1)
					go func() { done <- app.Serve(ln) }()
					base = "http://" + ln.Addr().String()
					defer func() {
						_ = app.Shutdown()
						_ = ln.Close()
						select {
						case <-done:
						case <-time.After(time.Second):
							t.Error("native server did not stop")
						}
					}()
				}
				var body bytes.Buffer
				form := multipart.NewWriter(&body)
				_ = form.WriteField("namespace", "cleanup")
				_ = form.WriteField("functionName", "large")
				file, err := form.CreateFormFile("file", "large.bin")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := io.CopyN(file, infiniteBytes{}, 17*1024*1024); err != nil {
					t.Fatal(err)
				}
				_ = form.Close()
				request, err := http.NewRequest("POST", base+"/rpc", &body)
				if err != nil {
					t.Fatal(err)
				}
				request.Header.Set("Content-Type", form.FormDataContentType())
				request.Header.Set("X-CRPC-Namespace", "cleanup")
				request.Header.Set("X-CRPC-Function", "large")
				client := &http.Client{Timeout: 5 * time.Second}
				response, err := client.Do(request)
				if err != nil {
					t.Fatal(err)
				}
				wire, _ := io.ReadAll(response.Body)
				_ = response.Body.Close()
				client.CloseIdleConnections()
				if response.StatusCode != 200 {
					t.Fatalf("HTTP%d %s", response.StatusCode, wire)
				}
				var pair [2]string
				select {
				case pair = <-paths:
				case <-time.After(time.Second):
					t.Fatalf("resource-owning handler did not execute: %s", wire)
				}
				for _, path := range pair {
					if path == "" {
						continue
					}
					defer os.Remove(path)
					deadline := time.Now().Add(time.Second)
					for {
						_, err := os.Stat(path)
						if os.IsNotExist(err) {
							break
						}
						if time.Now().After(deadline) {
							t.Errorf("request-owned multipart file leaked: %s (%v)", path, err)
							break
						}
						time.Sleep(time.Millisecond)
					}
				}
			})
		}
	}
}

type infiniteBytes struct{}

func (infiniteBytes) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'x'
	}
	return len(p), nil
}
