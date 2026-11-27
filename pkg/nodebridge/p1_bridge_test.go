package nodebridge

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
)

func p1BridgeApp(t *testing.T) *rpc.CoreRPC {
	t.Helper()
	app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{AllowOrigins: []string{"*"}}})
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterMiddleware("panic", "", func(*rpc.Context, map[string]string, map[string]any) error { panic("private-ipc-panic") }, nil, nil)
	for _, name := range []string{"unexpected", "panic", "middleware", "operational", "healthy"} {
		fn := &rpc.FunctionDefinition{Namespace: "security", FunctionName: name, Handler: func(_ *rpc.Context, input any) (any, error) {
			switch name {
			case "unexpected":
				return nil, errors.New("private-ipc-error")
			case "panic":
				panic("private-ipc-panic")
			case "operational":
				return nil, rpc.NewError(rpc.ErrForbidden, "safe denial")
			}
			return input, nil
		}}
		if name == "middleware" {
			fn.Middlewares = rpc.DefineMiddlewares(rpc.M("panic", nil))
		}
		app.RegisterFunction(fn)
	}
	return app
}

func TestP1BridgeChild(t *testing.T) {
	mode := os.Getenv("CRPC_P1_BRIDGE_CHILD")
	if mode == "" {
		return
	}
	app := p1BridgeApp(t)
	var err error
	if mode == "stdio" {
		err = ServeStdio(app)
	} else {
		err = ServeUnixSocket(app, mode)
	}
	if err != nil {
		t.Fatal(err)
	}
	os.Exit(0)
}

func TestP1BridgeRecoveryAndProjection(t *testing.T) {
	for _, transport := range []string{"stdio", "unix"} {
		t.Run(transport, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			mode := "stdio"
			if transport == "unix" {
				mode = filepath.Join(t.TempDir(), "rpc.sock")
			}
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestP1BridgeChild$")
			cmd.Env = append(os.Environ(), "CRPC_P1_BRIDGE_CHILD="+mode, "GORACE=atexit_sleep_ms=0")
			var diagnostic bytes.Buffer
			cmd.Stderr = &diagnostic
			input, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			output, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			waited := false
			t.Cleanup(func() {
				input.Close()
				if !waited {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
			})
			reader := bufio.NewReader(output)
			write := func(frame []byte) error { _, err := input.Write(frame); return err }
			var socket net.Conn
			if transport == "unix" {
				deadline := time.Now().Add(5 * time.Second)
				for time.Now().Before(deadline) {
					socket, err = net.DialTimeout("unix", mode, 100*time.Millisecond)
					if err == nil {
						break
					}
					time.Sleep(10 * time.Millisecond)
				}
				if err != nil {
					t.Fatal(err)
				}
				defer socket.Close()
				_ = socket.SetDeadline(time.Now().Add(5 * time.Second))
				reader = bufio.NewReader(socket)
				write = func(frame []byte) error { _, err := socket.Write(frame); return err }
			}
			for i, name := range []string{"unexpected", "healthy", "panic", "healthy", "middleware", "healthy", "operational", "healthy"} {
				id := name + string(rune('a'+i))
				payload, _ := json.Marshal(BridgeRequest{ID: id, Function: "security." + name, Data: []any{false, nil, "alive"}})
				if transport == "unix" && i%2 == 0 {
					frame := make([]byte, 4+len(payload))
					binary.BigEndian.PutUint32(frame, uint32(len(payload)))
					copy(frame[4:], payload)
					payload = frame
				} else {
					payload = append(payload, '\n')
				}
				if err := write(payload); err != nil {
					t.Fatal(err)
				}
				line, err := reader.ReadBytes('\n')
				if err != nil {
					t.Fatalf("daemon failed after %s: %v", name, err)
				}
				var response BridgeResponse
				if err := json.Unmarshal(line, &response); err != nil {
					t.Fatal(err)
				}
				if response.ID != id || strings.Contains(string(line), "private-ipc") {
					t.Fatalf("unsafe or uncorrelated IPC: %s", line)
				}
				switch name {
				case "healthy":
					if response.Status != "ok" {
						t.Fatal(string(line))
					}
				case "operational":
					if response.Error != "[forbidden] safe denial" {
						t.Fatal(string(line))
					}
				default:
					if response.Status != "error" || response.Error != "[internal_error] An unexpected error occurred on the server." {
						t.Fatal(string(line))
					}
				}
			}
			if transport == "stdio" {
				input.Close()
				if err := cmd.Wait(); err != nil {
					t.Fatal(err)
				}
			} else {
				socket.Close()
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
			waited = true
			if !strings.Contains(diagnostic.String(), "private-ipc-error") || !strings.Contains(diagnostic.String(), "private-ipc-panic") || !strings.Contains(diagnostic.String(), "requestId=crpc_") || !strings.Contains(diagnostic.String(), "goroutine") {
				t.Error("missing private correlated stack/error diagnostics")
			}
		})
	}
}
