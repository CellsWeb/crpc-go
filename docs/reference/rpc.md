# Go RPC API

Source-generated identifiers, signatures and declaration defaults from the verified
scaffolder-safety revision. Public API signatures remain compatible with v2.0.0.
Applied constructor defaults are explicitly annotated; read the linked task guide
before treating a declaration-only option as an active runtime feature.

[Task guides](../recipes.md) · [Configuration](../configuration.md) · [Download inventory](api-inventory.json)

## AppError

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-apperror"></a><code>AppError</code><br><code>AppError struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | AppError represents a uniform business, validation, or operational RPC error [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L34) |
| <a id="pkg-rpc-apperror-code"></a><code>AppError.Code</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L35) |
| <a id="pkg-rpc-apperror-details"></a><code>AppError.Details</code><br><code>&#91;&#93;ValidationErrorDetail</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L37) |
| <a id="pkg-rpc-apperror-error"></a><code>AppError.Error</code><br><code>func (e *AppError) Error() string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L40) |
| <a id="pkg-rpc-apperror-message"></a><code>AppError.Message</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L36) |

## CallOptions

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-calloptions"></a><code>CallOptions</code><br><code>CallOptions struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | CallOptions configures in-memory RPC execution parameters [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/caller.go#L11) |
| <a id="pkg-rpc-calloptions-clientip"></a><code>CallOptions.ClientIP</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/caller.go#L13) |
| <a id="pkg-rpc-calloptions-headers"></a><code>CallOptions.Headers</code><br><code>map&#91;string&#93;string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/caller.go#L12) |

## Config

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-config"></a><code>Config</code><br><code>Config struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | Config defines the strict configuration for CoreRPC [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L34) |
| <a id="pkg-rpc-config-cors"></a><code>Config.CORS</code><br><code>*CorsConfig</code> | required non-nil policy<br>required for this configuration/registration | CORS is the required CORS policy. Must be explicitly provided. No silent fallback. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L45) |
| <a id="pkg-rpc-config-docsenabled"></a><code>Config.DocsEnabled</code><br><code>bool</code> | false<br>Exported field has Go zero value; Config.Validate and task guide define required fields | DocsEnabled controls whether the interactive documentation UI (/docs) is active [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L48) |
| <a id="pkg-rpc-config-docspath"></a><code>Config.DocsPath</code><br><code>string</code> | /docs when docs enabled and path empty<br>Exported field has Go zero value; Config.Validate and task guide define required fields | DocsPath is the custom path for docs (e.g. &quot;/docs&quot;). Defaults to &quot;/docs&quot; if DocsEnabled is true. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L51) |
| <a id="pkg-rpc-config-host"></a><code>Config.Host</code><br><code>string</code> | empty →0.0.0.0<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Host to bind to (e.g. &quot;0.0.0.0&quot; or &quot;127.0.0.1&quot;) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L42) |
| <a id="pkg-rpc-config-idletimeout"></a><code>Config.IdleTimeout</code><br><code>time.Duration</code> | &lt;=0 →60s<br>Exported field has Go zero value; Config.Validate and task guide define required fields | IdleTimeout is the maximum amount of time to wait for the next request when keep-alives are enabled (default: 60s) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L80) |
| <a id="pkg-rpc-config-maxmultipartfiles"></a><code>Config.MaxMultipartFiles</code><br><code>int</code> | &lt;=0 →20<br>Exported field has Go zero value; Config.Validate and task guide define required fields | MaxMultipartFiles is the maximum total number of files allowed in a single multipart request (default: 20). [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L57) |
| <a id="pkg-rpc-config-maxrequestbodysize"></a><code>Config.MaxRequestBodySize</code><br><code>int</code> | &lt;=0 →10485760 bytes<br>Exported field has Go zero value; Config.Validate and task guide define required fields | MaxRequestBodySize in bytes (e.g. 10 * 1024 * 1024 for 10MB). [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L54) |
| <a id="pkg-rpc-config-port"></a><code>Config.Port</code><br><code>int</code> | &lt;=0 →4000<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Port is the listening port (e.g. 4000) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L39) |
| <a id="pkg-rpc-config-readtimeout"></a><code>Config.ReadTimeout</code><br><code>time.Duration</code> | &lt;=0 →30s<br>Exported field has Go zero value; Config.Validate and task guide define required fields | ReadTimeout is the maximum duration for reading the entire request (default: 30s) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L74) |
| <a id="pkg-rpc-config-rpcpath"></a><code>Config.RpcPath</code><br><code>string</code> | required nonempty leading-slash path<br>required for this configuration/registration | RpcPath is the required endpoint path (e.g. &quot;/rpc&quot;). Must be non-empty. No silent fallback. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L36) |
| <a id="pkg-rpc-config-telemetryhooks"></a><code>Config.TelemetryHooks</code><br><code>&#91;&#93;TelemetryHook</code> | nil<br>Exported field has Go zero value; Config.Validate and task guide define required fields | TelemetryHooks are optional callbacks for external metrics, Sentry, or batch loggers [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L65) |
| <a id="pkg-rpc-config-trustproxy"></a><code>Config.TrustProxy</code><br><code>bool</code> | false<br>Exported field has Go zero value; Config.Validate and task guide define required fields | TrustProxy enables forwarded client IP extraction only through TrustedProxies. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L68) |
| <a id="pkg-rpc-config-trustedproxies"></a><code>Config.TrustedProxies</code><br><code>&#91;&#93;string</code> | nil<br>Exported field has Go zero value; Config.Validate and task guide define required fields | TrustedProxies is a list of trusted upstream proxy IP addresses or CIDRs [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L71) |
| <a id="pkg-rpc-config-usehttpstatuscodes"></a><code>Config.UseHttpStatusCodes</code><br><code>bool</code> | false<br>Exported field has Go zero value; Config.Validate and task guide define required fields | UseHttpStatusCodes maps RPC error codes to standard HTTP status codes (e.g. 400, 401, 404, 429, 500) for enhanced integration with cloud monitoring, load balancers, and APM tools. Defaults to false (standard uniform HTTP 200 RPC protocol). [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L62) |
| <a id="pkg-rpc-config-validate"></a><code>Config.Validate</code><br><code>func (c *Config) Validate() error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Validate ensures all mandatory configuration settings are present without ambiguous defaults [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L84) |
| <a id="pkg-rpc-config-writetimeout"></a><code>Config.WriteTimeout</code><br><code>time.Duration</code> | &lt;=0 →30s<br>Exported field has Go zero value; Config.Validate and task guide define required fields | WriteTimeout is the maximum duration for writing the response (default: 30s) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L77) |

## Context

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-context"></a><code>Context</code><br><code>Context struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | Context represents the request lifecycle context and dependency injection container [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/context.go#L12) |
| <a id="pkg-rpc-context-cleanup"></a><code>Context.Cleanup</code><br><code>func (c *Context) Cleanup()</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Cleanup releases all temporary files associated with this context [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/context.go#L127) |
| <a id="pkg-rpc-context-clientip"></a><code>Context.ClientIP</code><br><code>func (c *Context) ClientIP() string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ClientIP returns the client IP address [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/context.go#L58) |
| <a id="pkg-rpc-context-get"></a><code>Context.Get</code><br><code>func (c *Context) Get(key string) (any, bool)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Get retrieves a value from the request context [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/context.go#L88) |
| <a id="pkg-rpc-context-header"></a><code>Context.Header</code><br><code>func (c *Context) Header(name string) string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Header returns a request header by case-insensitive name [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/context.go#L63) |
| <a id="pkg-rpc-context-headers"></a><code>Context.Headers</code><br><code>func (c *Context) Headers() map&#91;string&#93;string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Headers returns a copy of all request headers [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/context.go#L70) |
| <a id="pkg-rpc-context-mustget"></a><code>Context.MustGet</code><br><code>func (c *Context) MustGet(key string) any</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | MustGet retrieves a value or panics if it does not exist [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/context.go#L96) |
| <a id="pkg-rpc-context-raw"></a><code>Context.Raw</code><br><code>func (c *Context) Raw() *fasthttp.RequestCtx</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Raw returns the underlying fasthttp RequestCtx (or nil for in-process tests) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/context.go#L137) |
| <a id="pkg-rpc-context-requestid"></a><code>Context.RequestID</code><br><code>func (c *Context) RequestID() string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | RequestID returns the unique correlation ID for this request [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/context.go#L53) |
| <a id="pkg-rpc-context-set"></a><code>Context.Set</code><br><code>func (c *Context) Set(key string, value any)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Set stores a value in the request context (dependency injection) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/context.go#L81) |
| <a id="pkg-rpc-context-trackfile"></a><code>Context.TrackFile</code><br><code>func (c *Context) TrackFile(f *UploadedFile)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | TrackFile registers an uploaded file for automatic cleanup when the request completes [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/context.go#L120) |

## CoreRPC

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-corerpc"></a><code>CoreRPC</code><br><code>CoreRPC struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | CoreRPC is the high-performance RPC server engine built on fasthttp [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L32) |
| <a id="pkg-rpc-corerpc-callinmemory"></a><code>CoreRPC.CallInMemory</code><br><code>func (app *CoreRPC) CallInMemory(functionKey string, input any, outputTarget any, opts ...CallOptions) (callErr error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | CallInMemory executes an RPC function in-process without network overhead [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/caller.go#L17) |
| <a id="pkg-rpc-corerpc-delete"></a><code>CoreRPC.DELETE</code><br><code>func (app *CoreRPC) DELETE(path string, handler HTTPHandlerFunc) *CoreRPC</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L185) |
| <a id="pkg-rpc-corerpc-functions"></a><code>CoreRPC.Functions</code><br><code>func (app *CoreRPC) Functions() map&#91;string&#93;*FunctionDefinition</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Functions returns a copy of all registered functions (used by docs engine) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L191) |
| <a id="pkg-rpc-corerpc-get"></a><code>CoreRPC.GET</code><br><code>func (app *CoreRPC) GET(path string, handler HTTPHandlerFunc) *CoreRPC</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L170) |
| <a id="pkg-rpc-corerpc-handler"></a><code>CoreRPC.Handler</code><br><code>func (app *CoreRPC) Handler() fasthttp.RequestHandler</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Handler returns the primary fasthttp RequestHandler [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L213) |
| <a id="pkg-rpc-corerpc-listenandserve"></a><code>CoreRPC.ListenAndServe</code><br><code>func (app *CoreRPC) ListenAndServe() error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ListenAndServe starts the server with graceful shutdown handling [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L749) |
| <a id="pkg-rpc-corerpc-middlewares"></a><code>CoreRPC.Middlewares</code><br><code>func (app *CoreRPC) Middlewares() map&#91;string&#93;*RegisteredMiddleware</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Middlewares returns a copy of all registered middlewares (used by docs engine) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L202) |
| <a id="pkg-rpc-corerpc-nethttphandler"></a><code>CoreRPC.NetHTTPHandler</code><br><code>func (app *CoreRPC) NetHTTPHandler() http.Handler</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | NetHTTPHandler provides standard net/http.Handler compatibility [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L277) |
| <a id="pkg-rpc-corerpc-post"></a><code>CoreRPC.POST</code><br><code>func (app *CoreRPC) POST(path string, handler HTTPHandlerFunc) *CoreRPC</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L175) |
| <a id="pkg-rpc-corerpc-put"></a><code>CoreRPC.PUT</code><br><code>func (app *CoreRPC) PUT(path string, handler HTTPHandlerFunc) *CoreRPC</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L180) |
| <a id="pkg-rpc-corerpc-registerfunction"></a><code>CoreRPC.RegisterFunction</code><br><code>func (app *CoreRPC) RegisterFunction(fn *FunctionDefinition) *CoreRPC</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | RegisterFunction registers a function directly on the server instance [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L97) |
| <a id="pkg-rpc-corerpc-registermiddleware"></a><code>CoreRPC.RegisterMiddleware</code><br><code>func (app *CoreRPC) RegisterMiddleware(name, description string, fn MiddlewareFn, optionsSchema *schema.SchemaRule, headersSchema *schema.SchemaRule) *CoreRPC</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | RegisterMiddleware registers a reusable middleware on the server instance [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L114) |
| <a id="pkg-rpc-corerpc-serve"></a><code>CoreRPC.Serve</code><br><code>func (app *CoreRPC) Serve(ln net.Listener) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Serve starts the server on the provided listener without installing OS signal handlers [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L731) |
| <a id="pkg-rpc-corerpc-shutdown"></a><code>CoreRPC.Shutdown</code><br><code>func (app *CoreRPC) Shutdown() error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Shutdown gracefully terminates the server [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L793) |
| <a id="pkg-rpc-corerpc-useglobalregistry"></a><code>CoreRPC.UseGlobalRegistry</code><br><code>func (app *CoreRPC) UseGlobalRegistry() *CoreRPC</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | UseGlobalRegistry imports all functions and middlewares registered via package init() [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L63) |
| <a id="pkg-rpc-corerpc-validateintegrity"></a><code>CoreRPC.ValidateIntegrity</code><br><code>func (app *CoreRPC) ValidateIntegrity() error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ValidateIntegrity resolves the startup registry before readiness. All serving and invocation entrypoints call it automatically; applications need no new init. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L138) |

## CorsConfig

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-corsconfig"></a><code>CorsConfig</code><br><code>CorsConfig struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | CorsConfig defines explicit CORS access control policies [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L10) |
| <a id="pkg-rpc-corsconfig-allowcredentials"></a><code>CorsConfig.AllowCredentials</code><br><code>bool</code> | false<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Access-Control-Allow-Credentials [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L14) |
| <a id="pkg-rpc-corsconfig-allowheaders"></a><code>CorsConfig.AllowHeaders</code><br><code>&#91;&#93;string</code> | nil<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Allowed headers, e.g. &#91;&quot;Content-Type&quot;, &quot;Authorization&quot;&#93; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L13) |
| <a id="pkg-rpc-corsconfig-allowmethods"></a><code>CorsConfig.AllowMethods</code><br><code>&#91;&#93;string</code> | nil; see preflight implementation<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Allowed methods, e.g. &#91;&quot;POST&quot;, &quot;OPTIONS&quot;&#93; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L12) |
| <a id="pkg-rpc-corsconfig-alloworigins"></a><code>CorsConfig.AllowOrigins</code><br><code>&#91;&#93;string</code> | nil; explicit origin policy<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Allowed origins, e.g. &#91;&quot;http://localhost:3000&quot;&#93; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L11) |
| <a id="pkg-rpc-corsconfig-maxage"></a><code>CorsConfig.MaxAge</code><br><code>time.Duration</code> | 0 seconds<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Preflight cache duration [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L15) |

## DefineMiddlewares

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-definemiddlewares"></a><code>DefineMiddlewares</code><br><code>func DefineMiddlewares(items ...MiddlewareAttachment) &#91;&#93;MiddlewareAttachment</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | DefineMiddlewares creates a slice of MiddlewareAttachments [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L30) |

## ErrConflict

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-errconflict"></a><code>ErrConflict</code><br><code>untyped string constant</code> | &quot;conflict&quot;<br>Export; see signature and configuration requirements | Standard Error Codes matching the CellsWeb RPC protocol [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L23) |

## ErrForbidden

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-errforbidden"></a><code>ErrForbidden</code><br><code>untyped string constant</code> | &quot;forbidden&quot;<br>Export; see signature and configuration requirements | Standard Error Codes matching the CellsWeb RPC protocol [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L17) |

## ErrFunctionNotFound

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-errfunctionnotfound"></a><code>ErrFunctionNotFound</code><br><code>untyped string constant</code> | &quot;function_not_found&quot;<br>Export; see signature and configuration requirements | Standard Error Codes matching the CellsWeb RPC protocol [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L19) |

## ErrInternal

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-errinternal"></a><code>ErrInternal</code><br><code>untyped string constant</code> | &quot;internal_error&quot;<br>Export; see signature and configuration requirements | Standard Error Codes matching the CellsWeb RPC protocol [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L26) |

## ErrInvalidBody

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-errinvalidbody"></a><code>ErrInvalidBody</code><br><code>untyped string constant</code> | &quot;invalid_body&quot;<br>Export; see signature and configuration requirements | Standard Error Codes matching the CellsWeb RPC protocol [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L20) |

## ErrInvalidContentType

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-errinvalidcontenttype"></a><code>ErrInvalidContentType</code><br><code>untyped string constant</code> | &quot;invalid_content_type&quot;<br>Export; see signature and configuration requirements | Standard Error Codes matching the CellsWeb RPC protocol [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L21) |

## ErrNotFound

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-errnotfound"></a><code>ErrNotFound</code><br><code>untyped string constant</code> | &quot;not_found&quot;<br>Export; see signature and configuration requirements | Standard Error Codes matching the CellsWeb RPC protocol [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L18) |

## ErrPayloadTooLarge

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-errpayloadtoolarge"></a><code>ErrPayloadTooLarge</code><br><code>untyped string constant</code> | &quot;payload_too_large&quot;<br>Export; see signature and configuration requirements | Standard Error Codes matching the CellsWeb RPC protocol [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L22) |

## ErrRateLimited

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-errratelimited"></a><code>ErrRateLimited</code><br><code>untyped string constant</code> | &quot;rate_limited&quot;<br>Export; see signature and configuration requirements | Standard Error Codes matching the CellsWeb RPC protocol [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L24) |

## ErrSchemaMismatch

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-errschemamismatch"></a><code>ErrSchemaMismatch</code><br><code>untyped string constant</code> | &quot;schema_mismatch&quot;<br>Export; see signature and configuration requirements | Standard Error Codes matching the CellsWeb RPC protocol [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L27) |

## ErrTimeout

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-errtimeout"></a><code>ErrTimeout</code><br><code>untyped string constant</code> | &quot;timeout&quot;<br>Export; see signature and configuration requirements | Standard Error Codes matching the CellsWeb RPC protocol [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L25) |

## ErrUnauthorized

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-errunauthorized"></a><code>ErrUnauthorized</code><br><code>untyped string constant</code> | &quot;unauthorized&quot;<br>Export; see signature and configuration requirements | Standard Error Codes matching the CellsWeb RPC protocol [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L16) |

## ErrValidation

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-errvalidation"></a><code>ErrValidation</code><br><code>untyped string constant</code> | &quot;validation_error&quot;<br>Export; see signature and configuration requirements | Standard Error Codes matching the CellsWeb RPC protocol [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L15) |

## FormatFunctionKey

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-formatfunctionkey"></a><code>FormatFunctionKey</code><br><code>func FormatFunctionKey(namespace, functionName string) string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | FormatFunctionKey computes the unique lookup key supporting both standard and nested dot-names [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L120) |

## FunctionConfig

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-functionconfig"></a><code>FunctionConfig</code><br><code>FunctionConfig&#91;TInput any, TOutput any&#93; struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | FunctionConfig provides type-safe configuration for registering an RPC function [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/handler.go#L12) |
| <a id="pkg-rpc-functionconfig-contenttype"></a><code>FunctionConfig.ContentType</code><br><code>string</code> | application/json<br>optional | &quot;application/json&quot; (default) or &quot;multipart/form-data&quot; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/handler.go#L15) |
| <a id="pkg-rpc-functionconfig-functionname"></a><code>FunctionConfig.FunctionName</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>nonempty valid identifier for HTTP; key formatting itself is permissive | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/handler.go#L14) |
| <a id="pkg-rpc-functionconfig-handler"></a><code>FunctionConfig.Handler</code><br><code>func(ctx *Context, input TInput) (*TOutput, error)</code> | Go zero value; runtime defaults in config/schema tables<br>required for a callable function | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/handler.go#L20) |
| <a id="pkg-rpc-functionconfig-inputschema"></a><code>FunctionConfig.InputSchema</code><br><code>*schema.SchemaRule</code> | schema.FromStruct of the generic type<br>optional; inferred from struct type when omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/handler.go#L17) |
| <a id="pkg-rpc-functionconfig-metadata"></a><code>FunctionConfig.Metadata</code><br><code>FunctionMetadata</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/handler.go#L16) |
| <a id="pkg-rpc-functionconfig-middlewares"></a><code>FunctionConfig.Middlewares</code><br><code>&#91;&#93;MiddlewareAttachment</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/handler.go#L19) |
| <a id="pkg-rpc-functionconfig-namespace"></a><code>FunctionConfig.Namespace</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>nonempty valid identifier for HTTP; key formatting itself is permissive | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/handler.go#L13) |
| <a id="pkg-rpc-functionconfig-outputschema"></a><code>FunctionConfig.OutputSchema</code><br><code>*schema.SchemaRule</code> | schema.FromStruct of the generic type<br>optional; inferred from struct type when omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/handler.go#L18) |

## FunctionDefinition

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-functiondefinition"></a><code>FunctionDefinition</code><br><code>FunctionDefinition struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | FunctionDefinition holds metadata, schemas, and execution handlers [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L62) |
| <a id="pkg-rpc-functiondefinition-contenttype"></a><code>FunctionDefinition.ContentType</code><br><code>string</code> | empty; set explicitly for raw definitions<br>Exported field has Go zero value; Config.Validate and task guide define required fields | &quot;application/json&quot; or &quot;multipart/form-data&quot; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L66) |
| <a id="pkg-rpc-functiondefinition-functionname"></a><code>FunctionDefinition.FunctionName</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>nonempty valid identifier for HTTP; key formatting itself is permissive | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L64) |
| <a id="pkg-rpc-functiondefinition-handler"></a><code>FunctionDefinition.Handler</code><br><code>func(ctx *Context, rawInput any) (any, error)</code> | Go zero value; runtime defaults in config/schema tables<br>required for a callable function | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L71) |
| <a id="pkg-rpc-functiondefinition-inputschema"></a><code>FunctionDefinition.InputSchema</code><br><code>*schema.SchemaRule</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L68) |
| <a id="pkg-rpc-functiondefinition-inputtype"></a><code>FunctionDefinition.InputType</code><br><code>reflect.Type</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L72) |
| <a id="pkg-rpc-functiondefinition-key"></a><code>FunctionDefinition.Key</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | e.g. &quot;user.getProfile&quot; or &quot;admin.catalog.products.create&quot; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L65) |
| <a id="pkg-rpc-functiondefinition-metadata"></a><code>FunctionDefinition.Metadata</code><br><code>FunctionMetadata</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L67) |
| <a id="pkg-rpc-functiondefinition-middlewares"></a><code>FunctionDefinition.Middlewares</code><br><code>&#91;&#93;MiddlewareAttachment</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L70) |
| <a id="pkg-rpc-functiondefinition-namespace"></a><code>FunctionDefinition.Namespace</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>nonempty valid identifier for HTTP; key formatting itself is permissive | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L63) |
| <a id="pkg-rpc-functiondefinition-outputschema"></a><code>FunctionDefinition.OutputSchema</code><br><code>*schema.SchemaRule</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L69) |

## FunctionMetadata

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-functionmetadata"></a><code>FunctionMetadata</code><br><code>FunctionMetadata struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | FunctionMetadata contains documentation and legacy compatibility fields. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L52) |
| <a id="pkg-rpc-functionmetadata-deprecated"></a><code>FunctionMetadata.Deprecated</code><br><code>bool</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L57) |
| <a id="pkg-rpc-functionmetadata-description"></a><code>FunctionMetadata.Description</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L53) |
| <a id="pkg-rpc-functionmetadata-ispublic"></a><code>FunctionMetadata.IsPublic</code><br><code>bool</code> | false; ignored/deprecated<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Deprecated: Ignored. Has no documentation visibility, authentication or authorization meaning. Retained for source compatibility until a future major release. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L56) |
| <a id="pkg-rpc-functionmetadata-tags"></a><code>FunctionMetadata.Tags</code><br><code>&#91;&#93;string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L58) |

## GetContext

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-getcontext"></a><code>GetContext</code><br><code>func GetContext&#91;T any&#93;(c *Context, key string) (T, bool)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | GetContext is a generic helper to retrieve a strictly-typed context value [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/context.go#L105) |

## HTTPContext

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-httpcontext"></a><code>HTTPContext</code><br><code>HTTPContext struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | HTTPContext wraps fasthttp.RequestCtx with Express/Fiber-like helper methods [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L14) |
| <a id="pkg-rpc-httpcontext-body"></a><code>HTTPContext.Body</code><br><code>func (c *HTTPContext) Body() &#91;&#93;byte</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Body returns the raw request body bytes [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L48) |
| <a id="pkg-rpc-httpcontext-call"></a><code>HTTPContext.Call</code><br><code>func (c *HTTPContext) Call(functionKey string, input any, outputTarget any, opts ...CallOptions) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Call executes an RPC function directly in-memory from within a custom HTTP route handler [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L88) |
| <a id="pkg-rpc-httpcontext-header"></a><code>HTTPContext.Header</code><br><code>func (c *HTTPContext) Header(key string) string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Header returns a request header by key [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L43) |
| <a id="pkg-rpc-httpcontext-json"></a><code>HTTPContext.JSON</code><br><code>func (c *HTTPContext) JSON(data any) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | JSON sends a JSON response [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L71) |
| <a id="pkg-rpc-httpcontext-method"></a><code>HTTPContext.Method</code><br><code>func (c *HTTPContext) Method() string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Method returns the HTTP method [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L28) |
| <a id="pkg-rpc-httpcontext-path"></a><code>HTTPContext.Path</code><br><code>func (c *HTTPContext) Path() string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Path returns the requested URL path [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L33) |
| <a id="pkg-rpc-httpcontext-query"></a><code>HTTPContext.Query</code><br><code>func (c *HTTPContext) Query(key string) string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Query returns a query string parameter by key [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L38) |
| <a id="pkg-rpc-httpcontext-raw"></a><code>HTTPContext.Raw</code><br><code>func (c *HTTPContext) Raw() *fasthttp.RequestCtx</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Raw returns the underlying fasthttp RequestCtx [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L83) |
| <a id="pkg-rpc-httpcontext-redirect"></a><code>HTTPContext.Redirect</code><br><code>func (c *HTTPContext) Redirect(location string, statusCode int) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Redirect sends an HTTP redirect [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L77) |
| <a id="pkg-rpc-httpcontext-sendstring"></a><code>HTTPContext.SendString</code><br><code>func (c *HTTPContext) SendString(str string) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | SendString sends a plain text response [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L64) |
| <a id="pkg-rpc-httpcontext-setheader"></a><code>HTTPContext.SetHeader</code><br><code>func (c *HTTPContext) SetHeader(key, value string)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | SetHeader sets an HTTP response header [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L53) |
| <a id="pkg-rpc-httpcontext-status"></a><code>HTTPContext.Status</code><br><code>func (c *HTTPContext) Status(code int) *HTTPContext</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Status sets the HTTP response status code [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L58) |

## HTTPHandlerFunc

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-httphandlerfunc"></a><code>HTTPHandlerFunc</code><br><code>HTTPHandlerFunc func(c *HTTPContext) error</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | HTTPHandlerFunc represents a standard custom route handler (Express/Fiber style) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L11) |

## InjectFilesForTest

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-injectfilesfortest"></a><code>InjectFilesForTest</code><br><code>func InjectFilesForTest(target any, raw map&#91;string&#93;any)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | InjectFilesForTest exposes injectFilesIntoStruct for test suites [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/testing.go#L24) |

## M

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-m"></a><code>M</code><br><code>func M(name string, options map&#91;string&#93;any) MiddlewareAttachment</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | M is a clean helper to define a middleware attachment with zero boilerplate [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L19) |

## MiddlewareAttachment

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-middlewareattachment"></a><code>MiddlewareAttachment</code><br><code>MiddlewareAttachment struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | MiddlewareAttachment defines a named middleware with options attached to a function [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L13) |
| <a id="pkg-rpc-middlewareattachment-name"></a><code>MiddlewareAttachment.Name</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>required for this configuration/registration | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L14) |
| <a id="pkg-rpc-middlewareattachment-options"></a><code>MiddlewareAttachment.Options</code><br><code>map&#91;string&#93;any</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L15) |

## MiddlewareFn

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-middlewarefn"></a><code>MiddlewareFn</code><br><code>MiddlewareFn func(ctx *Context, headers map&#91;string&#93;string, options map&#91;string&#93;any) error</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | MiddlewareFn is the executable middleware handler function [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L35) |

## MiddlewareMetadata

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-middlewaremetadata"></a><code>MiddlewareMetadata</code><br><code>MiddlewareMetadata struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | MiddlewareMetadata contains descriptive documentation for the /docs UI [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L38) |
| <a id="pkg-rpc-middlewaremetadata-description"></a><code>MiddlewareMetadata.Description</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L40) |
| <a id="pkg-rpc-middlewaremetadata-headers"></a><code>MiddlewareMetadata.Headers</code><br><code>*schema.SchemaRule</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L42) |
| <a id="pkg-rpc-middlewaremetadata-name"></a><code>MiddlewareMetadata.Name</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L39) |
| <a id="pkg-rpc-middlewaremetadata-options"></a><code>MiddlewareMetadata.Options</code><br><code>*schema.SchemaRule</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L41) |

## New

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-new"></a><code>New</code><br><code>func New(config Config) (*CoreRPC, error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | New creates and strictly validates a new CoreRPC server instance [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/engine.go#L46) |

## NewContext

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-newcontext"></a><code>NewContext</code><br><code>func NewContext(reqCtx *fasthttp.RequestCtx, requestID string, trustProxy bool) *Context</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | NewContext creates a new Context for an incoming fasthttp request [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/context.go#L25) |

## NewError

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-newerror"></a><code>NewError</code><br><code>func NewError(code, message string) *AppError</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | NewError creates a new AppError with code and message [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L48) |

## NewHTTPContext

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-newhttpcontext"></a><code>NewHTTPContext</code><br><code>func NewHTTPContext(reqCtx *fasthttp.RequestCtx, app *CoreRPC) *HTTPContext</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | NewHTTPContext creates an HTTPContext wrapper [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/http_routes.go#L20) |

## NewTestCaller

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-newtestcaller"></a><code>NewTestCaller</code><br><code>func NewTestCaller(app *CoreRPC, defaultOptions ...TestOptions) *TestCaller</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | NewTestCaller initializes a TestCaller [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/testing.go#L29) |

## NewUploadedFile

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-newuploadedfile"></a><code>NewUploadedFile</code><br><code>func NewUploadedFile(rawFilename string, mimeType string, data &#91;&#93;byte, tempPath string) *UploadedFile</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | NewUploadedFile creates an UploadedFile from in-memory bytes or temp path [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L24) |

## NewUploadedFileDetailed

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-newuploadedfiledetailed"></a><code>NewUploadedFileDetailed</code><br><code>func NewUploadedFileDetailed(rawFilename string, declaredMime string, detectedMime string, size int64, data &#91;&#93;byte, tempPath string) *UploadedFile</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | NewUploadedFileDetailed creates an UploadedFile with explicit declared vs detected MIME types [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L38) |

## NewValidationError

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-newvalidationerror"></a><code>NewValidationError</code><br><code>func NewValidationError(message string, details &#91;&#93;ValidationErrorDetail) *AppError</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | NewValidationError creates an AppError with field-level schema validation details [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L56) |

## ParseMultipartPhase1

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-parsemultipartphase1"></a><code>ParseMultipartPhase1</code><br><code>func ParseMultipartPhase1(reqCtx *fasthttp.RequestCtx) (namespace, functionName string, err error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ParseMultipartPhase1 parses only the routing keys (namespace, functionName) from multipart stream without reading any files [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/multipart.go#L26) |

## ParseMultipartPhase2

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-parsemultipartphase2"></a><code>ParseMultipartPhase2</code><br><code>func ParseMultipartPhase2(reqCtx *fasthttp.RequestCtx, maxSizeBytes int64, maxFiles ...int) (*ParsedMultipartData, error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ParseMultipartPhase2 extracts all remaining fields and streams binary files directly to disk temp storage [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/multipart.go#L90) |

## ParsedMultipartData

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-parsedmultipartdata"></a><code>ParsedMultipartData</code><br><code>ParsedMultipartData struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | ParsedMultipartData holds the extracted routing parameters, fields, and file references [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/multipart.go#L18) |
| <a id="pkg-rpc-parsedmultipartdata-data"></a><code>ParsedMultipartData.Data</code><br><code>map&#91;string&#93;any</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/multipart.go#L21) |
| <a id="pkg-rpc-parsedmultipartdata-files"></a><code>ParsedMultipartData.Files</code><br><code>&#91;&#93;*UploadedFile</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/multipart.go#L22) |
| <a id="pkg-rpc-parsedmultipartdata-functionname"></a><code>ParsedMultipartData.FunctionName</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/multipart.go#L20) |
| <a id="pkg-rpc-parsedmultipartdata-namespace"></a><code>ParsedMultipartData.Namespace</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/multipart.go#L19) |

## Register

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-register"></a><code>Register</code><br><code>func Register&#91;TInput any, TOutput any&#93;(cfg FunctionConfig&#91;TInput, TOutput&#93;) *FunctionDefinition</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Register registers a type-safe RPC function into the global or local registry [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/handler.go#L24) |

## RegisterFunction

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-registerfunction"></a><code>RegisterFunction</code><br><code>func RegisterFunction(fn *FunctionDefinition)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | RegisterFunction adds a function to the global registry (usable in package init()) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L84) |

## RegisterMiddleware

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-registermiddleware"></a><code>RegisterMiddleware</code><br><code>func RegisterMiddleware(name, description string, fn MiddlewareFn, optionsSchema *schema.SchemaRule, headersSchema *schema.SchemaRule)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | RegisterMiddleware registers a reusable middleware in the global registry [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L99) |

## RegisteredMiddleware

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-registeredmiddleware"></a><code>RegisteredMiddleware</code><br><code>RegisteredMiddleware struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | RegisteredMiddleware holds the execution handler and metadata [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L46) |
| <a id="pkg-rpc-registeredmiddleware-handler"></a><code>RegisteredMiddleware.Handler</code><br><code>MiddlewareFn</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L48) |
| <a id="pkg-rpc-registeredmiddleware-metadata"></a><code>RegisteredMiddleware.Metadata</code><br><code>MiddlewareMetadata</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L47) |

## ResponseEnvelope

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-responseenvelope"></a><code>ResponseEnvelope</code><br><code>ResponseEnvelope struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | ResponseEnvelope represents the uniform HTTP 200 JSON envelope [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L94) |
| <a id="pkg-rpc-responseenvelope-code"></a><code>ResponseEnvelope.Code</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Present on status == &quot;error&quot; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L97) |
| <a id="pkg-rpc-responseenvelope-data"></a><code>ResponseEnvelope.Data</code><br><code>any</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Present on status == &quot;ok&quot; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L96) |
| <a id="pkg-rpc-responseenvelope-details"></a><code>ResponseEnvelope.Details</code><br><code>&#91;&#93;ValidationErrorDetail</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Present on status == &quot;error&quot; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L99) |
| <a id="pkg-rpc-responseenvelope-message"></a><code>ResponseEnvelope.Message</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | Present on status == &quot;error&quot; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L98) |
| <a id="pkg-rpc-responseenvelope-meta"></a><code>ResponseEnvelope.Meta</code><br><code>ResponseMeta</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L100) |
| <a id="pkg-rpc-responseenvelope-status"></a><code>ResponseEnvelope.Status</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | &quot;ok&quot; or &quot;error&quot; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L95) |
| <a id="pkg-rpc-responseenvelope-tojson"></a><code>ResponseEnvelope.ToJSON</code><br><code>func (r *ResponseEnvelope) ToJSON() (&#91;&#93;byte, error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | ToJSON serializes the envelope into bytes [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L104) |

## ResponseMeta

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-responsemeta"></a><code>ResponseMeta</code><br><code>ResponseMeta struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | ResponseMeta contains request lifecycle tracing metadata [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L88) |
| <a id="pkg-rpc-responsemeta-durationms"></a><code>ResponseMeta.DurationMs</code><br><code>float64</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L90) |
| <a id="pkg-rpc-responsemeta-requestid"></a><code>ResponseMeta.RequestID</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L89) |

## SanitizeFilename

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-sanitizefilename"></a><code>SanitizeFilename</code><br><code>func SanitizeFilename(name string) string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | SanitizeFilename strips directory traversal sequences (../, ..\), null bytes, and path delimiters [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L157) |

## SplitFunctionKey

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-splitfunctionkey"></a><code>SplitFunctionKey</code><br><code>func SplitFunctionKey(key string) (string, string)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | SplitFunctionKey parses a combined key &quot;admin.products.create&quot; into namespace and functionName [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/registry.go#L130) |

## TelemetryEvent

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-telemetryevent"></a><code>TelemetryEvent</code><br><code>TelemetryEvent struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | TelemetryHandler is invoked for request metrics, logging, or crash reporting [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L19) |
| <a id="pkg-rpc-telemetryevent-clientip"></a><code>TelemetryEvent.ClientIP</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L26) |
| <a id="pkg-rpc-telemetryevent-durationms"></a><code>TelemetryEvent.DurationMs</code><br><code>float64</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L23) |
| <a id="pkg-rpc-telemetryevent-error"></a><code>TelemetryEvent.Error</code><br><code>error</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L28) |
| <a id="pkg-rpc-telemetryevent-errorcode"></a><code>TelemetryEvent.ErrorCode</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L25) |
| <a id="pkg-rpc-telemetryevent-function"></a><code>TelemetryEvent.Function</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L22) |
| <a id="pkg-rpc-telemetryevent-namespace"></a><code>TelemetryEvent.Namespace</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L21) |
| <a id="pkg-rpc-telemetryevent-requestid"></a><code>TelemetryEvent.RequestID</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L20) |
| <a id="pkg-rpc-telemetryevent-status"></a><code>TelemetryEvent.Status</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | &quot;ok&quot; or &quot;error&quot; [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L24) |
| <a id="pkg-rpc-telemetryevent-useragent"></a><code>TelemetryEvent.UserAgent</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L27) |

## TelemetryHook

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-telemetryhook"></a><code>TelemetryHook</code><br><code>TelemetryHook func(event TelemetryEvent)</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/config.go#L31) |

## TestCaller

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-testcaller"></a><code>TestCaller</code><br><code>TestCaller struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | TestCaller provides direct in-process RPC test execution with zero network socket binding [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/testing.go#L18) |
| <a id="pkg-rpc-testcaller-call"></a><code>TestCaller.Call</code><br><code>func (tc *TestCaller) Call(functionKey string, input any, outputTarget any) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Call executes the RPC function in-process, unwraps data into outputTarget or returns an AppError [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/testing.go#L41) |
| <a id="pkg-rpc-testcaller-callraw"></a><code>TestCaller.CallRaw</code><br><code>func (tc *TestCaller) CallRaw(functionKey string, input any, customOpts ...TestOptions) (response *ResponseEnvelope, callErr error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | CallRaw executes the RPC function in-process and returns the full ResponseEnvelope (status, code, details, meta) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/testing.go#L49) |

## TestOptions

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-testoptions"></a><code>TestOptions</code><br><code>TestOptions struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | TestOptions configures test execution parameters [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/testing.go#L12) |
| <a id="pkg-rpc-testoptions-clientip"></a><code>TestOptions.ClientIP</code><br><code>string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/testing.go#L14) |
| <a id="pkg-rpc-testoptions-headers"></a><code>TestOptions.Headers</code><br><code>map&#91;string&#93;string</code> | Go zero value; runtime defaults in config/schema tables<br>Exported field has Go zero value; Config.Validate and task guide define required fields | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/testing.go#L13) |

## UploadedFile

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-uploadedfile"></a><code>UploadedFile</code><br><code>UploadedFile struct { }</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | UploadedFile represents a validated binary file uploaded via multipart/form-data [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L13) |
| <a id="pkg-rpc-uploadedfile-bytes"></a><code>UploadedFile.Bytes</code><br><code>func (f *UploadedFile) Bytes() (&#91;&#93;byte, error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Bytes returns the raw bytes of the file [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L89) |
| <a id="pkg-rpc-uploadedfile-cleanup"></a><code>UploadedFile.Cleanup</code><br><code>func (f *UploadedFile) Cleanup()</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Cleanup removes any temporary on-disk files associated with this upload [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L150) |
| <a id="pkg-rpc-uploadedfile-declaredmimetype"></a><code>UploadedFile.DeclaredMimeType</code><br><code>func (f *UploadedFile) DeclaredMimeType() string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | DeclaredMimeType returns the content-type header declared by the client [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L56) |
| <a id="pkg-rpc-uploadedfile-detectedmimetype"></a><code>UploadedFile.DetectedMimeType</code><br><code>func (f *UploadedFile) DetectedMimeType() string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | DetectedMimeType returns the content-type detected via magic bytes sniffing [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L61) |
| <a id="pkg-rpc-uploadedfile-filename"></a><code>UploadedFile.Filename</code><br><code>func (f *UploadedFile) Filename() string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Filename returns the safe, sanitized base filename (free of directory traversal) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L66) |
| <a id="pkg-rpc-uploadedfile-mimetype"></a><code>UploadedFile.MimeType</code><br><code>func (f *UploadedFile) MimeType() string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | MimeType returns the detected content-type MIME string (falling back to declared) [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L81) |
| <a id="pkg-rpc-uploadedfile-originalfilename"></a><code>UploadedFile.OriginalFilename</code><br><code>func (f *UploadedFile) OriginalFilename() string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | OriginalFilename returns the raw unescaped filename provided by the client [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L51) |
| <a id="pkg-rpc-uploadedfile-reader"></a><code>UploadedFile.Reader</code><br><code>func (f *UploadedFile) Reader() (io.ReadCloser, error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Reader returns an io.ReadCloser for streaming the file contents [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L100) |
| <a id="pkg-rpc-uploadedfile-saveto"></a><code>UploadedFile.SaveTo</code><br><code>func (f *UploadedFile) SaveTo(destPath string) error</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | SaveTo writes the uploaded file to the specified destination path safely with atomic creation and 0600 permissions [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L111) |
| <a id="pkg-rpc-uploadedfile-size"></a><code>UploadedFile.Size</code><br><code>func (f *UploadedFile) Size() int64</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | Size returns the file size in bytes [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L71) |
| <a id="pkg-rpc-uploadedfile-temppath"></a><code>UploadedFile.TempPath</code><br><code>func (f *UploadedFile) TempPath() string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | TempPath returns the underlying temporary file path on disk, if any [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/file.go#L76) |

## ValidationErrorDetail

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-validationerrordetail"></a><code>ValidationErrorDetail</code><br><code>ValidationErrorDetail = schema.ValidationErrorDetail</code> | See constructor and exported field entries; zero value may require configuration<br>Export; see signature and configuration requirements | ValidationErrorDetail alias to schema.ValidationErrorDetail [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L31) |

## bodySizeCounter

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-bodysizecounter-write"></a><code>bodySizeCounter.Write</code><br><code>func (c *bodySizeCounter) Write(p &#91;&#93;byte) (int, error)</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/body.go#L67) |

## panicFailure

| Identifier / signature | Default / requirement | Behavior / source |
|---|---|---|
| <a id="pkg-rpc-panicfailure-error"></a><code>panicFailure.Error</code><br><code>func (e *panicFailure) Error() string</code> | No argument defaults; see signature<br>Arguments required as shown; trailing variadic arguments may be omitted | See type and linked source; application/native-only semantics are not inferred from a name. [source](https://github.com/CellsWeb/crpc-go/blob/e78529bfdd844a4ff41138ac122022302435cab6/pkg/rpc/errors.go#L71) |
