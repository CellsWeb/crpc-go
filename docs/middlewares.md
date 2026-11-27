# Create and attach middleware

A middleware receives context, headers and server-owned options; returning an error
stops the call. Its context values are available to later middleware and the handler.

```go
app.RegisterMiddleware("apiKey", "Verify a service credential", recipes.APIKey, nil, nil)
app.RegisterFunction(&rpc.FunctionDefinition{
    Namespace: "service", FunctionName: "identity",
    Middlewares: rpc.DefineMiddlewares(rpc.M("apiKey", nil)),
    Handler: func(ctx *rpc.Context, _ any) (any, error) {
        actor, _ := rpc.GetContext[string](ctx, "actor")
        return map[string]any{"actor": actor}, nil
    },
})
```

This attachment fragment belongs in a configured application; the complete
[authentication recipe](authentication.md) defines recipes.APIKey. Global
`rpc.RegisterMiddleware` is also available for init()-registered packages.

| Argument / field | Required / behavior |
|---|---|
| name | unique middleware key |
| description | documentation text; empty allowed |
| handler | MiddlewareFn; must enforce its own credential/option policy |
| optionsSchema / headersSchema | nil allowed; native **documentation metadata** |
| attachment options | map[string]any, nil becomes an empty map via rpc.M |

**Go does not automatically validate middleware headers/options from these
schemas.** Validate application configuration and credentials inside your
middleware. Node does validate its middleware schemas. Do not copy a Node security
assumption into Go. Configured private option values are not rendered in docs.

[Complete API](reference/rpc.md) · [Context](context.md) · [Authentication](authentication.md).
