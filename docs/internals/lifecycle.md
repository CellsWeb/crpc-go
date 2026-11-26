# Go request execution lifecycle

Source: [pkg/rpc/engine.go](https://github.com/CellsWeb/crpc-go/blob/main/pkg/rpc/engine.go),
[pkg/rpc/context.go](https://github.com/CellsWeb/crpc-go/blob/main/pkg/rpc/context.go) and [pkg/rpc/handler.go](https://github.com/CellsWeb/crpc-go/blob/main/pkg/rpc/handler.go).
CoreRPC owns app maps/config/server, while Context is per-request state.

## HTTP entry and routing

Handler returns the fasthttp callback. It handles OPTIONS/CORS first, then custom
HTTP routes, enabled docs, POST at RpcPath, and unmatched404. Custom HTTP routes
precede RPC/docs matching and have their own behavior; they do not automatically
execute function middleware. NetHTTPHandler wraps the request body in a configured
MaxBytesReader then adapts to the same fasthttp handler. Listen/Serve configure
body/time limits; a plain Handler used by another host depends on that host too.

```mermaid
sequenceDiagram
  participant C as Client
  participant H as CoreRPC.Handler
  participant J as handleJsonRPC
  participant M as Attached middleware
  participant V as schema.Validate
  participant F as Typed Handler wrapper
  C->>H: POST RpcPath
  H->>J: handleRpcRequest / NewContext
  J->>J: Parse envelope, preserve null/omission
  J->>J: Resolve registered function
  J->>M: Headers + options + Context
  M-->>J: Error or trusted state
  J->>V: Validate input
  J->>F: Raw data + Context
  F->>F: Adapt input / inject files / call user function
  F-->>J: Result or error
  J->>V: Validate output including null when schema exists
  J-->>C: HTTP envelope
  H->>H: Deferred Context.Cleanup
```

## JSON path

handleRpcRequest creates Context with request ID, headers/IP and deferred cleanup.
It dispatches by Content-Type to JSON or multipart; unsupported kinds become
handled RPC errors. handleJsonRPC uses encoding/json/v2 for the envelope. A
pointer sentinel distinguishes absent data (empty object) from explicit null
(nil). Routing is trimmed/validated and FormatFunctionKey selects an app entry.

Attachments are resolved and invoked in order; a missing middleware fails closed.
Input goes through native schema.Validate. Handler invokes either the registered
raw callback or Register's generic adapter. Successful output (including nil in the P2-B candidate) is checked
when an output schema exists, then sendSuccessResponse serializes it. Validation
and middleware/handler errors go through sendErrorResponse/dispatchError.

## Multipart and in-memory differences

Multipart chooses paired header routing or ParseMultipartPhase1, runs middleware
before Phase2 application file writes, tracks created files, checks header/body
consistency, applies schema-directed multipart coercion and validates input. It
then executes/validates output similarly. Native fasthttp has already buffered the
request; early application authorization is not a zero-network-buffer guarantee.

CallInMemory creates its own Context and runs a separate chain. Non-nil maps keep
native values; other inputs marshal/unmarshal as arbitrary JSON shapes. It returns
an error and fills a caller-supplied output target. CallRaw uses another chain and
returns a ResponseEnvelope; it currently does not run the production output-schema
check. These paths are not aliases of one internal executePipeline method.
See [validation](validation.md) and [IPC](ipc.md) before editing shared behavior.

## Error/telemetry and resource boundaries

sendErrorResponse defaults to HTTP200; UseHttpStatusCodes invokes the explicit
mapper. Errors from malformed JSON, invalid routing and similar handled cases
also use that default, contrary to a blanket400 claim. fasthttp body/parser errors,
custom route errors and unmatched paths can occur outside the RPC wrapper.
Meta requestId/durationMs is produced by each path; the IPC response is a different
envelope and does not promise all HTTP fields.

HTTP request cleanup is deferred by handleRpcRequest; partial upload creation
errors clean files inside the multipart parser before ownership transfers to
Context. Copy files to application-owned storage while the request is alive.
Do not retain pooled fasthttp RequestCtx buffers or raw Context after response.
Config's read/write/idle deadlines bound transport operation, not arbitrary CPU
handler work. No implicit client failure replay or new cancellation API exists.

When extending behavior, enumerate HTTP JSON, multipart, CallInMemory, CallRaw and
bridge effects explicitly. A passing test for one is not coverage for all four
separate execution sites. Use the [test map](testing.md), not an incidental refactor.

## P2-B candidate: outputs, telemetry and cleanup

Required output schemas validate untyped nil instead of bypassing checks. Nil
pointers/interfaces have the same null semantics as native schema.Optional;
native nil maps/slices retain object/array semantics, not forced conversion to
null. JSON-normalized custom outputs are checked again for null. No schema means
an omitted result remains legitimate, and the existing nil-result output-target
behavior is unchanged. CallRaw deliberately retains its documented native-result
behavior without production output validation; use Call/CallInMemory or HTTP to
exercise that validation. No new schema API or wire representation is introduced.

Success telemetry is emitted only after serialization succeeds. Serialization
errors, including wrapped AppErrors from marshalers, are internal errors rather
than public application denials. Safe fallback responses keep correlation metadata,
use HTTP200 by default/500 in opt-in status mode, and emit exactly one error event.
A malformed UTF-8 operational error also falls back to a safe internal envelope.

Context cleanup already defers correctly in HTTP, CallInMemory and CallRaw, including
panics; IPC uses CallInMemory and needs no extra cleanup defer. TrackFile explicitly
adopts a resource; caller-supplied files are not implicitly adopted by in-memory
input traversal. Context.Cleanup clears its tracked list so a manual call followed
by normal deferred cleanup does not delete an untracked replacement. Resources
remain owned until synchronous handlers finish, even after IPC/HTTP disconnect.

A17MiB ownership regression also checks both HTTP hosts through success/error/panic:
the current adaptor's bounded body is memory-backed during form parsing, while
native fasthttp can spill to disk and removes its own form files when releasing
the request. Application-owned copies are removed by Context in both cases. Do
not add a second cleanup pass based only on an assumed parser backing type.
