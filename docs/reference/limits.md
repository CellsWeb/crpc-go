# Defaults and compatibility limits

[Request/worker/file limits](../limits.md) are separate from application schema
constraints. [Configuration](../configuration.md) lists applied constructor defaults.
Do not infer an option from an environment variable with a similar name.

| Shared rule | Value |
|---|---|
| Endpoint shape | one RPC endpoint; namespace/functionName/data |
| Default application error HTTP | 200 |
| Go IPC frame max | 2,097,152 bytes; line delimiter included; length prefix separate |
| Supported client file nesting | top-level/direct arrays only |
| Global docs authorization meaning | none; authentication is middleware-owned |
| Deprecated visibility metadata | ignored; no replacement visibility flag |
| Go registration lifecycle | startup-only |
| Bun throughput | accepted hardening cost in synthetic local tests; no production guarantee |

[Compatibility matrix](compatibility.md) · [Every environment key](environment.md).
