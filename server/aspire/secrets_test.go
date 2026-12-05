package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadOrCreateSecretPersistsOwnerOnlyValue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "secret")
	first, err := loadOrCreateSecret(path)
	if err != nil {
		t.Fatal(err)
	}
	if !localSecret.MatchString(first) {
		t.Fatalf("secret %q is not 64 hex characters", first)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("secret mode = %v, want 0600", info.Mode().Perm())
	}
	second, err := loadOrCreateSecret(path)
	if err != nil {
		t.Fatal(err)
	}
	if second != first {
		t.Fatal("secret changed between runs")
	}
}

func TestLoadOrCreateSecretFailsClosed(t *testing.T) {
	for name, setup := range map[string]struct {
		content string
		mode    os.FileMode
	}{
		"malformed":      {content: "not-hex\n", mode: 0o600},
		"group readable": {content: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\n", mode: 0o640},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "secret")
			if err := os.WriteFile(path, []byte(setup.content), setup.mode); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(path, setup.mode); err != nil {
				t.Fatal(err)
			}
			if _, err := loadOrCreateSecret(path); err == nil {
				t.Fatal("expected an error")
			}
			content, err := os.ReadFile(path) //nolint:gosec // Test-owned temporary file.
			if err != nil || string(content) != setup.content {
				t.Fatal("existing secret file was modified")
			}
		})
	}
}
