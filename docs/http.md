# Integrate with HTTP

The same registered application exposes native fasthttp and standard net/http.

=== "Native fasthttp"

    ```go
    log.Fatal(app.ListenAndServe())
    ```

=== "net/http adaptor"

    ```go
    log.Fatal(http.ListenAndServe(":4000", app.NetHTTPHandler()))
    ```

Use either branch after constructing app as in the [complete quickstart](quickstart.md).
Import log and net/http for the second branch. Handler() supplies a
fasthttp.RequestHandler; Serve(net.Listener) uses your existing listener.

Custom routes are server-owned:

```go
app.GET("/health", func(c *rpc.HTTPContext) error { return c.SendString("OK") })
```

| Contract | Default |
|---|---|
| RPC endpoint | Config.RpcPath is required |
| CORS | explicit non-nil policy required |
| application errors | HTTP 200; optional UseHttpStatusCodes maps codes |
| unknown HTTP route | HTTP 404 |
| docs | Config.DocsEnabled=false in raw SDK; generated server has env defaults |
| shutdown | app.Shutdown; cooperative application resource ownership still matters |

[Custom route API](custom-routes.md) · [Complete Config](configuration.md) ·
[HTTP lifecycle diagram](architecture.md).

## HTTP dispatch

```mermaid
flowchart LR
    S[Socket] --> F[fasthttp server or net/http adaptor]
    F --> B[Configured body limit]
    B --> R[Registered route]
    R --> M[Ordered middleware]
    M --> V[Validate input]
    V --> H[Handler]
    H --> O[Validate and serialize output]
    O --> E[RPC envelope and telemetry]
    E --> C[Cleanup owned resources]
```

The native server may buffer transport bytes before application multipart
streaming. An application limit does not promise zero buffering.
