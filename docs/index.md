<p align="center">
  <a href="https://cellsweb.com" target="_blank" rel="noopener noreferrer">
    <img src="https://cellsweb.com/logo.svg" alt="CellsWeb Logo" width="340" style="background: rgba(255, 255, 255, 0.96); padding: 16px 24px; border-radius: 16px; box-shadow: 0 8px 32px rgba(0, 0, 0, 0.08); display: inline-block; max-width: 100%;" />
  </a>
</p>

# Build functions. Call one endpoint.

CellsWeb RPC validates inputs, runs server-owned middleware, invokes a registered
function and returns a structured result. **2.0.0 is published.**

```json
{"namespace":"public","functionName":"hello","data":{"name":"Ada"}}
```

<div class="grid cards" markdown>

- **Start in five minutes**

    [Install and run your first app](quickstart.md)

- **Write a function**

    [Function files and contracts](functions.md)

- **Find an option**

    [Complete public API](api-reference.md) · [Defaults and limits](reference/limits.md)

- **Upgrade safely**

    [Migrate v1 → v2](hardening-migration.md) · [Node site](https://cellsweb.github.io/crpc-node/)

</div>

| Build this | Start here |
|---|---|
| Validated JSON operations | [Inputs and outputs](schemas.md) |
| Authenticated requests | [Authentication and authorization](authentication.md) |
| File uploads | [Multipart and files](uploads.md) |
| A web or mobile frontend | [Client SDK](https://cellsweb.github.io/crpc-node/client/) |
| An existing HTTP application | [HTTP integration](http.md) |
| Production configuration | [Configuration](configuration.md) · [Troubleshooting](troubleshooting.md) |

HTTP application errors use **200 by default**; inspect `status` and `code`.
Authentication belongs to middleware. Documentation visibility is a global setting;
`isPublic` / `IsPublic` is ignored deprecated metadata.

[Understand the lifecycle](architecture.md) or [browse contributor internals](internals/index.md)
when you need the implementation details.
