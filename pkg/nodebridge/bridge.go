package nodebridge

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
)

// BridgeRequest represents an IPC call from Node.js
type BridgeRequest struct {
	ID       string            `json:"id"`
	Function string            `json:"function"`
	Data     any               `json:"data"`
	Headers  map[string]string `json:"headers,omitempty"`
}

// BridgeResponse represents the IPC response returned to Node.js
type BridgeResponse struct {
	ID      string `json:"id"`
	Status  string `json:"status"` // "ok" or "error"
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
	Details any    `json:"details,omitempty"`
}

// ServeStdio starts a JSON-line stdio server for parent Node.js child processes
func ServeStdio(app *rpc.CoreRPC) error {
	return serveStdio(app, os.Stdin, os.Stdout)
}

func serveStdio(app *rpc.CoreRPC, input io.Reader, output io.Writer) error {
	if err := app.ValidateIntegrity(); err != nil {
		return err
	}
	scanner := bufio.NewScanner(input)
	// Keep ScanLines' CRLF and final-EOF behavior, but count framing bytes too.
	// One lookahead byte distinguishes an exact-limit EOF line from overflow.
	scanner.Buffer(nil, MaxIPCFrameSize+1)
	scanner.Split(func(data []byte, atEOF bool) (int, []byte, error) {
		advance, token, err := bufio.ScanLines(data, atEOF)
		if advance > MaxIPCFrameSize || (advance == 0 && len(data) > MaxIPCFrameSize) {
			return 0, nil, bufio.ErrTooLong
		}
		return advance, token, err
	})
	writer := bufio.NewWriter(output)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var req BridgeRequest
		if err := json.Unmarshal(line, &req); err != nil {
			if err := sendBridgeResponse(writer, BridgeResponse{
				Status: "error",
				Error:  fmt.Sprintf("Invalid JSON: %v", err),
			}); err != nil {
				return err
			}
			continue
		}

		var output any
		err := app.CallInMemory(req.Function, req.Data, &output, rpc.CallOptions{
			Headers: req.Headers,
		})

		if err != nil {
			if err := sendBridgeResponse(writer, BridgeResponse{
				ID:     req.ID,
				Status: "error",
				Error:  err.Error(),
			}); err != nil {
				return err
			}
		} else {
			if err := sendBridgeResponse(writer, BridgeResponse{
				ID:     req.ID,
				Status: "ok",
				Data:   output,
			}); err != nil {
				return err
			}
		}
	}

	return scanner.Err()
}

// MaxIPCFrameSize limits IPC frames to 2 MiB. Line delimiters count toward the
// limit; the Unix length prefix is separate from its payload limit.
const MaxIPCFrameSize = 2 * 1024 * 1024

var errIPCFrameTooLarge = fmt.Errorf("Frame size exceeds limit of %d bytes", MaxIPCFrameSize)

// readLineFrame includes the newline in the existing size limit. Small frames borrow
// the reader buffer; long frames allocate one fixed, capped buffer without growing it.
func readLineFrame(reader *bufio.Reader) ([]byte, error) {
	fragment, err := reader.ReadSlice('\n')
	if len(fragment) > MaxIPCFrameSize {
		return nil, errIPCFrameTooLarge
	}
	if err != bufio.ErrBufferFull {
		return fragment, err
	}

	frame := make([]byte, MaxIPCFrameSize+1)
	n := copy(frame, fragment)
	for {
		// Near the limit, do not wait for ReadSlice to fill another whole fragment:
		// the very next byte may already prove that an unterminated frame is too large.
		if MaxIPCFrameSize-n < reader.Size() {
			b, readErr := reader.ReadByte()
			if readErr != nil {
				return frame[:n], readErr
			}
			frame[n] = b
			n++
			if n > MaxIPCFrameSize {
				return nil, errIPCFrameTooLarge
			}
			if b == '\n' {
				return frame[:n], nil
			}
			continue
		}
		fragment, err = reader.ReadSlice('\n')
		n += copy(frame[n:], fragment)
		if n > MaxIPCFrameSize {
			return nil, errIPCFrameTooLarge
		}
		if err != bufio.ErrBufferFull {
			return frame[:n], err
		}
	}
}

// ServeUnixSocket runs the default IPC daemon. Use ServeUnixSocketContext when
// the embedding process owns shutdown; no global signal handlers are installed.
func ServeUnixSocket(app *rpc.CoreRPC, socketPath string) error {
	return ServeUnixSocketContext(context.Background(), app, socketPath)
}

const maxIPCConnections = 128

// ServeUnixSocketContext stops admission and closes owned connections on cancel.
// It waits for already-running handlers and their resource cleanup to complete;
// arbitrary Go handlers cannot be forcibly interrupted safely.
func ServeUnixSocketContext(ctx context.Context, app *rpc.CoreRPC, socketPath string) error {
	if err := app.ValidateIntegrity(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	dir := filepath.Dir(socketPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create socket directory %q: %w", dir, err)
	}
	if before, err := os.Lstat(socketPath); err == nil {
		if before.Mode()&os.ModeSocket == 0 {
			return fmt.Errorf("cannot bind socket: path %q exists and is not a socket", socketPath)
		}
		conn, dialErr := net.DialTimeout("unix", socketPath, 100*time.Millisecond)
		if dialErr == nil {
			_ = conn.Close()
			return fmt.Errorf("cannot bind socket: path %q is already serving", socketPath)
		}
		if !errors.Is(dialErr, syscall.ECONNREFUSED) && !errors.Is(dialErr, os.ErrNotExist) {
			return fmt.Errorf("cannot inspect existing socket: %w", dialErr)
		}
		if current, statErr := os.Lstat(socketPath); statErr == nil {
			if !os.SameFile(before, current) {
				return fmt.Errorf("socket path changed during startup")
			}
			if err := os.Remove(socketPath); err != nil {
				return err
			}
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return statErr
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	ln, err := net.Listen("unix", socketPath)
	if err != nil {
		return err
	}
	ln.(*net.UnixListener).SetUnlinkOnClose(false)
	owned, err := os.Lstat(socketPath)
	if err != nil {
		_ = ln.Close()
		return err
	}
	defer func() {
		_ = ln.Close()
		if current, err := os.Lstat(socketPath); err == nil && os.SameFile(owned, current) {
			_ = os.Remove(socketPath)
		}
	}()
	if err := os.Chmod(socketPath, 0600); err != nil {
		return fmt.Errorf("failed to set socket permissions: %w", err)
	}
	var mu sync.Mutex
	connections := make(map[net.Conn]struct{})
	slots := make(chan struct{}, maxIPCConnections)
	var running sync.WaitGroup
	stop := func() {
		_ = ln.Close()
		mu.Lock()
		list := make([]net.Conn, 0, len(connections))
		for c := range connections {
			list = append(list, c)
		}
		mu.Unlock()
		for _, c := range list {
			_ = c.Close()
		}
	}
	done := make(chan struct{})
	defer close(done)
	defer func() { stop(); running.Wait() }()
	go func() {
		select {
		case <-ctx.Done():
			stop()
		case <-done:
		}
	}()
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		select {
		case slots <- struct{}{}:
		default:
			_ = conn.Close()
			continue
		}
		mu.Lock()
		if ctx.Err() != nil {
			mu.Unlock()
			_ = conn.Close()
			<-slots
			return ctx.Err()
		}
		connections[conn] = struct{}{}
		running.Add(1)
		mu.Unlock()
		go func() {
			defer running.Done()
			defer func() { mu.Lock(); delete(connections, conn); mu.Unlock(); <-slots }()
			handleSocketConn(app, conn)
		}()
	}
}

func handleSocketConn(app *rpc.CoreRPC, conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	for {
		if err := conn.SetReadDeadline(time.Now().Add(60 * time.Second)); err != nil {
			return
		}

		peek, err := reader.Peek(1)
		if err != nil {
			return
		}

		var payloadBytes []byte

		if peek[0] == '{' {
			// Newline-delimited JSON frame (bounded to MaxIPCFrameSize)
			line, err := readLineFrame(reader)
			if err == errIPCFrameTooLarge {
				if err := conn.SetWriteDeadline(time.Now().Add(30 * time.Second)); err != nil {
					return
				}
				if err := sendBridgeResponse(writer, BridgeResponse{
					Status: "error",
					Error:  err.Error(),
				}); err != nil {
					return
				}
				return
			}
			if err != nil {
				return
			}
			payloadBytes = line
		} else {
			// Length-prefixed frame: 4-byte big-endian uint32
			header := make([]byte, 4)
			if _, err := io.ReadFull(reader, header); err != nil {
				return
			}
			frameLen := binary.BigEndian.Uint32(header)
			if frameLen > MaxIPCFrameSize {
				if err := conn.SetWriteDeadline(time.Now().Add(30 * time.Second)); err != nil {
					return
				}
				if err := sendBridgeResponse(writer, BridgeResponse{
					Status: "error",
					Error:  fmt.Sprintf("Frame length %d exceeds limit of %d bytes", frameLen, MaxIPCFrameSize),
				}); err != nil {
					return
				}
				return
			}
			buf := make([]byte, frameLen)
			if _, err := io.ReadFull(reader, buf); err != nil {
				return
			}
			payloadBytes = buf
		}

		var req BridgeRequest
		if err := json.Unmarshal(payloadBytes, &req); err != nil {
			if err := conn.SetWriteDeadline(time.Now().Add(30 * time.Second)); err != nil {
				return
			}
			if err := sendBridgeResponse(writer, BridgeResponse{
				Status: "error",
				Error:  fmt.Sprintf("Invalid JSON: %v", err),
			}); err != nil {
				return
			}
			continue
		}

		var output any
		callErr := app.CallInMemory(req.Function, req.Data, &output, rpc.CallOptions{
			Headers: req.Headers,
		})

		if err := conn.SetWriteDeadline(time.Now().Add(30 * time.Second)); err != nil {
			return
		}
		if callErr != nil {
			if err := sendBridgeResponse(writer, BridgeResponse{
				ID:     req.ID,
				Status: "error",
				Error:  callErr.Error(),
			}); err != nil {
				return
			}
		} else {
			if err := sendBridgeResponse(writer, BridgeResponse{
				ID:     req.ID,
				Status: "ok",
				Data:   output,
			}); err != nil {
				return
			}
		}
	}
}

func marshalBridgeResponse(resp BridgeResponse) (data []byte, err error) {
	defer func() {
		if value := recover(); value != nil {
			err = fmt.Errorf("IPC response serialization panic: %v", value)
		}
	}()
	return json.Marshal(resp)
}

func sendBridgeResponse(w *bufio.Writer, resp BridgeResponse) error {
	data, err := marshalBridgeResponse(resp)
	if err != nil {
		data, err = json.Marshal(BridgeResponse{ID: resp.ID, Status: "error", Error: "Failed to serialize IPC response"})
		if err != nil {
			return err
		}
	}
	if _, err = w.Write(data); err != nil {
		return err
	}
	if err = w.WriteByte('\n'); err != nil {
		return err
	}
	return w.Flush()
}
