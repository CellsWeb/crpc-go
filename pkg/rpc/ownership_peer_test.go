package rpc_test

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
)

// Go executes this pipeline synchronously, without Node's Promise.race. A
// disconnected HTTP caller must not make deferred cleanup race its live handler.
func TestP2AGoUploadOwnershipUntilHandlerReturns(t *testing.T) {
	app := p1App(t, false)
	entered := make(chan *rpc.UploadedFile, 1)
	release := make(chan struct{})
	var once sync.Once
	type result struct {
		bytes []byte
		err   error
	}
	observed := make(chan result, 1)
	fn := p1Fn("ownedUpload", func(_ *rpc.Context, input any) (any, error) {
		file := input.(map[string]any)["file"].(*rpc.UploadedFile)
		entered <- file
		<-release
		data, err := file.Bytes()
		observed <- result{data, err}
		return "done", err
	})
	fn.ContentType = "multipart/form-data"
	app.RegisterFunction(fn)
	server := httptest.NewServer(app.NetHTTPHandler())
	defer func() { once.Do(func() { close(release) }); server.Close() }()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("namespace", "security"); err != nil {
		t.Fatal(err)
	}
	if err := form.WriteField("functionName", "ownedUpload"); err != nil {
		t.Fatal(err)
	}
	file, err := form.CreateFormFile("file", "owned.bin")
	if err != nil {
		t.Fatal(err)
	}
	expected := []byte{0, 255, 13, 10, 128}
	if _, err := file.Write(expected); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", server.URL+"/rpc", &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	client := make(chan error, 1)
	go func() {
		response, err := http.DefaultClient.Do(req)
		if response != nil {
			_, _ = io.Copy(io.Discard, response.Body)
			response.Body.Close()
		}
		client <- err
	}()
	var upload *rpc.UploadedFile
	select {
	case upload = <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not receive upload")
	}
	cancel()
	select {
	case err := <-client:
		if err == nil {
			t.Error("caller did not cancel")
		}
	case <-time.After(time.Second):
		t.Fatal("caller did not stop")
	}
	if _, err := os.Stat(upload.TempPath()); err != nil {
		t.Fatalf("premature unlink: %v", err)
	}
	once.Do(func() { close(release) })
	select {
	case result := <-observed:
		if result.err != nil || !bytes.Equal(result.bytes, expected) {
			t.Fatalf("handler lost file: %v %v", result.bytes, result.err)
		}
	case <-time.After(time.Second):
		t.Fatal("handler did not finish")
	}
	deadline := time.Now().Add(time.Second)
	for {
		_, err := os.Stat(upload.TempPath())
		if os.IsNotExist(err) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("handler completion did not release upload")
		}
		time.Sleep(time.Millisecond)
	}
}
