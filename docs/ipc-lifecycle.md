# IPC connection lifecycle

```mermaid
sequenceDiagram
    participant N as Node example client
    participant S as Unix socket daemon
    participant E as Go engine
    N->>S: id, function, data, headers + LF
    S->>S: Bound frame, validate JSON
    S->>E: CallInMemory with server middleware
    E-->>S: Result or safe error
    S-->>N: Same id, status, data or error + LF
    N->>N: Settle matching pending call, clear timer
    Note over N,S: Close, malformed JSON or anonymous connection error retires connection
    N->>N: Reject pending callers, no automatic replay
```

[Working daemon/client](node-ipc.md) · [Bounds](limits.md).
