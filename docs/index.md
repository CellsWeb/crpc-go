<p align="center">
  <a href="https://cellsweb.com" target="_blank" rel="noopener noreferrer">
    <img src="https://cellsweb.com/logo.svg" alt="CellsWeb Logo" width="340" style="background: rgba(255, 255, 255, 0.96); padding: 16px 24px; border-radius: 16px; box-shadow: 0 8px 32px rgba(0, 0, 0, 0.08); display: inline-block; max-width: 100%;" />
  </a>
</p>

# Generate first. Customize second.

CellsWeb RPC runs developer-defined functions and middleware through one RPC endpoint.
**It does not provide built-in authentication, identity, RBAC or sessions.**

**Use a fresh project and new names:** current Go generators can overwrite
customized files. The commands below are creation steps, not update commands.

```sh
go install github.com/CellsWeb/crpc-go/v2/cmd/crpc-go@v2.0.0
crpc-go init my-api
cd my-api
go mod tidy
crpc-go create:middleware --name tenantResolver
crpc-go create:function --ns catalog --name describe
go run ./cmd/server
```

Go v2.0.0 has **no interactive function wizard or duplicate-overwrite protection**.
Use fresh names: rerunning these generators can replace customized files. Import
new packages in cmd/server/main.go before serving; see the quickstart.

The CLI writes the contract, attachment list and handler. Edit those generated
files; you do not need to assemble the directory boilerplate yourself.

| Your next step | Guide |
|---|---|
| Create and call an operation | [CLI-first quickstart](quickstart.md) |
| Edit generated input/output and business logic | [Customize a function](functions.md) |
| Write ordinary middleware and chain context | [Create middleware](middlewares.md) |
| Locate a generated file | [Annotated project tree](project-structure.md) |
| Find every flag or public option | [CLI reference](cli.md) · [API reference](api-reference.md) |
| Add an application policy | [Optional recipes](recipes.md) |

Middleware can read headers and server-configured options, return/store context,
and pass values to the next attachment or handler. No middleware name is privileged
by the RPC execution engine. Auth, rate-limit and storage code in starter projects
is editable application code, not a mandatory framework policy.

[Install/prerequisites](getting-started.md) · [Migration](hardening-migration.md) ·
[Other runtime](https://cellsweb.github.io/crpc-node/).
**2.0.0 is published.** Existing error envelopes, HTTP 200 application errors and
transport limits are unchanged.
