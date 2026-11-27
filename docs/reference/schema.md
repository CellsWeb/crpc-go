# Native schema API

Source-generated identifiers, signatures and declaration defaults from the verified
scaffolder-safety revision. Public API signatures remain compatible with v2.0.0.
Applied constructor defaults are explicitly annotated; read the linked task guide
before treating a declaration-only option as an active runtime feature.

[Task guides](../recipes.md) · [Configuration](../configuration.md) · [Download inventory](api-inventory.json)

Use JSON-compatible schemas for HTTP. TypeBox is imported from its own package,
not from rpc-core; native-only constructors do not create JSON serialization support.
Node's helper types File/Files/FormNum/FormBool appear in the core API reference.
Go Pattern/Default fields have the limitations described in the schema guide.
[Practical validation](../schemas.md) · [Multipart conversion](../coercion.md).

## Array

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-array"></a><code>Array</code><br><code>func Array(itemRule *SchemaRule) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L64) |

## Boolean

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-boolean"></a><code>Boolean</code><br><code>func Boolean() *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L56) |

## CoerceMultipartData

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-coercemultipartdata"></a><code>CoerceMultipartData</code><br><code>func CoerceMultipartData(rule *SchemaRule, data map&#91;string&#93;any)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | CoerceMultipartData coerces string values in data to numbers or booleans if the schema rule requires it [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L282) |

## CoerceValue

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-coercevalue"></a><code>CoerceValue</code><br><code>func CoerceValue(rule *SchemaRule, val any) any</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | CoerceValue recursively walks any schema structure (objects, multi-dimensional arrays, scalars) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L295) |

## File

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-file"></a><code>File</code><br><code>func File() *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L60) |

## FileValidator

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-filevalidator"></a><code>FileValidator</code><br><code>FileValidator interface { 	Filename() string 	Size() int64 	MimeType() string }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | FileValidator is the interface required for multipart file validation [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/types.go#L10) |

## FromStruct

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-fromstruct"></a><code>FromStruct</code><br><code>func FromStruct(s any) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | FromStruct derives a SchemaRule automatically from a standard Go struct definition [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L149) |

## Integer

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-integer"></a><code>Integer</code><br><code>func Integer() *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L52) |

## JSONSchemaNode

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-jsonschemanode"></a><code>JSONSchemaNode</code><br><code>JSONSchemaNode struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | JSONSchemaNode represents standard JSON Schema Draft 7/2020-12 structure [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L6) |
| <a id="pkg-schema-jsonschemanode-additionalproperties"></a><code>JSONSchemaNode.AdditionalProperties</code><br><code>*bool</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L13) |
| <a id="pkg-schema-jsonschemanode-default"></a><code>JSONSchemaNode.Default</code><br><code>any</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L14) |
| <a id="pkg-schema-jsonschemanode-description"></a><code>JSONSchemaNode.Description</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L8) |
| <a id="pkg-schema-jsonschemanode-format"></a><code>JSONSchemaNode.Format</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L9) |
| <a id="pkg-schema-jsonschemanode-items"></a><code>JSONSchemaNode.Items</code><br><code>*JSONSchemaNode</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L12) |
| <a id="pkg-schema-jsonschemanode-maxlength"></a><code>JSONSchemaNode.MaxLength</code><br><code>*int</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L16) |
| <a id="pkg-schema-jsonschemanode-maximum"></a><code>JSONSchemaNode.Maximum</code><br><code>*float64</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L18) |
| <a id="pkg-schema-jsonschemanode-minlength"></a><code>JSONSchemaNode.MinLength</code><br><code>*int</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L15) |
| <a id="pkg-schema-jsonschemanode-minimum"></a><code>JSONSchemaNode.Minimum</code><br><code>*float64</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L17) |
| <a id="pkg-schema-jsonschemanode-properties"></a><code>JSONSchemaNode.Properties</code><br><code>map&#91;string&#93;*JSONSchemaNode</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L10) |
| <a id="pkg-schema-jsonschemanode-required"></a><code>JSONSchemaNode.Required</code><br><code>&#91;&#93;string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L11) |
| <a id="pkg-schema-jsonschemanode-type"></a><code>JSONSchemaNode.Type</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L7) |

## Number

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-number"></a><code>Number</code><br><code>func Number() *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L48) |

## Object

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-object"></a><code>Object</code><br><code>func Object(props map&#91;string&#93;*SchemaRule) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L71) |

## Optional

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-optional"></a><code>Optional</code><br><code>func Optional(rule *SchemaRule) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L85) |

## RuleType

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-ruletype"></a><code>RuleType</code><br><code>RuleType string</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | RuleType denotes the schema data type [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L11) |

## SchemaRule

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-schemarule"></a><code>SchemaRule</code><br><code>SchemaRule struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | SchemaRule defines a single validation constraint &amp; documentation node [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L24) |
| <a id="pkg-schema-schemarule-allowedmimes"></a><code>SchemaRule.AllowedMimes</code><br><code>func (r *SchemaRule) AllowedMimes(mimes ...string) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L143) |
| <a id="pkg-schema-schemarule-default"></a><code>SchemaRule.Default</code><br><code>any</code> | nil; WithDefault stores metadata, does not apply values<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L39) |
| <a id="pkg-schema-schemarule-describe"></a><code>SchemaRule.Describe</code><br><code>func (r *SchemaRule) Describe(desc string) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L91) |
| <a id="pkg-schema-schemarule-description"></a><code>SchemaRule.Description</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L27) |
| <a id="pkg-schema-schemarule-email"></a><code>SchemaRule.Email</code><br><code>func (r *SchemaRule) Email() *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L123) |
| <a id="pkg-schema-schemarule-format"></a><code>SchemaRule.Format</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | e.g. &quot;email&quot;, &quot;binary&quot; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L31) |
| <a id="pkg-schema-schemarule-items"></a><code>SchemaRule.Items</code><br><code>*SchemaRule</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L35) |
| <a id="pkg-schema-schemarule-max"></a><code>SchemaRule.Max</code><br><code>func (r *SchemaRule) Max(max int) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L106) |
| <a id="pkg-schema-schemarule-maxfiles"></a><code>SchemaRule.MaxFiles</code><br><code>func (r *SchemaRule) MaxFiles(max int) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | MaxFiles sets the maximum file count constraint on an array of files [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L118) |
| <a id="pkg-schema-schemarule-maxlength"></a><code>SchemaRule.MaxLength</code><br><code>*int</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L29) |
| <a id="pkg-schema-schemarule-maxsize"></a><code>SchemaRule.MaxSize</code><br><code>func (r *SchemaRule) MaxSize(bytes int64) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L138) |
| <a id="pkg-schema-schemarule-maxsizebytes"></a><code>SchemaRule.MaxSizeBytes</code><br><code>int64</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L36) |
| <a id="pkg-schema-schemarule-maxvalue"></a><code>SchemaRule.MaxValue</code><br><code>func (r *SchemaRule) MaxValue(max float64) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L133) |
| <a id="pkg-schema-schemarule-maximum"></a><code>SchemaRule.Maximum</code><br><code>*float64</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L33) |
| <a id="pkg-schema-schemarule-mimetypes"></a><code>SchemaRule.MimeTypes</code><br><code>&#91;&#93;string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L37) |
| <a id="pkg-schema-schemarule-min"></a><code>SchemaRule.Min</code><br><code>func (r *SchemaRule) Min(min int) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L101) |
| <a id="pkg-schema-schemarule-minfiles"></a><code>SchemaRule.MinFiles</code><br><code>func (r *SchemaRule) MinFiles(min int) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | MinFiles sets the minimum file count constraint on an array of files [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L112) |
| <a id="pkg-schema-schemarule-minlength"></a><code>SchemaRule.MinLength</code><br><code>*int</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L28) |
| <a id="pkg-schema-schemarule-minvalue"></a><code>SchemaRule.MinValue</code><br><code>func (r *SchemaRule) MinValue(min float64) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L128) |
| <a id="pkg-schema-schemarule-minimum"></a><code>SchemaRule.Minimum</code><br><code>*float64</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L32) |
| <a id="pkg-schema-schemarule-optional"></a><code>SchemaRule.Optional</code><br><code>bool</code> | false<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L26) |
| <a id="pkg-schema-schemarule-pattern"></a><code>SchemaRule.Pattern</code><br><code>string</code> | not enforced by Validate; not emitted by ToJSONSchema<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L30) |
| <a id="pkg-schema-schemarule-properties"></a><code>SchemaRule.Properties</code><br><code>map&#91;string&#93;*SchemaRule</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L34) |
| <a id="pkg-schema-schemarule-required"></a><code>SchemaRule.Required</code><br><code>&#91;&#93;string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L38) |
| <a id="pkg-schema-schemarule-type"></a><code>SchemaRule.Type</code><br><code>RuleType</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L25) |
| <a id="pkg-schema-schemarule-withdefault"></a><code>SchemaRule.WithDefault</code><br><code>func (r *SchemaRule) WithDefault(val any) *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L96) |

## String

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-string"></a><code>String</code><br><code>func String() *SchemaRule</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L44) |

## ToJSONSchema

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-tojsonschema"></a><code>ToJSONSchema</code><br><code>func ToJSONSchema(rule *SchemaRule) *JSONSchemaNode</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ToJSONSchema converts a SchemaRule into a standard JSON Schema node [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L22) |

## ToJSONString

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-tojsonstring"></a><code>ToJSONString</code><br><code>func ToJSONString(rule *SchemaRule) (string, error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ToJSONString converts a SchemaRule to a pretty-printed JSON Schema string [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/jsonschema.go#L69) |

## TypeArray

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-typearray"></a><code>TypeArray</code><br><code>RuleType</code> | &quot;array&quot;<br>Export; see signature and configuration requirements | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L18) |

## TypeBoolean

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-typeboolean"></a><code>TypeBoolean</code><br><code>RuleType</code> | &quot;boolean&quot;<br>Export; see signature and configuration requirements | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L17) |

## TypeFile

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-typefile"></a><code>TypeFile</code><br><code>RuleType</code> | &quot;file&quot;<br>Export; see signature and configuration requirements | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L20) |

## TypeInteger

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-typeinteger"></a><code>TypeInteger</code><br><code>RuleType</code> | &quot;integer&quot;<br>Export; see signature and configuration requirements | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L16) |

## TypeNumber

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-typenumber"></a><code>TypeNumber</code><br><code>RuleType</code> | &quot;number&quot;<br>Export; see signature and configuration requirements | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L15) |

## TypeObject

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-typeobject"></a><code>TypeObject</code><br><code>RuleType</code> | &quot;object&quot;<br>Export; see signature and configuration requirements | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L19) |

## TypeString

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-typestring"></a><code>TypeString</code><br><code>RuleType</code> | &quot;string&quot;<br>Export; see signature and configuration requirements | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/rules.go#L14) |

## Validate

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-validate"></a><code>Validate</code><br><code>func Validate(rule *SchemaRule, data any, currentPath string) &#91;&#93;ValidationErrorDetail</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Validate checks a generic payload map against a SchemaRule, enforcing strict contracts [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/validator.go#L16) |

## ValidationErrorDetail

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-schema-validationerrordetail"></a><code>ValidationErrorDetail</code><br><code>ValidationErrorDetail struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | ValidationErrorDetail represents a single field-level schema validation failure [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/types.go#L4) |
| <a id="pkg-schema-validationerrordetail-message"></a><code>ValidationErrorDetail.Message</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/types.go#L6) |
| <a id="pkg-schema-validationerrordetail-path"></a><code>ValidationErrorDetail.Path</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/schema/types.go#L5) |
