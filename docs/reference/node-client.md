# Maintained Node IPC example client

Source-generated identifiers, signatures and declaration defaults from the verified
scaffolder-safety revision. Public API signatures remain compatible with v2.0.0.
Applied constructor defaults are explicitly annotated; read the linked task guide
before treating a declaration-only option as an active runtime feature.

[Task guides](../recipes.md) · [Configuration](../configuration.md) · [Download inventory](api-inventory.json)

## GoRpcClientConfig

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="ipc-example-gorpcclientconfig-socketpath"></a><code>GoRpcClientConfig.socketPath</code><br><code>string &#124; undefined</code> | CRPC_IPC_SOCKET or /tmp/crpc.sock<br>Export; see signature and configuration requirements | Only constructor option [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/example-node/src/client.ts#L34) |

## CallOptions

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="ipc-example-calloptions-headers"></a><code>CallOptions.headers</code><br><code>Record&lt;string,string&gt;</code> | undefined<br>Export; see signature and configuration requirements | Forward credentials [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/example-node/src/client.ts#L7) |
| <a id="ipc-example-calloptions-timeoutms"></a><code>CallOptions.timeoutMs</code><br><code>number</code> | 5000ms<br>Export; see signature and configuration requirements | Per-call wait timeout [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/example-node/src/client.ts#L12) |
| <a id="ipc-example-calloptions-skipmiddlewares"></a><code>CallOptions.skipMiddlewares</code><br><code>boolean</code> | ignored<br>Export; see signature and configuration requirements | Deprecated; bridge never bypasses middleware [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/example-node/src/client.ts#L9) |
| <a id="ipc-example-calloptions-context"></a><code>CallOptions.context</code><br><code>Record&lt;string,Record&lt;string,unknown&gt;&gt;</code> | ignored<br>Export; see signature and configuration requirements | Deprecated; bridge never injects identity [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/example-node/src/client.ts#L10) |

## GoRpcClient

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="ipc-example-gorpcclient-call"></a><code>GoRpcClient.call</code><br><code>call&lt;K extends keyof RpcContractMap&gt;(functionName:K,data:RpcContractMap&#91;K&#93;&#91;&quot;input&quot;&#93;,options?:CallOptions):Promise&lt;RpcContractMap&#91;K&#93;&#91;&quot;output&quot;&#93;&gt;</code> | options={}<br>Export; see signature and configuration requirements | Correlated request; no automatic replay [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/example-node/src/client.ts#L10) |
| <a id="ipc-example-gorpcclient-close"></a><code>GoRpcClient.close</code><br><code>close():void</code> | none<br>Export; see signature and configuration requirements | Reject pending calls and retire connection [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/example-node/src/client.ts#L54) |

## goRpc

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="ipc-example-gorpc"></a><code>goRpc</code><br><code>GoRpcClient</code> | new GoRpcClient()<br>Export; see signature and configuration requirements | Default singleton [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/example-node/src/client.ts#L204) |

## RpcError

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="ipc-example-rpcerror-code"></a><code>RpcError.code</code><br><code>string</code> | internal_error<br>Export; see signature and configuration requirements | IPC example client error, not npm HTTP RpcError [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/example-node/src/client.ts#L16) |
| <a id="ipc-example-rpcerror-details"></a><code>RpcError.details</code><br><code>unknown</code> | undefined<br>Export; see signature and configuration requirements | Optional [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/example-node/src/client.ts#L17) |

## CRPC_IPC_SOCKET

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="ipc-example-crpc_ipc_socket"></a><code>CRPC_IPC_SOCKET</code><br><code>string</code> | /tmp/crpc.sock<br>Export; see signature and configuration requirements | Example client environment key [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/example-node/src/client.ts#L46) |
