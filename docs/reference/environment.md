# Environment key inventory

Source-generated identifiers, signatures and declaration defaults from the v2.0.1
release-candidate revision. Public API signatures remain compatible with v2.0.0.
Applied constructor defaults are explicitly annotated; read the linked task guide
before treating a declaration-only option as an active runtime feature.

[Task guides](../recipes.md) · [Configuration](../configuration.md) · [Download inventory](api-inventory.json)

## NODE_ENV

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="env-generated-node_env"></a><code>NODE_ENV</code><br><code>exported environment string</code> | non-production unless exact production<br>Export; see signature and configuration requirements | No automatic dotenv loading [source](https://github.com/CellsWeb/crpc-go/blob/8f1bcd701ac01bfef082c08e35f05407a5979310/cmd/crpc-go/commands/init.go#L54) |

## DOCS_ENABLED

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="env-generated-docs_enabled"></a><code>DOCS_ENABLED</code><br><code>exported environment string</code> | NODE_ENV != production<br>Export; see signature and configuration requirements | No automatic dotenv loading [source](https://github.com/CellsWeb/crpc-go/blob/8f1bcd701ac01bfef082c08e35f05407a5979310/cmd/crpc-go/commands/init.go#L54) |

## DOCS_PATH

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="env-generated-docs_path"></a><code>DOCS_PATH</code><br><code>exported environment string</code> | /docs<br>Export; see signature and configuration requirements | No automatic dotenv loading [source](https://github.com/CellsWeb/crpc-go/blob/8f1bcd701ac01bfef082c08e35f05407a5979310/cmd/crpc-go/commands/init.go#L57) |

## UPLOAD_DIR

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="env-storage-upload_dir"></a><code>UPLOAD_DIR</code><br><code>string</code> | public/uploads<br>Export; see signature and configuration requirements | Read by DefaultEngine at package initialization [source](https://github.com/CellsWeb/crpc-go/blob/8f1bcd701ac01bfef082c08e35f05407a5979310/pkg/utils/storage/storage.go#L58) |

## SERVER_URL

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="env-storage-server_url"></a><code>SERVER_URL</code><br><code>string</code> | http://localhost:4000<br>Export; see signature and configuration requirements | Read by DefaultEngine at package initialization [source](https://github.com/CellsWeb/crpc-go/blob/8f1bcd701ac01bfef082c08e35f05407a5979310/pkg/utils/storage/storage.go#L59) |
