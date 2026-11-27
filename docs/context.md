# Pass context between middleware and handlers

Application middleware stores values with ctx.Set. Later middleware or a handler
retrieves them; the attachment order controls whether they exist.

```go
value, ok := rpc.GetContext[tenantresolver.Output](ctx, "tenant")
if !ok { return rpc.NewError(rpc.ErrInvalidBody, "tenantResolver output is missing") }
ctx.Set("label", "tenant:"+value.ID)
```

This is a fragment inside middleware importing rpc and your generated
my-api/middlewares/tenantResolver package. The [complete working example](middlewares.md)
shows those imports and passes values through two middleware stages into a handler.

| API | Guarantee |
|---|---|
| ctx.Set(key,value) | stores any value under a string key |
| ctx.Get(key) | returns any plus presence bool; caller checks type |
| ctx.MustGet(key) | panics when absent, not compile-time verification |
| `rpc.GetContext[T](ctx,key)` | runtime type assertion; false when absent/wrong type |
| RequestID / ClientIP | framework correlation/transport metadata |
| Header / Headers | case-insensitive lookup / copied map |
| Raw | fasthttp context; nil for in-memory calls |
| TrackFile / Cleanup | owned resources; normal request finalization cleans them |

GetContext[T] is typed retrieval, **not compile-time dependency verification**.
A nonexistent key or wrong T still compiles. There is no linkage between a function's
Middlewares slice and the context keys its handler reads. A Go import of another
middleware's Output type does not attach or execute it. Check the bool and return
an application error when a required value is missing; do not invent ctx.Get[T]
methods or Go-level reflection guarantees.

rpc.Context is not context.Context and has no Done method. Network timeouts are
not rollback. Do not retain Raw/temporary paths for unrelated background work.

[Complete API](reference/rpc.md) · [Attachment order](middlewares.md) · [Optional recipes](recipes.md).
