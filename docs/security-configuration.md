# Configure CORS and trusted proxies

Supply CORS explicitly and anchor forwarded identity at actual upstream peers.

```go
config := rpc.Config{
    RpcPath: "/rpc",
    CORS: &rpc.CorsConfig{AllowOrigins: []string{"https://app.example.com"}, AllowCredentials: true},
    TrustProxy: true, TrustedProxies: []string{"127.0.0.1/32", "::1/128"},
}
```

Use this config in rpc.New, replacing the example origin/peers with your real
frontend and proxy deployment. Raw Go Config does not load environment variables.

| Setting | Effect |
|---|---|
| trust enabled, no trusted peers | does not trust arbitrary forwarded identity |
| untrusted socket peer | socket address is authoritative |
| trusted socket peer | inspect forwarded hops right-to-left; stop at nearest untrusted hop |
| malformed relevant identity | unknown, not a spoofed first header value |
| credentialed CORS + wildcard | rejected; use exact origins |

CORS is a browser access policy, not authentication or CSRF protection. Never turn
on universal proxy trust to make a rate-limit test pass. [Authentication](authentication.md) ·
[Configuration](configuration.md).
