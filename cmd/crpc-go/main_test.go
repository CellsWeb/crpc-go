package main

import "testing"

func TestPatchReleaseVersion(t *testing.T) {
	if version != "2.0.1" {
		t.Fatalf("CLI version = %q, want 2.0.1", version)
	}
}
