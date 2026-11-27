package nodebridge

import (
	"github.com/CellsWeb/crpc-go/v2/pkg/rpc"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestP1BridgeReadinessBeforeFilesystem(t *testing.T) {
	app, err := rpc.New(rpc.Config{RpcPath: "/rpc", CORS: &rpc.CorsConfig{}})
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterFunction(&rpc.FunctionDefinition{Namespace: "security", FunctionName: "broken", Middlewares: rpc.DefineMiddlewares(rpc.M("missing-auth", nil)), Handler: func(*rpc.Context, any) (any, error) { t.Error("invalid graph executed"); return nil, nil }})
	path := filepath.Join(t.TempDir(), "existing.txt")
	if err := os.WriteFile(path, []byte("preserve"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ServeUnixSocket(app, path); err == nil || !strings.Contains(err.Error(), "missing-auth") {
		t.Errorf("filesystem reached before integrity validation: %v", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "preserve" {
		t.Errorf("preexisting file touched: %q %v", data, err)
	}
}
