# Optional application recipe: rate limiting

Rate limiting here is an editable application policy, not privileged framework
middleware or a mandatory quota system.

Go exports the rate_limited error code, not a built-in distributed limiter or
rpc.Config quota field. Attach application middleware enforcing your chosen policy.

The compiled [recipes package](authentication.md) includes RateLimit(), a bounded
**process-wide**100-per-minute demonstration. Register the returned MiddlewareFn
as rateLimit, then attach it through rpc.M. It is not per-IP, per-user or shared
between instances. Configure a real shared policy/backend for distributed quotas;
verify identity through [trusted proxies](security-configuration.md) when using IP.

```go
app.RegisterMiddleware("rateLimit", "Process capacity", recipes.RateLimit(), nil, nil)
// FunctionDefinition.Middlewares:
attachments := rpc.DefineMiddlewares(rpc.M("rateLimit", nil))
```

No windowSeconds/maxRequests runtime option is built into the Go engine. Node's
[generated rateLimit middleware](https://cellsweb.github.io/crpc-node/rate-limiting/)
has those application-template options; do not mistake its API for a Go core feature.
