# Configure the Go engine

```go
app, err := rpc.New(rpc.Config{
    RpcPath: "/rpc", Port: 4000, Host: "127.0.0.1",
    CORS: &rpc.CorsConfig{AllowOrigins: []string{"http://localhost:5173"}},
    DocsEnabled: false,
})
```

| Config field | Default / required behavior |
|---|---|
| RpcPath | required, nonempty leading slash |
| CORS | required non-nil pointer; no implicit wildcard policy |
| Port / Host | <=0→4000 /empty→0.0.0.0 |
| DocsEnabled / DocsPath | false /docs when enabled and path empty |
| MaxRequestBodySize / MaxMultipartFiles | <=0→10,485,760 /20 |
| UseHttpStatusCodes | false |
| TelemetryHooks | nil; hooks receive execution events |
| TrustProxy / TrustedProxies | false /nil |
| ReadTimeout / WriteTimeout /IdleTimeout | <=0→30s /30s /60s |

Config.Validate applies these defaults. The raw SDK does not load .env. The generated
server parses exported NODE_ENV/DOCS_ENABLED/DOCS_PATH; its Port/Host/RpcPath literals
remain 4000/0.0.0.0//rpc even though .env advertises other keys. Do not assume every
.env line is wired into the executable.

| Generated docs environment | Behavior |
|---|---|
| DOCS_ENABLED omitted/blank | enabled outside NODE_ENV=production |
| DOCS_ENABLED true/false | explicit setting wins |
| mixed case/whitespace | trimmed/case-folded; ParseBool also accepts 1/0/t/f |
| invalid bool | startup error; never accidentally enables production docs |
| DOCS_PATH omitted/blank | /docs |
| DOCS_PATH provided | trimmed configured path |

[Complete Config/CORS/telemetry fields](reference/rpc.md) ·
[Environment reference](reference/environment.md).
