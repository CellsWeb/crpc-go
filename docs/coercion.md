# Multipart coercion and JSON shapes

The HTTP multipart parser uses the function schema to convert textual fields.
Ordinary JSON/in-memory calls keep their existing values.

```go
rule := schema.Object(map[string]*schema.SchemaRule{
    "count": schema.Integer(), "enabled": schema.Boolean(),
})
data := map[string]any{"count": "2", "enabled": "false"}
schema.CoerceMultipartData(rule, data) // count=int64(2), enabled=false
```

| Native schema | Multipart conversion |
|---|---|
| Integer | trimmed ParseInt base10 |
| Number | trimmed ParseFloat |
| Boolean | case-insensitive true/false and1/0 |
| Object/array | recurse through supplied map/[]any structure |
| unconvertible text | retained; validation can reject it |

HTTP JSON omission defaults data to `{}`. Explicit null, arrays, strings, numbers
and booleans remain distinct subject to schemas. Go Optional permits null/missing;
Node's optional property and explicit nullable union differ. Read
[shared JSON behavior](https://cellsweb.github.io/crpc-node/json/) and
[native validation](schemas.md) before reusing fixtures across runtimes.
