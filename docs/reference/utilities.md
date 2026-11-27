# Storage and image utilities API

Source-generated identifiers, signatures and declaration defaults from the verified
scaffolder-safety revision. Public API signatures remain compatible with v2.0.0.
Applied constructor defaults are explicitly annotated; read the linked task guide
before treating a declaration-only option as an active runtime feature.

[Task guides](../recipes.md) · [Configuration](../configuration.md) · [Download inventory](api-inventory.json)

ModeS3 is a declared constant; this Go storage implementation writes local files. Image helpers persist files, not image resizing/codec transforms.

## ProcessImageField

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-utils-imagehandler-processimagefield"></a><code>ProcessImageField</code><br><code>func ProcessImageField(file *rpc.UploadedFile, dir string, existingURL string, engine ...*storage.Engine) (string, error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ProcessImageField handles uploading a new file and cleaning up replaced images [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/imagehandler/imagehandler.go#L9) |

## ProcessMultipleImageFields

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-utils-imagehandler-processmultipleimagefields"></a><code>ProcessMultipleImageFields</code><br><code>func ProcessMultipleImageFields(files &#91;&#93;*rpc.UploadedFile, dir string, removeList &#91;&#93;string, existingList &#91;&#93;string, engine ...*storage.Engine) (&#91;&#93;string, error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ProcessMultipleImageFields handles batch uploading and deleting removed images [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/imagehandler/imagehandler.go#L48) |

## Config

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-utils-storage-config"></a><code>Config</code><br><code>Config struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | Config holds runtime storage settings [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L30) |
| <a id="pkg-utils-storage-config-mode"></a><code>Config.Mode</code><br><code>StorageMode</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L31) |
| <a id="pkg-utils-storage-config-serverurl"></a><code>Config.ServerURL</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Base server URL (e.g. &quot;http://localhost:4000&quot;) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L33) |
| <a id="pkg-utils-storage-config-uploaddir"></a><code>Config.UploadDir</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Base upload folder (e.g. &quot;public/uploads&quot;) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L32) |

## DefaultEngine

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-utils-storage-defaultengine"></a><code>DefaultEngine</code><br><code>*Engine (inferred from New)</code> | New(Config{ 	UploadDir: os.Getenv(&quot;UPLOAD_DIR&quot;), 	ServerURL: os.Getenv(&quot;SERVER_URL&quot;), })<br>Export; see signature and configuration requirements | DefaultEngine instance for standard project usage [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L57) |

## Engine

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-utils-storage-engine"></a><code>Engine</code><br><code>Engine struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | Engine implements domain-agnostic file storage [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L37) |
| <a id="pkg-utils-storage-engine-delete"></a><code>Engine.Delete</code><br><code>func (e *Engine) Delete(relativePath string) bool</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Delete removes a file from local storage safely [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L157) |
| <a id="pkg-utils-storage-engine-resolveimageurl"></a><code>Engine.ResolveImageUrl</code><br><code>func (e *Engine) ResolveImageUrl(pathOrUrl string) string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ResolveImageUrl resolves any relative path into a client-accessible full URL [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L87) |
| <a id="pkg-utils-storage-engine-serve"></a><code>Engine.Serve</code><br><code>func (e *Engine) Serve(relativePath string) (&#91;&#93;byte, string, error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Serve reads a file from storage and determines its MIME type [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L178) |
| <a id="pkg-utils-storage-engine-torelativeimageurl"></a><code>Engine.ToRelativeImageUrl</code><br><code>func (e *Engine) ToRelativeImageUrl(pathOrUrl string) string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ToRelativeImageUrl normalizes any URL/path into domain-agnostic &quot;uploads/...&quot; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L63) |
| <a id="pkg-utils-storage-engine-upload"></a><code>Engine.Upload</code><br><code>func (e *Engine) Upload(data &#91;&#93;byte, originalName, subDir string) (*UploadResult, error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Upload writes a binary buffer into target storage directory safely [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L111) |

## ModeLocal

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-utils-storage-modelocal"></a><code>ModeLocal</code><br><code>StorageMode</code> | &quot;local&quot;<br>Export; see signature and configuration requirements | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L17) |

## ModeS3

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-utils-storage-modes3"></a><code>ModeS3</code><br><code>StorageMode</code> | &quot;s3&quot;<br>Export; see signature and configuration requirements | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L18) |

## New

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-utils-storage-new"></a><code>New</code><br><code>func New(cfg Config) *Engine</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | New creates a new Storage Engine [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L42) |

## StorageMode

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-utils-storage-storagemode"></a><code>StorageMode</code><br><code>StorageMode string</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L14) |

## UploadResult

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-utils-storage-uploadresult"></a><code>UploadResult</code><br><code>UploadResult struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | UploadResult contains the normalized paths and URLs of an uploaded file [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L22) |
| <a id="pkg-utils-storage-uploadresult-fullurl"></a><code>UploadResult.FullURL</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Absolute URL (e.g. &quot;http://localhost:4000/uploads/products/image.png&quot;) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L24) |
| <a id="pkg-utils-storage-uploadresult-name"></a><code>UploadResult.Name</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Final sanitized filename [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L26) |
| <a id="pkg-utils-storage-uploadresult-path"></a><code>UploadResult.Path</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Relative storage path for deletion [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L25) |
| <a id="pkg-utils-storage-uploadresult-url"></a><code>UploadResult.URL</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Relative path (e.g. &quot;uploads/products/image.png&quot;) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/utils/storage/storage.go#L23) |
