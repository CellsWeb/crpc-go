package recipes

import (
	"crypto/subtle"
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"github.com/CellsWeb/crpc-go/v2/pkg/schema"
	"os"
	"sync"
	"time"
)

// APIKey is a complete shared service-key example, not user-session/JWT authentication.
func APIKey(ctx *rpc.Context, headers map[string]string, _ map[string]any) error {
	expected := os.Getenv("APP_API_TOKEN") // application-defined configuration
	if expected == "" {
		return rpc.NewError(rpc.ErrInternal, "APP_API_TOKEN is missing")
	}
	if subtle.ConstantTimeCompare([]byte(headers["authorization"]), []byte("Bearer "+expected)) != 1 {
		return rpc.NewError(rpc.ErrUnauthorized, "Invalid API key")
	}
	ctx.Set("actor", "service")
	return nil
}

// RateLimit is a process-wide capacity demonstration, not a per-user/distributed limiter.
func RateLimit() rpc.MiddlewareFn {
	var mu sync.Mutex
	start := time.Now()
	used := 0
	return func(_ *rpc.Context, _ map[string]string, _ map[string]any) error {
		mu.Lock()
		defer mu.Unlock()
		if time.Since(start) >= time.Minute {
			start = time.Now()
			used = 0
		}
		if used >= 100 {
			return rpc.NewError(rpc.ErrRateLimited, "Capacity exhausted")
		}
		used++
		return nil
	}
}
func OptionalName() *schema.SchemaRule {
	return schema.Object(map[string]*schema.SchemaRule{"name": schema.Optional(schema.String().Max(60))})
}

func Actor(ctx *rpc.Context) (any, error) {
	actor, ok := rpc.GetContext[string](ctx, "actor")
	if !ok {
		return nil, rpc.NewError(rpc.ErrUnauthorized, "Authentication required")
	}
	return map[string]any{"actor": actor, "requestId": ctx.RequestID()}, nil
}
