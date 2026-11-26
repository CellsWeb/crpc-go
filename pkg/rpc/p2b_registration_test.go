package rpc

import (
	"strings"
	"testing"
)

func duplicateApp(t *testing.T) *CoreRPC {
	t.Helper()
	a, e := New(Config{RpcPath: "/rpc", CORS: &CorsConfig{}})
	if e != nil {
		t.Fatal(e)
	}
	return a
}
func duplicateFn() *FunctionDefinition {
	return &FunctionDefinition{Namespace: "duplicates", FunctionName: "read", Handler: func(*Context, any) (any, error) { return true, nil }}
}
func TestP2BDuplicateRegistration(t *testing.T) {
	for _, kind := range []string{"function", "middleware", "global_function", "global_middleware", "import_collision"} {
		t.Run(kind, func(t *testing.T) {
			IsolateGlobalRegistryForTest(t)
			a := duplicateApp(t)
			fn := duplicateFn()
			mw := func(*Context, map[string]string, map[string]any) error { return nil }
			switch kind {
			case "function":
				a.RegisterFunction(fn)
				a.RegisterFunction(duplicateFn())
			case "middleware":
				a.RegisterMiddleware("auth", "", mw, nil, nil)
				a.RegisterMiddleware("auth", "", mw, nil, nil)
			case "global_function":
				RegisterFunction(fn)
				RegisterFunction(duplicateFn())
				a.UseGlobalRegistry()
			case "global_middleware":
				RegisterMiddleware("auth", "", mw, nil, nil)
				RegisterMiddleware("auth", "", mw, nil, nil)
				a.UseGlobalRegistry()
			case "import_collision":
				RegisterFunction(fn)
				a.RegisterFunction(duplicateFn())
				a.UseGlobalRegistry()
			}
			if err := a.ValidateIntegrity(); err == nil || !strings.Contains(strings.ToLower(err.Error()), "duplicate") {
				t.Errorf("duplicate graph ready: %v", err)
			}
			if err := a.CallInMemory("duplicates.read", nil, nil); err == nil {
				t.Error("automatic call readiness accepted duplicate registry")
			}
		})
	}
	t.Run("repeated_global_import_is_idempotent", func(t *testing.T) {
		IsolateGlobalRegistryForTest(t)
		fn := duplicateFn()
		RegisterFunction(fn)
		RegisterMiddleware("auth", "", func(*Context, map[string]string, map[string]any) error { return nil }, nil, nil)
		a := duplicateApp(t)
		a.UseGlobalRegistry().UseGlobalRegistry()
		if err := a.ValidateIntegrity(); err != nil {
			t.Fatal(err)
		}
	})
}
