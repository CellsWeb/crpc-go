# Install Go v2

[Scaffolder release availability](cli.md#release-availability): the integrated refusal
behavior requires v2.0.1 or newer; historical v2.0.0 predates the safeguards.

Use Go>=1.27.4. The SDK and CLI share the `/v2` module. v2.0.1 is published
and includes the non-destructive scaffolder safeguards.

```sh
go install github.com/CellsWeb/crpc-go/v2/cmd/crpc-go@latest
crpc-go version
crpc-go init my-api
cd my-api
go mod tidy
go build ./...
go test ./...
go run ./cmd/server
```

Run `crpc-go version` to inspect the installed release. Put GOBIN (or GOPATH/bin) on PATH.
For an existing module: `go get github.com/CellsWeb/crpc-go/v2@v2.0.1`.
Tagged CLIs select the matching SDK; no local replacement or parent checkout is
needed. Source builds display 2.0.1 and fall back to the published SDK v2.0.1.
Tagged releases select their own SDK version.

The generated executable does **not** load .env automatically. Export required
values or explicitly source a trusted shell-compatible file. Do not source
untrusted input as shell code.

[Five-minute quickstart](quickstart.md) · [CLI](cli.md) ·
[Node/Bun installation](https://cellsweb.github.io/crpc-node/getting-started/).
