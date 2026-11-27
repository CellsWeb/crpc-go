# Propagate trusted context

Middleware establishes context values; typed helpers retrieve them without trusting
caller JSON.

```go
ctx.Set("actor", "service")
actor, ok := rpc.GetContext[string](ctx, "actor")
if !ok { return nil, rpc.NewError(rpc.ErrUnauthorized, "Authentication required") }
return map[string]any{"actor": actor, "requestId": ctx.RequestID()}, nil
```

| API | Behavior |
|---|---|
| Set / Get / MustGet | map-backed request state; MustGet panics on missing key |
| GetContext[T] | returns typed value and bool |
| Header / Headers | case-insensitive lookup / copied map |
| RequestID / ClientIP | framework correlation / socket-trust policy |
| Raw | underlying fasthttp context; nil for in-process calls |
| TrackFile / Cleanup | owned temporary-resource tracking; framework performs final cleanup |

rpc.Context is not context.Context: there is no Done method or invented request
cancellation API. Network timeouts are not automatic handler rollback. Do not retain
Raw or temporary file paths for unrelated background work. In-memory calls accept
trusted CallOptions Headers/ClientIP; remote JSON cannot inject context.
[Full Context API](reference/rpc.md) · [Limits](limits.md).
