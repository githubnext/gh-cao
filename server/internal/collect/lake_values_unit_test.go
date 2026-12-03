package collect

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func keepExcept(withdrawn string) func(string) bool {
	return func(name string) bool { return name != withdrawn }
}

func TestLineWithdrawsValue(t *testing.T) {
	keep := keepExcept("octo/api")
	tests := []struct {
		name      string
		line      string
		withdrawn bool
		wantErr   bool
	}{
		{"withdrawn operational value", `{"kind":"record","collection":"operationalValues","record":{"repositoryId":"repository:octo%2Fapi"}}`, true, false},
		{"withdrawn workflow collection", `{"kind":"record","collection":"workflowValueCollections","record":{"repositoryId":"repository:Octo%2FAPI"}}`, true, false},
		{"kept repository", `{"kind":"record","collection":"operationalValues","record":{"repositoryId":"repository:octo%2Fapi-extra"}}`, false, false},
		{"independent collection ignored", `{"kind":"record","collection":"operationalValueEvidence","record":{"repositoryId":"repository:octo%2Fapi"}}`, false, false},
		{"non record ignored", `{"kind":"metadata","collection":"operationalValues"}`, false, false},
		{"invalid json fails closed", `{not json`, false, true},
		{"missing repository prefix fails closed", `{"kind":"record","collection":"operationalValues","record":{"repositoryId":"octo%2Fapi"}}`, false, true},
		{"invalid repository fails closed", `{"kind":"record","collection":"operationalValues","record":{"repositoryId":"repository:..%2Fapi"}}`, false, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			withdrawn, err := lineWithdrawsValue([]byte(test.line), keep)
			if (err != nil) != test.wantErr || withdrawn != test.withdrawn {
				t.Fatalf("lineWithdrawsValue = %t, %v; want %t, error=%t", withdrawn, err, test.withdrawn, test.wantErr)
			}
		})
	}
}

func TestDiscardWithdrawnDerivedFilesCountsOnlyRemovedFiles(t *testing.T) {
	directory := t.TempDir()
	withdrawn := `{"kind":"record","collection":"operationalValues","record":{"repositoryId":"repository:octo%2Fapi"}}` + "\n"
	kept := `{"kind":"record","collection":"operationalValues","record":{"repositoryId":"repository:octo%2Fother"}}` + "\n"
	files := map[string]string{
		"a.jsonl":     withdrawn,
		"b.jsonl":     "\n" + kept + withdrawn,
		"c.jsonl":     kept,
		"d.jsonl":     "\n\n",
		"note.txt":    withdrawn,
		"e.jsonl.tmp": withdrawn,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(directory, "nested.jsonl"), 0o750); err != nil {
		t.Fatal(err)
	}
	removed, err := discardWithdrawnDerivedFiles(directory, keepExcept("octo/api"))
	if err != nil || removed != 2 {
		t.Fatalf("removed = %d, %v; want 2", removed, err)
	}
	for _, name := range []string{"a.jsonl", "b.jsonl"} {
		if _, err := os.Stat(filepath.Join(directory, name)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s retained: %v", name, err)
		}
	}
	for _, name := range []string{"c.jsonl", "d.jsonl", "note.txt", "e.jsonl.tmp", "nested.jsonl"} {
		if _, err := os.Stat(filepath.Join(directory, name)); err != nil {
			t.Fatalf("%s removed: %v", name, err)
		}
	}
}

func TestDiscardWithdrawnDerivedFilesMissingDirectory(t *testing.T) {
	removed, err := discardWithdrawnDerivedFiles(filepath.Join(t.TempDir(), "absent"), keepExcept("octo/api"))
	if err != nil || removed != 0 {
		t.Fatalf("removed = %d, %v; want 0, nil", removed, err)
	}
}

func TestDiscardWithdrawnDerivedFilesRejectsMalformedEvidence(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "bad.jsonl")
	if err := os.WriteFile(path, []byte("{not json}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	removed, err := discardWithdrawnDerivedFiles(directory, keepExcept("octo/api"))
	if err == nil || removed != 0 {
		t.Fatalf("removed = %d, %v; want malformed evidence error", removed, err)
	}
	if _, statErr := os.Stat(path); statErr != nil {
		t.Fatalf("malformed evidence must be preserved: %v", statErr)
	}
}
