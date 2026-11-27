# Complete public API reference

Find exact identifiers, signatures, option fields, requiredness and defaults.
The machine-readable [inventory](reference/api-inventory.json) traces every
custom public declaration to source and a guide/test context. Declared options
with source limitations are labeled rather than advertised as functional.


| Surface | Reference |
|---|---|
| rpc.Config, CoreRPC, definitions, context, files, errors, calls | [Go RPC API](reference/rpc.md) |
| Native builders, schema fields, JSON conversion | [Schema API](reference/schema.md) |
| Stdio/Unix servers, frames, TS declarations | [Nodebridge API](reference/nodebridge.md) |
| Maintained example GoRpcClient methods/options | [IPC client](reference/node-client.md) |
| Storage/image helper exports | [Utilities](reference/utilities.md) |

| Cross-cutting surface | Reference |
|---|---|
| Environment / precedence | [Environment](reference/environment.md) |
| CLI flags, defaults, prompts and batch fields | [CLI](cli.md) · [source inventory](reference/cli.md) |
| Runtime defaults, request/resource limits | [Defaults and limits](reference/limits.md) |
| Error vocabulary/status | [Errors](reference/errors.md) |
| Runtime differences | [Compatibility matrix](reference/compatibility.md) |

Exported low-level transport helpers are advanced APIs, not mandatory initialization
steps. Private implementation modules are not presented as public import paths.
[Task-oriented recipes](recipes.md) · [Contributor internals](internals/index.md).
