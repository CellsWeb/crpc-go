# Build native schemas

Use native builders for JSON contracts and optional fields. Go does not run TypeBox
or a general JSON Schema interpreter.

```go
input := schema.Object(map[string]*schema.SchemaRule{
    "name": schema.String().Min(1).Max(60),
    "age": schema.Optional(schema.Integer().MinValue(0).MaxValue(150)),
    "emails": schema.Array(schema.String().Email()).Min(1),
})
problems := schema.Validate(input, map[string]any{"name": "Ada", "emails": []string{"ada@example.com"}}, "")
```

Add imports `github.com/CellsWeb/crpc-go/v2/pkg/schema` in a Go function/program.
[Quickstart](quickstart.md) shows a complete typed program.

| Builder / method | Enforced behavior |
|---|---|
| String, Number, Integer, Boolean, Array, Object, File | exact native type contract |
| Optional(rule) | permits missing/null at that rule |
| Min / Max | string Unicode rune length or array length, not numeric bounds |
| MinValue / MaxValue | numeric bounds |
| Email | string email check |
| MinFiles / MaxFiles | file-array count (same length fields) |
| MaxSize / AllowedMimes | file-byte/MIME checks |
| Describe | documentation text |
| WithDefault | stores metadata; **does not apply defaults at runtime** |
| SchemaRule.Pattern | exported field, currently **not enforced** by Validate or emitted by ToJSONSchema |

Object schemas with declared properties reject unknown properties. Required output
schemas reject untyped nil/typed-nil pointer/interface; optional permits null.
Nil maps/slices retain native JSON-v2 conventions. `omitempty` on a struct field
marks it optional during FromStruct inference. Arbitrary union/nullable TypeBox
syntax is not a Go builder API.

## Struct tags

| Tag | Meaning |
|---|---|
| json:"field" / json:"-" | field name / omitted from inference |
| json:",omitempty" | optional inferred field |
| doc / description | description text |
| min / max | length constraints |
| min_files / max_files | file-array length |
| max_size / mimes | per-file limit / comma-separated MIME types |

Go multipart coercion is schema-directed; JSON and in-memory values are not
implicitly coerced. [All fields/builders](reference/schema.md) · [Coercion](coercion.md) ·
[Cross-runtime differences](reference/compatibility.md).

## Validation boundaries

```mermaid
flowchart LR
    I[Decoded input] --> S[Input schema]
    S -->|valid| H[Handler]
    S -->|invalid| V[validation_error]
    H --> O[Output schema]
    O -->|valid| R[ok envelope]
    O -->|invalid| E[schema_mismatch]
```

Schemas describe and check data. Authentication and authorization remain in
application middleware. [Execution order](architecture.md).
