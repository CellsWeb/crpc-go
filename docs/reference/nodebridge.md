# Node bridge API

Source-generated identifiers, signatures and declaration defaults from the verified
scaffolder-safety revision. Public API signatures remain compatible with v2.0.0.
Applied constructor defaults are explicitly annotated; read the linked task guide
before treating a declaration-only option as an active runtime feature.

[Task guides](../recipes.md) · [Configuration](../configuration.md) · [Download inventory](api-inventory.json)

## BridgeRequest

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-nodebridge-bridgerequest"></a><code>BridgeRequest</code><br><code>BridgeRequest struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | BridgeRequest represents an IPC call from Node.js [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L22) |
| <a id="pkg-nodebridge-bridgerequest-data"></a><code>BridgeRequest.Data</code><br><code>any</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L25) |
| <a id="pkg-nodebridge-bridgerequest-function"></a><code>BridgeRequest.Function</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L24) |
| <a id="pkg-nodebridge-bridgerequest-headers"></a><code>BridgeRequest.Headers</code><br><code>map&#91;string&#93;string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L26) |
| <a id="pkg-nodebridge-bridgerequest-id"></a><code>BridgeRequest.ID</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L23) |

## BridgeResponse

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-nodebridge-bridgeresponse"></a><code>BridgeResponse</code><br><code>BridgeResponse struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | BridgeResponse represents the IPC response returned to Node.js [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L30) |
| <a id="pkg-nodebridge-bridgeresponse-data"></a><code>BridgeResponse.Data</code><br><code>any</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L33) |
| <a id="pkg-nodebridge-bridgeresponse-details"></a><code>BridgeResponse.Details</code><br><code>any</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L35) |
| <a id="pkg-nodebridge-bridgeresponse-error"></a><code>BridgeResponse.Error</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L34) |
| <a id="pkg-nodebridge-bridgeresponse-id"></a><code>BridgeResponse.ID</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L31) |
| <a id="pkg-nodebridge-bridgeresponse-status"></a><code>BridgeResponse.Status</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | &quot;ok&quot; or &quot;error&quot; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L32) |

## GenerateTypeScriptDeclarations

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-nodebridge-generatetypescriptdeclarations"></a><code>GenerateTypeScriptDeclarations</code><br><code>func GenerateTypeScriptDeclarations(functions map&#91;string&#93;*rpc.FunctionDefinition) string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | GenerateTypeScriptDeclarations produces a strictly-typed TypeScript declaration file (.d.ts) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/ts_gen.go#L12) |

## MaxIPCFrameSize

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-nodebridge-maxipcframesize"></a><code>MaxIPCFrameSize</code><br><code>untyped integer constant</code> | 2 * 1024 * 1024<br>Export; see signature and configuration requirements | MaxIPCFrameSize limits IPC frames to 2 MiB. Line delimiters count toward the limit; the Unix length prefix is separate from its payload limit. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L106) |

## ServeStdio

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-nodebridge-servestdio"></a><code>ServeStdio</code><br><code>func ServeStdio(app *rpc.CoreRPC) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ServeStdio starts a JSON-line stdio server for parent Node.js child processes [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L39) |

## ServeUnixSocket

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-nodebridge-serveunixsocket"></a><code>ServeUnixSocket</code><br><code>func ServeUnixSocket(app *rpc.CoreRPC, socketPath string) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ServeUnixSocket runs the default IPC daemon. Use ServeUnixSocketContext when the embedding process owns shutdown; no global signal handlers are installed. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L154) |

## ServeUnixSocketContext

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-nodebridge-serveunixsocketcontext"></a><code>ServeUnixSocketContext</code><br><code>func ServeUnixSocketContext(ctx context.Context, app *rpc.CoreRPC, socketPath string) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ServeUnixSocketContext stops admission and closes owned connections on cancel. It waits for already-running handlers and their resource cleanup to complete; arbitrary Go handlers cannot be forcibly interrupted safely. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/nodebridge/bridge.go#L163) |
