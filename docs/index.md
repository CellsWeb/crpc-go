<p align="center">
  <a href="https://cellsweb.com" target="_blank" rel="noopener noreferrer">
    <img src="https://cellsweb.com/logo.svg" alt="CellsWeb Logo" width="340" style="background: rgba(255, 255, 255, 0.96); padding: 16px 24px; border-radius: 16px; box-shadow: 0 8px 32px rgba(0, 0, 0, 0.08); display: inline-block; max-width: 100%;" />
  </a>
</p>

# Generate first. Customize second.

CellsWeb RPC runs developer-defined functions and middleware through one RPC endpoint.
**It does not provide built-in authentication, identity, RBAC or sessions.**

**Generate into new final targets:** existing directories, even empty ones, files
and symlinks cause refusal without modification. These are creation commands.
[Release availability](cli.md#release-availability).

```sh
go install github.com/CellsWeb/crpc-go/v2/cmd/crpc-go@latest
crpc-go init my-api
cd my-api
go mod tidy
crpc-go create:middleware --name tenantResolver
crpc-go create:function --ns catalog --name describe
go run ./cmd/server
```

Go still has **no interactive function wizard**. Rerunning a generator against an
existing target returns an error; review, remove or rename that target manually.
Import new packages in cmd/server/main.go before serving; see the quickstart.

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
**v2.0.1 is published.** Existing error envelopes, HTTP 200 application errors and
transport limits are unchanged.
