# CLI flag, prompt and scaffolding inventory

Source-generated identifiers, signatures and declaration defaults from the verified
scaffolder-safety revision. Public API signatures remain compatible with v2.0.0.
Applied constructor defaults are explicitly annotated; read the linked task guide
before treating a declaration-only option as an active runtime feature.

[Task guides](../recipes.md) · [Configuration](../configuration.md) · [Download inventory](api-inventory.json)

The [CLI task guide](../cli.md) gives commands and validated values. Forwarded external compiler/test flags are not new framework APIs.

## DevServer

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="cmd-crpc-go-commands-devserver"></a><code>DevServer</code><br><code>func DevServer(projectDir string) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | DevServer runs the project in development mode with continuous file watching and &lt;200ms restart [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/commands/dev.go#L15) |

## FunctionSpec

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="cmd-crpc-go-commands-functionspec"></a><code>FunctionSpec</code><br><code>FunctionSpec struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | FunctionSpec represents a function specification for batch or CLI generation [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/commands/scaffold.go#L12) |
| <a id="cmd-crpc-go-commands-functionspec-functionname"></a><code>FunctionSpec.FunctionName</code><br><code>string</code> | empty string; rejected if omitted<br>required nonempty CLI batch field | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/commands/scaffold.go#L14) |
| <a id="cmd-crpc-go-commands-functionspec-middlewares"></a><code>FunctionSpec.Middlewares</code><br><code>&#91;&#93;string</code> | nil (no attachments)<br>optional | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/commands/scaffold.go#L16) |
| <a id="cmd-crpc-go-commands-functionspec-multipart"></a><code>FunctionSpec.Multipart</code><br><code>bool</code> | false<br>optional | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/commands/scaffold.go#L15) |
| <a id="cmd-crpc-go-commands-functionspec-namespace"></a><code>FunctionSpec.Namespace</code><br><code>string</code> | empty string; rejected if omitted<br>required nonempty CLI batch field | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/commands/scaffold.go#L13) |

## InitProject

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="cmd-crpc-go-commands-initproject"></a><code>InitProject</code><br><code>func InitProject(targetDir string) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | InitProject scaffolds a complete, production-ready CellsWeb RPC Go project [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/commands/init.go#L30) |

## ScaffoldBatch

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="cmd-crpc-go-commands-scaffoldbatch"></a><code>ScaffoldBatch</code><br><code>func ScaffoldBatch(baseDir string, specs &#91;&#93;FunctionSpec) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ScaffoldBatch processes a JSON array of FunctionSpecs [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/commands/scaffold.go#L114) |

## ScaffoldBatchFromFile

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="cmd-crpc-go-commands-scaffoldbatchfromfile"></a><code>ScaffoldBatchFromFile</code><br><code>func ScaffoldBatchFromFile(baseDir, filePath string) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ScaffoldBatchFromFile reads a JSON spec file and scaffolds functions [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/commands/scaffold.go#L133) |

## ScaffoldFunction

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="cmd-crpc-go-commands-scaffoldfunction"></a><code>ScaffoldFunction</code><br><code>func ScaffoldFunction(baseDir, namespace, functionName string, isMultipart bool, middlewares &#91;&#93;string) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ScaffoldFunction creates a new target exclusively; existing targets are refused. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/commands/scaffold.go#L39) |

## ScaffoldMiddleware

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="cmd-crpc-go-commands-scaffoldmiddleware"></a><code>ScaffoldMiddleware</code><br><code>func ScaffoldMiddleware(baseDir, name, description string) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ScaffoldMiddleware creates a new middleware without replacing existing files. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/commands/scaffold.go#L101) |

## --ns

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="go-cli-ns-38"></a><code>--ns</code><br><code>String</code> | &quot;&quot;<br>required in single-item mode | Namespace [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/main.go#L38) |

## --name

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="go-cli-name-39"></a><code>--name</code><br><code>String</code> | &quot;&quot;<br>required in single-item mode | Function Name [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/main.go#L39) |
| <a id="go-cli-name-80"></a><code>--name</code><br><code>String</code> | &quot;&quot;<br>required in single-item mode | Middleware Name [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/main.go#L80) |

## --multipart

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="go-cli-multipart-40"></a><code>--multipart</code><br><code>Bool</code> | false<br>optional | Use multipart/form-data for file uploads [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/main.go#L40) |

## --batch

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="go-cli-batch-41"></a><code>--batch</code><br><code>String</code> | &quot;&quot;<br>optional | Batch JSON array of function specs [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/main.go#L41) |

## --file

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="go-cli-file-42"></a><code>--file</code><br><code>String</code> | &quot;&quot;<br>optional | Batch JSON spec file [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/main.go#L42) |

## --desc

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="go-cli-desc-81"></a><code>--desc</code><br><code>String</code> | &quot;&quot;<br>optional | Description [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/cmd/crpc-go/main.go#L81) |
