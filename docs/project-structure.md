# Project structure

```text
cmd/server/main.go                 app config + imports + startup
functions/user/getProfile/         contracts.go, middlewares.go, run.go
functions/user/updateProfile/      second generated operation
middlewares/auth/                 application-owned middleware stub
utils/storage/, utils/imagehandler/
go.mod, go.sum, Makefile, .env.example
```

| Change | Where |
|---|---|
| New operation | `crpc-go create:function --ns catalog --name get` |
| Include its registration | import the generated package in cmd/server/main.go |
| Schema/metadata | generated function contracts.go |
| Handler | generated run.go |
| Ordered middleware | generated middlewares.go |
| Network/docs settings | rpc.Config in main; generated docs env parser |
| Shared state/auth | middleware ctx.Set/Get; no client context injection |

Functions use package init registration. Main must import those packages and call
UseGlobalRegistry before serving. Go has no Node-style filesystem discovery.
[CLI reference](cli.md) · [Contributor source map](internals/index.md).
