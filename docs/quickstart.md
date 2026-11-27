# Five-minute quickstart

Generate a server and call its registered typed function.

```sh
go install github.com/CellsWeb/crpc-go/v2/cmd/crpc-go@v2.0.0
crpc-go init my-api
cd my-api
go mod tidy
go run ./cmd/server
```

From another terminal:

```sh
curl http://localhost:4000/rpc -H 'Content-Type: application/json' \
  -d '{"namespace":"user","functionName":"getProfile","data":{"id":"42"}}'
```

The envelope has `status:"ok"` and `data.id:"42"`. Invalid field types return
`validation_error` with HTTP 200 by default.

## Write your own standalone hello server

In an empty module, run `go mod init hello-api` and
`go get github.com/CellsWeb/crpc-go/v2@v2.0.0`. Save as main.go:

```go
--8<-- "docs/examples/main.go"
```

Run `go run .` (stop the generated server first: both examples use port 4000), then
send `{"namespace":"public","functionName":"hello","data":{"name":"Ada"}}` to /rpc.
The result contains `data.greeting:"Hello, Ada!"`.

[Register functions](functions.md) · [Middleware](middlewares.md) · [Schemas](schemas.md).

The generated auth middleware is a stub, not a credential verifier. Replace it
with an application policy before production; see [authentication](authentication.md).
