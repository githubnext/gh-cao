package collect

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func valueRecord(collection, repositoryID string) string {
	return `{"kind":"record","collection":"` + collection + `","record":{"repositoryId":"` + repositoryID + `"}}` + "\n"
}

func TestValueRepositoryNormalizesIdentifiers(t *testing.T) {
	for _, test := range []struct {
		id   string
		want string
		ok   bool
	}{
		{"repository:Octo/Api", "octo/api", true},
		{"repository:octo%2Fapi", "octo/api", true},
		{"octo/api", "", false},
		{"repository:octo", "", false},
		{"repository:../api", "", false},
	} {
		got, ok := valueRepository(test.id)
		if ok != test.ok || (ok && got != test.want) {
			t.Errorf("valueRepository(%q) = %q, %t; want %q, %t", test.id, got, ok, test.want, test.ok)
		}
	}
}

func TestDiscardWithdrawnFilesRemovesOnlyAffectedJSONL(t *testing.T) {
	directory := t.TempDir()
	keep := func(name string) bool { return name != "octo/api" }
	files := map[string]string{
		"withdrawn.jsonl": valueRecord("operationalValues", "repository:octo%2Fweb") + valueRecord("workflowValueCollections", "repository:octo/api"),
		"retained.jsonl":  valueRecord("operationalValues", "repository:octo/web"),
		"unrelated.jsonl": valueRecord("workflows", "repository:octo/api"),
		"notes.txt":       valueRecord("operationalValues", "repository:octo/api"),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	discarded, err := discardWithdrawnFiles(directory, keep)
	if err != nil {
		t.Fatal(err)
	}
	if discarded != 1 {
		t.Fatalf("discarded = %d, want 1", discarded)
	}
	if _, err := os.Stat(filepath.Join(directory, "withdrawn.jsonl")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("affected file retained: %v", err)
	}
	for _, name := range []string{"retained.jsonl", "unrelated.jsonl", "notes.txt"} {
		if _, err := os.Stat(filepath.Join(directory, name)); err != nil {
			t.Fatalf("%s removed: %v", name, err)
		}
	}
}

func TestDiscardWithdrawnFilesHandlesMissingDirectoryAndInvalidEvidence(t *testing.T) {
	keep := func(string) bool { return true }
	discarded, err := discardWithdrawnFiles(filepath.Join(t.TempDir(), "missing"), keep)
	if err != nil || discarded != 0 {
		t.Fatalf("missing directory = %d, %v; want 0, nil", discarded, err)
	}
	for name, content := range map[string]string{
		"malformed.jsonl":   "{not json}\n",
		"unscoped.jsonl":    valueRecord("operationalValues", "octo/api"),
		"bad-segment.jsonl": valueRecord("workflowValueCollections", "repository:octo/.."),
	} {
		directory := t.TempDir()
		path := filepath.Join(directory, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := discardWithdrawnFiles(directory, keep); err == nil {
			t.Errorf("%s: invalid evidence accepted", name)
		}
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s: invalid evidence removed: %v", name, err)
		}
	}
}
