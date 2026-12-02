package collect

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadLocalValueFileReadsWithinBudget(t *testing.T) {
	path := filepath.Join(t.TempDir(), "value.json")
	if err := os.WriteFile(path, []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, maxBytes := range []int64{5, 6, 1 << 20} {
		content, err := readLocalValueFile(context.Background(), path, maxBytes)
		if err != nil || string(content) != "12345" {
			t.Fatalf("max=%d: content=%q err=%v", maxBytes, content, err)
		}
	}
}

func TestReadLocalValueFileRejectsUnboundedInput(t *testing.T) {
	directory := t.TempDir()
	large := filepath.Join(directory, "large")
	if err := os.WriteFile(large, []byte("123456"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(directory, "link")
	if err := os.Symlink(large, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	for name, path := range map[string]string{"oversized": large, "directory": directory, "symlink": link} {
		if _, err := readLocalValueFile(context.Background(), path, 5); !errors.Is(err, errLocalValueNotBounded) {
			t.Fatalf("%s: err=%v, want %v", name, err, errLocalValueNotBounded)
		}
	}
	if _, err := readLocalValueFile(context.Background(), filepath.Join(directory, "missing"), 5); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file err=%v", err)
	}
}

func TestReadLocalValueFileHonorsCancellation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "value.json")
	if err := os.WriteFile(path, []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := readLocalValueFile(ctx, path, 16); !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v, want context.Canceled", err)
	}
}

func TestReadLocalValueBoundedDetectsGrowth(t *testing.T) {
	content, err := readLocalValueBounded(strings.NewReader("abcd"), 4)
	if err != nil || string(content) != "abcd" {
		t.Fatalf("at budget: content=%q err=%v", content, err)
	}
	if _, err := readLocalValueBounded(strings.NewReader("abcde"), 4); !errors.Is(err, errLocalValueGrew) {
		t.Fatalf("over budget err=%v, want %v", err, errLocalValueGrew)
	}
}
