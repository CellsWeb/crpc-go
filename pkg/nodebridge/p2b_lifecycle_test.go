package nodebridge

import (
	"bufio"
	"bytes"
	"encoding/json"
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"io"
	"net"
	"testing"
	"time"
)

type failedWriterConn struct {
	input  *bytes.Reader
	calls  int
	closed bool
}

func (c *failedWriterConn) Read(p []byte) (int, error)     { return c.input.Read(p) }
func (c *failedWriterConn) Write([]byte) (int, error)      { c.calls++; return 0, io.ErrClosedPipe }
func (c *failedWriterConn) Close() error                   { c.closed = true; return nil }
func (*failedWriterConn) LocalAddr() net.Addr              { return &net.UnixAddr{Net: "unix"} }
func (*failedWriterConn) RemoteAddr() net.Addr             { return &net.UnixAddr{Net: "unix"} }
func (*failedWriterConn) SetDeadline(time.Time) error      { return nil }
func (*failedWriterConn) SetReadDeadline(time.Time) error  { return nil }
func (*failedWriterConn) SetWriteDeadline(time.Time) error { return nil }
func TestP2BBridgeSerializationFallback(t *testing.T) {
	var out bytes.Buffer
	sendBridgeResponse(bufio.NewWriter(&out), BridgeResponse{ID: "same-id", Status: "ok", Data: make(chan int)})
	var response BridgeResponse
	if err := json.Unmarshal(out.Bytes(), &response); err != nil || response.ID != "same-id" || response.Status != "error" || response.Error == "" {
		t.Errorf("not a correlated error frame: %q %v", out.String(), err)
	}
}
func TestP2BBridgeWriteFailureStopsExecution(t *testing.T) {
	app, e := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}})
	if e != nil {
		t.Fatal(e)
	}
	calls := 0
	app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "lifecycle", FunctionName: "read", Handler: func(*rpc.Context, any) (any, error) { calls++; return true, nil }})
	c := &failedWriterConn{input: bytes.NewReader([]byte("{\"id\":\"first\",\"function\":\"lifecycle.read\"}\n{\"id\":\"second\",\"function\":\"lifecycle.read\"}\n"))}
	handleSocketConn(app, c)
	if calls != 1 || !c.closed {
		t.Errorf("executed after disconnect/write failure: calls=%d closed=%v", calls, c.closed)
	}
}
