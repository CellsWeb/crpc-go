package nodebridge

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestP2BUnixAdmission(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	socket := filepath.Join(t.TempDir(), "rpc.sock")
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestP1BridgeChild$")
	cmd.Env = append(os.Environ(), "CRPC_P1_BRIDGE_CHILD="+socket, "GORACE=atexit_sleep_ms=0")
	var diagnostic bytes.Buffer
	cmd.Stderr = &diagnostic
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	var connections []net.Conn
	defer func() {
		for _, c := range connections {
			_ = c.Close()
		}
	}()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, err := os.Stat(socket); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("socket not ready")
		}
		time.Sleep(time.Millisecond)
	}
	for i := 0; i < 128; i++ {
		c, err := net.Dial("unix", socket)
		if err != nil {
			t.Fatal(err)
		}
		connections = append(connections, c)
	}
	excess, err := net.Dial("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer excess.Close()
	_ = excess.SetDeadline(time.Now().Add(time.Second))
	_, _ = excess.Write([]byte("{\"id\":\"over\",\"function\":\"security.healthy\"}\n"))
	line, err := bufio.NewReader(excess).ReadBytes('\n')
	if err == nil {
		t.Errorf("unbounded admission accepted extra connection: %s", line)
	} else if e, ok := err.(net.Error); ok && e.Timeout() {
		t.Error("overloaded socket was left open instead of rejected")
	}
	first := connections[0]
	_ = first.SetDeadline(time.Now().Add(time.Second))
	_, _ = first.Write([]byte("{\"id\":\"existing\",\"function\":\"security.healthy\",\"data\":true}\n"))
	line, err = bufio.NewReader(first).ReadBytes('\n')
	var response BridgeResponse
	if err != nil || json.Unmarshal(line, &response) != nil || response.ID != "existing" || response.Status != "ok" {
		t.Errorf("admission broke an accepted connection: %s %v", line, err)
	}
}
