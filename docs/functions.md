# Register a typed function

Go registration is explicit. `rpc.Register` builds a typed wrapper and adds it to
the global registry; `UseGlobalRegistry` copies that registry into the app.

```go
--8<-- "docs/examples/main.go"
```

| Registration API | Use |
|---|---|
| `rpc.Register[Input,Output](FunctionConfig)` | typed handler; automatically infers schemas from structs when omitted; global registration |
| `rpc.RegisterFunction(*FunctionDefinition)` | raw global definition with `Handler(ctx,input any)` |
| `app.RegisterFunction(def)` | instance registration |
| `rpc.RegisterMiddleware(...)` | global middleware |
| `app.RegisterMiddleware(...)` | instance middleware |
| `app.UseGlobalRegistry()` | import globally registered definitions before serving |

Register in package init() and blank-import the package from main, or call explicit
registration during startup. Adding a directory alone does not discover a Go
function. Register before serving; live registry mutation is unsupported.
Duplicate keys/middleware names, missing handlers and missing middleware dependencies
fail automatic integrity validation before readiness/dispatch. HTTP request
identifiers are checked separately at intake; registration is not a general name validator. No mandatory manual
ValidateIntegrity call is added to normal startup.

Typed handlers return `(*Output,error)`. A required output schema rejects nil;
choose optional semantics deliberately. Never double-wrap a handler result into
an RPC envelope. [All definition/config fields](reference/rpc.md) ·
[Project structure](project-structure.md) · [Schema builders](schemas.md).
