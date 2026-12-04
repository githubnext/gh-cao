package main

import (
	"path/filepath"
	"testing"
)

func TestRepositoryLayoutAnchorsOperatorPathsAtRoot(t *testing.T) {
	root := t.TempDir()
	layout := newRepositoryLayout(filepath.Join(root, "server", "aspire"))
	if layout.root != root {
		t.Fatalf("root = %q, want %q", layout.root, root)
	}
	if got, want := layout.resolve(".cao"), filepath.Join(root, ".cao"); got != want {
		t.Fatalf("relative path = %q, want %q", got, want)
	}
	absolute := filepath.Join(t.TempDir(), "snapshot")
	if got := layout.resolve(absolute + string(filepath.Separator)); got != absolute {
		t.Fatalf("absolute path = %q, want %q", got, absolute)
	}
}
