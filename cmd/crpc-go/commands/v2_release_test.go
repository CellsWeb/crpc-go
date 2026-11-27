package commands

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

func TestV2GeneratedModuleAndVersion(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "v2-api")
	if err := InitProject(dir); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"go.mod", "cmd/server/main.go", "functions/user/getProfile/run.go"} {
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "github.com/CellsWeb/crpc-go/v2") {
			t.Errorf("%s lacks v2 import: %s", file, data)
		}
	}
	data, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	if !strings.Contains(string(data), "v2.0.0") || strings.Contains(string(data), "replace ") {
		t.Errorf("wrong SDK dependency: %s", data)
	}
	for _, v := range []string{"v2.0.0", "v2.1.0-rc.1"} {
		info := &debug.BuildInfo{Main: debug.Module{Path: "github.com/CellsWeb/crpc-go/v2", Version: v}}
		if got := scaffoldSDKVersion(info); got != v {
			t.Errorf("version %s selected %s", v, got)
		}
	}
}
