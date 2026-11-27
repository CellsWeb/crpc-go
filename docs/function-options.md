# Function metadata and registration fields

Metadata describes a registered operation. Use middleware for access policy.

```go
metadata := rpc.FunctionMetadata{
    Description: "Create a catalog item",
    Tags: []string{"catalog"},
    Deprecated: false,
}
```

Assign metadata to FunctionConfig.Metadata or FunctionDefinition.Metadata inside
an application importing `github.com/CellsWeb/crpc-go/v2/pkg/rpc`.

| Field | Behavior |
|---|---|
| Description / Tags / Deprecated | documentation text/classification/annotation |
| IsPublic | deprecated, ignored; no visibility/authentication meaning |
| Namespace / FunctionName | nonempty valid identity for HTTP; unique logical registration key |
| ContentType | typed rpc.Register defaults to application/json; set raw definitions explicitly; multipart/form-data for uploads |
| InputSchema / OutputSchema | native schema validation when supplied |
| Middlewares | ordered attachment names/options from server configuration |
| Handler | transport-neutral function; errors become RPC envelopes |

Go has explicit registration, no filesystem discovery or function worker flag.
Raw FunctionDefinition.Handler receives any; typed rpc.Register wraps a
FunctionConfig handler receiving TInput and returning (*TOutput,error).
Register/import packages before serving, then use UseGlobalRegistry for global
registrations. Do not replace registry definitions during active serving.

[Registration](functions.md) · [Complete fields](reference/rpc.md) ·
[Global docs controls](interactive-docs.md).

FormatFunctionKey permits an empty namespace for in-process root keys. HTTP
still requires nonempty namespace/functionName. Do not mistake key formatting
for validation of an HTTP route.
