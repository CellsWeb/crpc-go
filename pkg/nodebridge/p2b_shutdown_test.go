package nodebridge

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func waitSocket(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if info, err := os.Stat(path); err == nil && info.Mode()&os.ModeSocket != 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("socket startup timeout")
		}
		time.Sleep(time.Millisecond)
	}
}
func TestP2BUnixShutdownAndOwnership(t *testing.T) {
	app, e := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}})
	if e != nil {
		t.Fatal(e)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseHandler := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseHandler()
	owned := filepath.Join(t.TempDir(), "owned")
	app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "life", FunctionName: "block", Handler: func(ctx *rpc.Context, _ any) (any, error) {
		_ = os.WriteFile(owned, []byte("owned"), 0600)
		ctx.TrackFile(rpc.NewUploadedFile("owned", "text/plain", nil, owned))
		close(started)
		<-release
		return true, nil
	}})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	path := filepath.Join(t.TempDir(), "rpc.sock")
	done := make(chan error, 1)
	go func() { done <- ServeUnixSocketContext(ctx, app, path) }()
	waitSocket(t, path)
	c, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = c.Write([]byte("{\"id\":\"hold\",\"function\":\"life.block\"}\n"))
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("handler not started")
	}
	// A second server cannot unlink a live daemon's path.
	secondCtx, stop := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer stop()
	if err := ServeUnixSocketContext(secondCtx, app, path); err == nil || !bytes.Contains([]byte(err.Error()), []byte("already serving")) {
		t.Errorf("live socket replaced: %v", err)
	}
	cancel()
	_ = c.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := bufio.NewReader(c).ReadByte(); err == nil {
		t.Error("shutdown left client open")
	}
	select {
	case err := <-done:
		t.Errorf("shutdown returned while handler owns files: %v", err)
	default:
	}
	if _, err := os.Stat(owned); err != nil {
		t.Error("premature upload cleanup", err)
	}
	// Preserve an unrelated replacement path during delayed shutdown.
	_ = os.Remove(path)
	if err := os.WriteFile(path, []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	releaseHandler()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("shutdown error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("shutdown did not join handler")
	}
	if _, err := os.Stat(owned); !os.IsNotExist(err) {
		t.Error("handler file leaked", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "replacement" {
		t.Error("deleted replacement socket path", err)
	}
}
func TestP2BStdioBrokenWriterStopsCalls(t *testing.T) {
	app, e := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}})
	if e != nil {
		t.Fatal(e)
	}
	var calls atomic.Int32
	app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "life", FunctionName: "read", Handler: func(*rpc.Context, any) (any, error) { calls.Add(1); return true, nil }})
	c := &failedWriterConn{}
	err := serveStdio(app, bytes.NewBufferString("{\"id\":\"first\",\"function\":\"life.read\"}\n{\"id\":\"second\",\"function\":\"life.read\"}\n"), c)
	if !errors.Is(err, io.ErrClosedPipe) || calls.Load() != 1 {
		t.Errorf("stdio execution after write failure: calls%d err%v", calls.Load(), err)
	}
}
func TestP2BIPCTrackedCleanup(t *testing.T) {
	app, e := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}})
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []string{"success", "error", "panic"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "owned")
			var created atomic.Bool
			app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "cleanup", FunctionName: mode, Handler: func(ctx *rpc.Context, _ any) (any, error) {
				_ = os.WriteFile(path, []byte("owned"), 0600)
				ctx.TrackFile(rpc.NewUploadedFile("owned", "text/plain", nil, path))
				created.Store(true)
				if mode == "error" {
					return nil, errors.New("private")
				}
				if mode == "panic" {
					panic("private")
				}
				return true, nil
			}})
			for _, transport := range []string{"stdio", "unix"} {
				created.Store(false)
				request := []byte("{\"id\":\"same\",\"function\":\"cleanup." + mode + "\"}\n")
				var line []byte
				if transport == "stdio" {
					var out bytes.Buffer
					if err := serveStdio(app, bytes.NewReader(request), &out); err != nil {
						t.Fatal(err)
					}
					line = out.Bytes()
				} else {
					c, reader := newPayloadSocket(t, app)
					_ = c.SetDeadline(time.Now().Add(time.Second))
					_, _ = c.Write(request)
					var err error
					line, err = reader.ReadBytes('\n')
					_ = c.Close()
					if err != nil {
						t.Fatal(err)
					}
				}
				var out BridgeResponse
				if err := json.Unmarshal(line, &out); err != nil || out.ID != "same" {
					t.Errorf("invalid response: %s %v", line, err)
				}
				if !created.Load() {
					t.Error("resource-owning IPC handler did not execute")
				}
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Errorf("%s owned file leaked: %v", transport, err)
				}
			}
		})
	}
}
