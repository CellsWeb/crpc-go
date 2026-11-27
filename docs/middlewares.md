# Create ordinary application middleware

A middleware is an application function receiving headers, configuration options
and request context. The framework does not supply built-in identity, sessions or RBAC.

```sh
crpc-go create:middleware --name tenantResolver --desc 'Resolve application metadata'
crpc-go create:middleware --name requestMeta --desc 'Build a request label'
```

Use new final targets: existing middleware directories, even empty, are refused. Import these
packages from the generated main as shown in the [quickstart](quickstart.md).

## 1. Customize tenantResolver

=== "constants.go"

    ```go
    --8<-- "docs/examples/cli-first/customized/middlewares/tenantResolver/constants.go"
    ```

=== "run.go"

    ```go
    --8<-- "docs/examples/cli-first/customized/middlewares/tenantResolver/run.go"
    ```

## 2. Consume its value in requestMeta

Add `type Output struct { Label string }` to requestMeta/constants.go, keeping its
generated empty schemas, then customize run.go:

```go
--8<-- "docs/examples/cli-first/customized/middlewares/requestMeta/run.go"
```

The import prefix my-api matches the generated application module. Importing the
producer package makes its Go types available and may run init; it does **not**
execute that middleware or declare an attachment dependency.

## 3. Attach in the function's generated middlewares.go

```go
--8<-- "docs/examples/cli-first/customized/functions/catalog/describe/middlewares.go"
```

The function's slice is the execution order. RegisteredMiddleware has no first-class
requires/provides/dependency declaration. Readiness checks named attachments exist;
it does not prove that a context key/type will be available. The example returns an
application error when its producer did not run first.

| Surface | Current behavior |
|---|---|
| constants.go | generated Options and schema declarations to customize |
| run.go | generated init registration and ordinary Run implementation |
| options map | server-configured values; extract/check their Go types yourself |
| headers/options schemas | documentation metadata, **not automatic Go validation** |
| ctx.Set / rpc.GetContext[T] | stored value / runtime type assertion with bool |
| handler context | same request state; no compile-time dependency proof |

The tenant label example is not authentication or authorization. Generated auth,
rate-limit or storage examples are application utilities, not privileged framework
middleware. No middleware is mandatory unless your own function attaches it.

[Context and typing](context.md) · [Handler customization](functions.md) · [Optional recipes](recipes.md).
