# Bound requests and own temporary resources


Inside `main`, pass a configured value to `rpc.New`, as in the [quickstart](quickstart.md):

```go
config := rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}, MaxRequestBodySize: 10 * 1024 * 1024, MaxMultipartFiles: 20}
```

| Control | Default | Meaning |
|---|---:|---|
| MaxRequestBodySize | 10,485,760 bytes | transport/body intake cap |
| MaxMultipartFiles | 20 | files per multipart request |
| ReadTimeout / WriteTimeout | 30s /30s | network I/O, not automatic user-code rollback |
| IdleTimeout | 60s | connection idle |
| schema.File().MaxSize | unset | per-file application constraint |
| MaxIPCFrameSize | 2,097,152 | LF/CRLF included for line frames; length prefix excluded from payload limit |
| Unix active connections | 128 | admission closes excess new connections |
| IPC read/write deadlines | 60s /30s | Unix frame I/O |

Native fasthttp buffers at the transport boundary, then application code streams
multipart parts. The net/http adaptor is not a zero-buffering guarantee. Body caps
do not bound aggregate memory under unlimited concurrency. A handler ignoring
shutdown/cancellation can delay completion. Generated IPC output is not newly capped.

## File ownership

| Resource | Who releases it? |
|---|---|
| Incoming framework temporary upload | framework after execution actually settles |
| Caller-created in-process file | caller, unless deliberately handed to a tracking owner |
| Persisted application copy | application storage lifecycle |
| Reader opened by a handler | handler must close it |

Persist/copy before returning. Do not hand temporary paths to unrelated background
work or manually double-clean framework files. [Uploads](uploads.md) ·
[All defaults](reference/limits.md) · [Troubleshooting](troubleshooting.md).
