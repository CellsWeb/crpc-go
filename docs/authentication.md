# Optional application recipe: service credentials

This optional recipe is application code. CellsWeb RPC provides no built-in
authentication, identity management, sessions or RBAC.

Use middleware to authenticate a caller. This complete shared-service-key recipe
uses application-owned APP_API_TOKEN; it is not a built-in rpc.Config field.

```go
--8<-- "docs/examples/recipes/recipes.go"
```

Set a random application key before startup:

```sh
export APP_API_TOKEN="$(openssl rand -hex 32)"
```

Copy the recipes package into your application, import it with your module path,
register `recipes.APIKey` and attach apiKey as shown in [middleware](middlewares.md).
Forward `Authorization: Bearer $APP_API_TOKEN`. The example establishes actor
`service`; use your actual identity/session backend for end-user login.

Authorization must check verified context. Neither JSON payload fields, IPC
skipMiddlewares/context compatibility fields nor deprecated IsPublic grants access.
Go middleware schemas are descriptive; your middleware enforces credentials and
options. [Node auth responsibilities](https://cellsweb.github.io/crpc-node/authentication/)
are the same, with a different middleware/schema implementation.
