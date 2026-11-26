package rpc

import "testing"

// IsolateGlobalRegistryForTest gives startup fixtures their own complete graph.
// Typed Register self-registers globally even when its return value is also added
// to a local engine. Unrelated tests must not inherit those partial auth graphs.
// This helper exists only in the test binary, not in the public library.
func IsolateGlobalRegistryForTest(t *testing.T) {
	t.Helper()
	globalMu.Lock()
	functions, middlewares, registryErr := globalFunctions, globalMws, globalRegistryErr
	globalRegistryErr = nil
	globalFunctions = make(map[string]*FunctionDefinition)
	globalMws = make(map[string]*RegisteredMiddleware)
	globalMu.Unlock()
	t.Cleanup(func() {
		globalMu.Lock()
		globalFunctions, globalMws, globalRegistryErr = functions, middlewares, registryErr
		globalMu.Unlock()
	})
}
