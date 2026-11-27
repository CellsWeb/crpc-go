# Customize a CLI-generated Go function

Generate before registering anything by hand. The CLI supplies contracts.go,
middlewares.go and run.go; imports activate their existing init registration.

```sh
crpc-go create:function --batch '[{"namespace":"catalog","functionName":"describe","middlewares":["tenantResolver","requestMeta"]}]'
```

Use a new final target: an existing directory, even empty, is refused unchanged. The
[quickstart](quickstart.md) generates the middleware and shows the required imports.

## Edit run.go: business logic

After customizing the [neutral middleware](middlewares.md), edit this generated
handler. The import prefix my-api matches `crpc-go init my-api`:

```go
--8<-- "docs/examples/cli-first/customized/functions/catalog/describe/run.go"
```

GetContext[T] checks the stored value's type at runtime. It does not prove that
the attachment was declared or ran. Always handle its bool result.

| Generated file | Customize |
|---|---|
| contracts.go | namespace/name, content type, metadata, Input/Output structs and schema tags |
| middlewares.go | ordered rpc.M names and server-owned options |
| run.go | business logic inside Run; keep the generated init registration |
| cmd/server/main.go | import new function and middleware packages before UseGlobalRegistry |

??? example "Actual CLI-generated contracts.go and middlewares.go"

    === "contracts.go"

        ```go
        --8<-- "docs/examples/cli-first/generated/functions/catalog/describe/contracts.go"
        ```

    === "middlewares.go"

        ```go
        --8<-- "docs/examples/cli-first/generated/functions/catalog/describe/middlewares.go"
        ```

Typed rpc.Register infers native schemas from structs when not explicitly supplied.
Use [native schema builders](schemas.md) for custom constraints. Return application
data/errors, not an already wrapped response envelope. Current function generation
does not create a Go test file; add tests for your changes.

## Advanced: registration APIs

The generated init uses rpc.Register[Input,Output], which adds a typed global definition.
main imports the package and calls app.UseGlobalRegistry. Raw rpc.RegisterFunction
or instance app.RegisterFunction are available when deliberately building a manual
registry; they are not required onboarding boilerplate. Register before serving.

[Complete API](reference/rpc.md) · [Context limits](context.md) · [Project tree](project-structure.md).
