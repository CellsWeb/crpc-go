# P1–P2 hardening release candidate migration

This is an **unpublished, version-neutral candidate** for independent release
review. It does not change the versions already available from npm or the Go
proxy. Keep the existing installation instructions for released artifacts until
new versions are approved, published and tested from public registries.

## Shared contracts retained

The RPC endpoint, `{namespace,functionName,data}` request, arbitrary JSON data
shapes, success/error envelopes and **default HTTP 200 application errors** are
unchanged. Explicit HTTP null remains different from omitted data. Transport or
framing failures can have different statuses; standard application status mapping
remains opt-in. Authentication and authorization still belong to middleware.
Remote skip/context fields cannot establish identity. Deprecated `isPublic` /
`IsPublic` metadata remains present and ignored, with no visibility or auth effect.
Top-level/direct-array file fields remain supported; nested client file objects
are not a new supported wire format. No replacement docs-visibility flag exists.

## Registration and readiness

Fix missing middleware references, invalid registry identifiers, broken companion
modules and accidental duplicate keys before starting a server. Integrity checks
now run automatically through supported serving/invocation entrypoints; **do not
add a mandatory initialization call**. An invalid registry cannot report healthy
or dispatch work. Node retains filesystem discovery. Go retains global `init()`
and instance registration. Register before serving; concurrent registry mutation
is not supported. Remove accidental duplicate imports/registrations rather than
relying on last-writer replacement. Rebuilding a Node registry from the filesystem
is separate from accepting duplicate keys within the same build.

## Reverse proxies and client identity

A bare `trustProxy: true` / `TrustProxy: true` no longer trusts caller-provided
forwarding headers. Configure explicit trusted socket-peer IPs/CIDRs. Extraction
walks forwarding hops from right to left and stops at the nearest untrusted hop.
Malformed relevant hops and absent peer information produce `unknown`. Do not
copy an unrestricted proxy allowlist into an internet-facing deployment. A host
adapter must supply real peer metadata; a standalone Fetch Request cannot invent
it from headers. Check rate-limit keys and telemetry behind your actual proxy.

## Errors, uploads and cancellation

Unknown internal errors and Go panics are sanitized in client responses; retain
private correlated logs for diagnosis. Application authors must not put secrets
in intentionally public application-error messages/details. Serialization errors
are failures, never successful telemetry. Uploads owned by the framework are
released on terminal paths, including failure and panic. Caller-owned files are
not deleted. Do not retain request-temporary upload paths for background work;
copy/persist them before the owning execution ends.

Cancellation is not rollback and does not imply transactional execution or safe
replay. Existing file-array completion ordering and worker-context serialization
limitations remain. Physical React Native/Hermes device execution is not certified
by JavaScript transport tests. Review runtime-specific changes below and test a
representative application before upgrading.

## Go output, storage and telemetry migration

A required output schema now rejects untyped nil and typed-nil pointer/interface
results. Declare optional/nullable intent using the existing native schema API;
do not disable output validation to conceal a handler defect. Native nil map/slice
encoding conventions are preserved. `TestCaller.CallRaw` intentionally retains
its documented native-result/output-validation differences from CallInMemory and
HTTP. Test each interface used by your application rather than assuming identical
return types. Go HTTP JSON and IPC JSON implementations retain their documented
serialization differences.

Serialization failure returns a safe error envelope, the appropriate optional
HTTP status, and exactly one error telemetry event. Review hooks that incorrectly
counted marshal failures as successes. In-process output-target marshaling can
still return its documented local diagnostic error. Panic recovery is scoped to
supported framework execution boundaries, not arbitrary user-created goroutines.
Storage confinement checks path components, not sibling string prefixes; do not
use a storage root writable by an untrusted process to claim symlink isolation.

## Go IPC migration

Unix sockets admit at most **128 active connections per listener**; overload
closes the new connection. Handle connection failure without automatically
replaying a possibly executed mutation. The request-frame maximum remains
**2,097,152 bytes**. LF/CRLF count toward newline framing; the four-byte length
prefix is separate from the length-prefixed payload maximum. Stdio remains
newline-framed and process lifecycle remains parent-owned.

Serialization and write/flush failures stop processing that connection. IDs stay
correlated, and anonymous connection errors are not attributed to an arbitrary
call. Existing ServeUnixSocket remains available. Additive
`ServeUnixSocketContext(ctx, app, path)` stops admission, closes idle connections
and joins handlers; it refuses an active socket and only removes its own socket
inode. A handler that ignores cancellation may delay shutdown. Outbound result
size is not newly capped; applications must bound generated output.

```go
package example

import "github.com/CellsWeb/crpc-go/pkg/rpc"

func config() rpc.Config {
    return rpc.Config{
        RpcPath: "/rpc",
        CORS: &rpc.CorsConfig{AllowOrigins: []string{"https://app.example.com"}, AllowCredentials: true},
        TrustProxy: true,
        // Example deployment only: replace with your actual upstream proxy peers.
        TrustedProxies: []string{"127.0.0.1/32", "::1/128"},
    }
}
```

## Version and distribution proposal — approval required

Recommend **Go module/CLI v2.0.0**, because fail-closed registration, proxy trust
and required-output validation reject previously accepted programs/configuration.
The existing candidate still uses `github.com/CellsWeb/crpc-go`, the v1 module
path. **Do not tag this tree v2.0.0.** Go requires a
[/v2 module path and matching imports](https://go.dev/doc/modules/major-version)
for a root v2 module. Approve and verify that dedicated migration before release,
including module/internal/example imports, CLI build metadata detection, generated
imports/dependency selection and public installation commands. The code snippet
above intentionally describes the current candidate's v1-path API, not a future
published v2 import.

No version/module path changes or new tags are part of this candidate. A source
CLI still selects the real historical v1.0.0 fallback. Use an explicit local
workspace for candidate testing. Only a real versioned installation plus
`go list -m` proves release SDK selection; CLI display text alone does not. The
future v2 CLI must generate the approved hardened v2 SDK, not the v1 fallback.
No new mandatory init call or live middleware registration is introduced.

For the peer migration see [Node hardening migration](https://cellsweb.github.io/crpc-node/hardening-migration/).
