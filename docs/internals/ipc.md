# Unix/stdio bridge and Node client lifecycle

Source: [pkg/nodebridge/bridge.go](https://github.com/CellsWeb/crpc-go/blob/main/pkg/nodebridge/bridge.go),
[example-node/src/client.ts](https://github.com/CellsWeb/crpc-go/blob/main/example-node/src/client.ts) and
[pkg/nodebridge/ts_gen.go](https://github.com/CellsWeb/crpc-go/blob/main/pkg/nodebridge/ts_gen.go). The Node HTTP SDK and this example Unix
client are different clients; do not mix their envelopes or file support.

## Wire shape and dispatch

BridgeRequest has id, function, data and optional headers. Function is the combined
key. Both bridge paths call CallInMemory with supplied headers and an output
target; no remote skipMiddlewares/context values populate trusted Context.
BridgeResponse has id/status and optional data/error/details. The bridge currently
returns an error string rather than the complete HTTP code/meta envelope. Its data
omitempty means nil output may omit data; explicit input null preservation is a
separate guarantee. Type declarations are generated from app.Functions(), not
Node filesystem discovery.

## Unix framing and daemon ownership

ServeUnixSocket prepares a parent directory, refuses to replace non-socket paths,
checks for a stale socket path, binds and chmods the socket 0600. Its listener/socket
cleanup is deferred when the function returns; abrupt process death may leave a
socket path for the next startup to inspect. Use an application-owned location
and supervisor policy. HTTP app shutdown does not stop this separate listener. The P2-B candidate adds
ServeUnixSocketContext for the process that owns its cancellation.

Each accepted connection gets a goroutine; within that connection, the loop reads
one frame, executes CallInMemory and writes a response before reading the next.
The client can have several pending IDs, but this server loop does not launch a
new goroutine for every frame on that same connection.

- First-byte '{' selects newline JSON; otherwise the reader expects a4-byte
  big-endian length prefix. Emit compact object lines as the Node client does;
  do not assume arbitrary leading whitespace selects newline mode.
- MaxIPCFrameSize is **2,097,152 bytes**. Newline counts in the line limit; the
  four-byte prefix is separate from the length-framed payload maximum.
- readLineFrame uses buffered fragments and at most a capped overflow buffer,
  rejecting oversized/no-newline streams before unlimited allocation.
- Read deadlines are reset to60s for each frame; write deadlines are30s. Partial
  EOF/deadline/frame errors retire the connection. Valid framing with malformed
  request JSON yields an anonymous error and can continue at the next frame.
- Responses are JSON-Lines for both accepted request framing modes.

ServeStdio uses bufio.Scanner with the same **2,097,152-byte** line-frame limit,
including LF or CRLF delimiters. One bounded lookahead byte distinguishes an
exact-limit final EOF line from overflow; it does not increase the frame limit.
Scanner retains its existing blank-line/CRLF handling and accepts a final line
without a newline at EOF, unlike Unix framing. Oversized input returns
bufio.ErrTooLong and stops serving without a response envelope; the parent owns
process shutdown. Malformed JSON within the limit returns an anonymous error and
can continue at the next line. Stdio does not accept Unix length-prefixed frames.

## Client connection generations and pending requests

```mermaid
sequenceDiagram
  participant A as Application
  participant C as GoRpcClient
  participant S as Unix socket
  participant G as Go bridge
  A->>C: call(function, data, headers)
  C->>S: Connect once / allocate UUID and timer
  S->>G: JSON line
  G->>G: CallInMemory with middleware and schemas
  G-->>C: ID-correlated JSON line
  C->>C: Delete pending ID / clear timer
  C-->>A: Resolve data or reject RpcError
  opt Socket close / anonymous error / corrupt response
    C->>C: Retire generation / detach listeners / reject all pending
    C-->>A: network_error, no replay
  end
```

connect coalesces simultaneous connection attempts and ties event handlers to the
owning socket generation. settleRequest removes the ID before clearing its timer
and resolving/rejecting, so late replies cannot double-settle it. disconnect
closes readline/socket resources, clears the current generation and rejects all
its pending callers. Older socket events cannot retire a newer connection.

Malformed response JSON is stream corruption: reject affected pending calls and
retire that socket. Anonymous id:""/missing-ID error envelopes are connection-
level failures, not an error assigned arbitrarily to one request. Ordinary valid
matched errors remain RPC errors, timeouts settle the matching request and later
calls can reconnect. Failed calls are never automatically replayed. Some
syntactically valid non-envelope/unmatched responses are ignored by the current
parser; do not claim universal envelope validation or new wire conventions.

Use the [public IPC usage guide](../node-ipc.md), build the maintained client and
matching crpc.d.ts together, and inspect real-daemon/fault-proxy tests in
[the testing map](testing.md). IPC transports JSON, not live HTTP File/Blob objects.

## P2-B candidate: admission, shutdown and response I/O

The unpublished candidate limits each Unix listener to128 accepted active/idle
connections. Excess accepted sockets close promptly without allocating a request
handler goroutine or inventing an RPC envelope/ID. A slot remains occupied while
its existing handler executes, even if the peer disconnects. Frames on each
connection still execute sequentially; failed writes/flushes/deadline setup retire
the connection and cannot trigger later buffered calls. Stdio returns output errors
instead of continuing execution after a failed flush. Serialization failure writes
a safe error string in the existing ID-correlated BridgeResponse, never an empty
newline; valid anonymous malformed-JSON responses and blank-line policy remain.

ServeUnixSocketContext(ctx, app, path) is additive; the existing ServeUnixSocket
signature delegates with a background context and installs no global signal
handlers. Cancellation stops admission, closes owned connections, then joins
running handlers so their Context cleanup can finish. Arbitrary Go handlers cannot
be forcibly interrupted; an uncooperative handler can delay return indefinitely.
The application controls its context/supervisor policy. No calls are replayed.

Startup refuses an active daemon's socket and removes only a confirmed stale one.
Shutdown unlinks only the socket inode it created; a replacement path is preserved.
Normal completion/EOF/error paths close owned connections and release admission.
The existing2,097,152-byte *request* limits and delimiter/prefix rules are unchanged;
no new outbound-size contract is imposed. Response serialization still allocates
caller-output-sized memory, so applications must bound their outputs too. The
connection cap is not a byte-weighted global memory budget or handler cancellation.
