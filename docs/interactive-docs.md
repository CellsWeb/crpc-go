# Enable or disable application API docs

This is the runtime API renderer, separate from the public MkDocs guide.

```go
config := rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}, DocsEnabled: false}
```

| Path (default) | Response when enabled |
|---|---|
| /docs | index |
| /docs/public/hello | function detail and schemas |
| /docs/fn/public.hello | legacy key detail path |
| /docs/middlewares/apiKey | middleware schema/header details |
| unknown docs subpath | not-found documentation page |

DocsPath configures the prefix. There is no separately implemented schema.json or
metadata JSON export endpoint. ToJSONSchema/ToJSONString are programmatic schema
helpers, not HTTP routes.

Disabling docs removes the renderer's index/details/schema exposure. It does not
remove routes your application separately creates. All registered functions are
documented when docs is on; isPublic/IsPublic is deprecated and ignored. Neither
setting grants/denies execution. Middleware schemas render structural information,
not configured secret option values. Do not put secrets in descriptions/metadata.

[Configuration precedence](configuration.md) · [Authentication](authentication.md).
