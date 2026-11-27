package storage_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/CellsWeb/crpc-go/v2/pkg/utils/storage"
)

func TestP1StorageSiblingPrefixBoundary(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "uploads")
	sibling := root + "_evil"
	for _, dir := range []string{root, sibling} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	eng := storage.New(storage.Config{UploadDir: root})
	for _, path := range []string{"../uploads_evil/secret.txt", "%2e%2e%2fuploads_evil%2fsecret.txt", "uploads/../uploads_evil/secret.txt"} {
		t.Run(path, func(t *testing.T) {
			victim := filepath.Join(sibling, "secret.txt")
			if err := os.WriteFile(victim, []byte("outside-secret"), 0600); err != nil {
				t.Fatal(err)
			}
			if data, _, err := eng.Serve(path); err == nil {
				t.Errorf("outside file read: %q", data)
			}
			if eng.Delete(path) {
				t.Error("outside file deleted")
			}
			if data, err := os.ReadFile(victim); err != nil || string(data) != "outside-secret" {
				t.Errorf("outside file changed: %q %v", data, err)
			}
		})
	}
	result, err := eng.Upload([]byte("inside"), "ok.txt", "nested/album")
	if err != nil {
		t.Fatal(err)
	}
	if data, _, err := eng.Serve(result.URL); err != nil || string(data) != "inside" {
		t.Fatalf("safe nested path failed: %q %v", data, err)
	}
	if !eng.Delete(result.Path) {
		t.Fatal("safe deletion failed")
	}
}
