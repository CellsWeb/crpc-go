# Verify headers in middleware

Go middleware receives normalized request headers. Check credentials and required
application headers in that handler; metadata schemas do not enforce the check.

```go
func requireTenant(ctx *rpc.Context, headers map[string]string, _ map[string]any) error {
    tenant := headers["x-tenant-id"]
    if tenant == "" { return rpc.NewError(rpc.ErrValidation, "X-Tenant-Id is required") }
    ctx.Set("tenant", tenant)
    return nil
}
```

Import `github.com/CellsWeb/crpc-go/v2/pkg/rpc`, register this MiddlewareFn with
app.RegisterMiddleware, then attach it through rpc.M as in [middleware setup](middlewares.md).
A supplied tenant string is not authorization: check it against the verified actor.

| Surface | Behavior |
|---|---|
| headers map / ctx.Header | received headers; application verifies values |
| MiddlewareMetadata.Headers / Options | documentation schemas, no automatic validation |
| FunctionDefinition | no Node-style function headersSchema field |
| X-Request-Id | correlation metadata, not authentication |
| X-CRPC routing pair | both or neither; strict multipart body consistency |
| forwarded IP headers | [explicit proxy trust](security-configuration.md) required |
| CallOptions.Headers / TestOptions.Headers | in-process test credentials; no bypass |

[Complete service-key verifier](authentication.md) · [Node header schemas](https://cellsweb.github.io/crpc-node/headers/).
