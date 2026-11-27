# Call Go from Node over IPC

Use the maintained example client and generate its contract from your registered
functions. The HTTP npm SDK is not this Unix-socket client.

```go
--8<-- "docs/examples/ipc/main.go"
```

Save this as cmd/ipc/main.go in a v2 Go application, then run `go run ./cmd/ipc`.
It writes crpc.d.ts to the working directory and serves the registered public.hello.
In that same application root, copy the actual maintained client:

```sh
mkdir -p src
curl -fsSLo src/client.ts https://raw.githubusercontent.com/CellsWeb/crpc-go/v2.0.0/example-node/src/client.ts
npm install --save-dev tsx typescript @types/node
```

Save this as ipc-call.ts and run `npx tsx ipc-call.ts`:

```ts
import { GoRpcClient } from './src/client.js';
const client = new GoRpcClient({ socketPath: '/tmp/cellsweb-docs.sock' });
try { console.log(await client.call('public.hello', { name: 'Ada' })); }
finally { client.close(); }
```

For a strict TypeScript 7 check, explicitly select the installed Node types:

```sh
npx tsc --noEmit --strict --target es2022 --module nodenext --types node ipc-call.ts
```

Expected result: `{ greeting: 'Hello, Ada!' }`. Use an application-owned socket
directory in production; do not delete another active server's socket.

| Feature | Contract / default |
|---|---|
| socketPath | explicit → CRPC_IPC_SOCKET →/tmp/crpc.sock (example overrides it) |
| call(key,data,options) | contract-key/data types from generated crpc.d.ts |
| headers | forwards credentials; middleware always runs |
| timeoutMs | 5000 per call |
| close | rejects pending calls and retires connection |
| disconnect/malformed JSON/anonymous errors | prompt network_error; subsequent calls may reconnect |
| replay | never automatically replays failed calls |
| skipMiddlewares/context | deprecated/transmitted compatibility fields; bridge ignores them |

Unix accepts newline JSON or 4-byte big-endian length-prefixed requests; responses
are JSON-Lines. Max 2,097,152 bytes includes LF/CRLF for line frames; prefix is separate
for length frames. Stdio uses the same bounded newline contract with parent-owned
process lifecycle. ServeUnixSocketContext closes owned connections/socket on
cancellation; handlers ignoring shutdown can delay completion. No output-size cap
or automatic retry is implied.

IPC error envelopes use id/status/error, not the HTTP status/code/message convention.
Some syntactically valid invalid response envelopes remain ignored by this example
client; do not claim full HTTP SDK envelope validation. File uploads use HTTP
multipart, not live File/Blob objects in JSON IPC.

[All bridge exports](reference/nodebridge.md) · [All maintained client options](reference/node-client.md) ·
[Lifecycle diagram](ipc-lifecycle.md) · [IPC internals](internals/ipc.md).
