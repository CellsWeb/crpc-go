package rpc_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
)

func TestP1MultipartPanicCleanup(t *testing.T) {
	app := p1App(t, false)
	paths := make(chan string, 1)
	fn := p1Fn("upload", func(_ *rpc.Context, input any) (any, error) {
		file := input.(map[string]any)["file"].(*rpc.UploadedFile)
		paths <- file.TempPath()
		panic("private upload failure")
	})
	fn.ContentType = "multipart/form-data"
	app.RegisterFunction(fn)
	server := httptest.NewServer(app.NetHTTPHandler())
	defer server.Close()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("namespace", "security"); err != nil {
		t.Fatal(err)
	}
	if err := form.WriteField("functionName", "upload"); err != nil {
		t.Fatal(err)
	}
	file, err := form.CreateFormFile("file", "payload.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte{0, 255, 13, 10, 128}); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	response, err := http.Post(server.URL+"/rpc", form.FormDataContentType(), &body)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	wire, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	var envelope rpc.ResponseEnvelope
	if err := json.Unmarshal(wire, &envelope); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 || envelope.Code != rpc.ErrInternal || envelope.Message != "An unexpected error occurred on the server." {
		t.Fatalf("panic response: HTTP%d %s", response.StatusCode, wire)
	}
	select {
	case path := <-paths:
		if path == "" {
			t.Fatal("expected disk-backed multipart upload")
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("panic left upload %q behind: %v", path, err)
		}
	default:
		t.Fatal("handler did not receive upload")
	}
}
