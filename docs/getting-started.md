# Install Go v2

Use Go>=1.27.4. The SDK and CLI share the published `/v2` module and v2.0.0 tag.

```sh
go install github.com/CellsWeb/crpc-go/v2/cmd/crpc-go@v2.0.0
crpc-go version
crpc-go init my-api
cd my-api
go mod tidy
go build ./...
go test ./...
go run ./cmd/server
```

Expected CLI version: `crpc-go v2.0.0`. Put GOBIN (or GOPATH/bin) on PATH.
For an existing module: `go get github.com/CellsWeb/crpc-go/v2@v2.0.0`.
Generated go.mod requires `/v2 v2.0.0`; no local replacement or parent checkout is
needed. Source-built CLI targets the same released v2.0.0 fallback.

The generated executable does **not** load .env automatically. Export required
values or explicitly source a trusted shell-compatible file. Do not source
untrusted input as shell code.

[Five-minute quickstart](quickstart.md) · [CLI](cli.md) ·
[Node/Bun installation](https://cellsweb.github.io/crpc-node/getting-started/).
