package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRejectLegacyAdminPassword(t *testing.T) {
	path := filepath.Join(t.TempDir(), "postgres-admin-password")
	if err := rejectLegacyAdminPassword(path); err != nil {
		t.Fatalf("missing legacy file was rejected: %v", err)
	}
	if err := os.WriteFile(path, []byte("legacy\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := rejectLegacyAdminPassword(path); err == nil {
		t.Fatal("legacy password file was ignored")
	}
}
