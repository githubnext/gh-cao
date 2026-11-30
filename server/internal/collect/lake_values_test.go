package collect

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func operationalValueLine(repositoryID string) string {
	return `{"kind":"record","collection":"operationalValues","record":{"repositoryId":"` + repositoryID + `"}}` + "\n"
}

func keepOnly(names ...string) func(string) bool {
	return func(name string) bool {
		for _, candidate := range names {
			if candidate == name {
				return true
			}
		}
		return false
	}
}

func writeLakeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestContainsWithdrawnValue(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name    string
		content string
		want    bool
		wantErr bool
	}{
		{"kept repository", operationalValueLine("repository:octo/api"), false, false},
		{"withdrawn repository", operationalValueLine("repository:octo/gone"), true, false},
		{"encoded separator", operationalValueLine("repository:octo%2Fgone"), true, false},
		{"other collections ignored", `{"kind":"record","collection":"runs","record":{"repositoryId":"repository:octo/gone"}}` + "\n", false, false},
		{"blank lines ignored", "\n  \n" + operationalValueLine("repository:octo/api"), false, false},
		{"missing prefix", operationalValueLine("octo/api"), false, true},
		{"invalid repository", operationalValueLine("repository:not-a-repository"), false, true},
		{"malformed json", "{not json\n", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, tc.name+".jsonl")
			writeLakeFile(t, path, tc.content)
			got, err := containsWithdrawnValue(path, keepOnly("octo/api"))
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, want error %t", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("withdrawn = %t, want %t", got, tc.want)
			}
		})
	}
	if _, err := containsWithdrawnValue(filepath.Join(dir, "absent.jsonl"), keepOnly()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file error = %v, want not exist", err)
	}
}

func TestDiscardWithdrawnValueFilesRemovesOnlyAffectedJSONL(t *testing.T) {
	dir := t.TempDir()
	withdrawn := filepath.Join(dir, "withdrawn.jsonl")
	retained := filepath.Join(dir, "retained.jsonl")
	other := filepath.Join(dir, "notes.txt")
	writeLakeFile(t, withdrawn, operationalValueLine("repository:octo/api")+operationalValueLine("repository:octo/gone"))
	writeLakeFile(t, retained, operationalValueLine("repository:octo/api"))
	writeLakeFile(t, other, "not evidence")
	if err := os.MkdirAll(filepath.Join(dir, "nested.jsonl"), 0o700); err != nil {
		t.Fatal(err)
	}

	removed, err := discardWithdrawnValueFiles(dir, keepOnly("octo/api"))
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	if _, err := os.Stat(withdrawn); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("withdrawn file retained: %v", err)
	}
	for _, path := range []string{retained, other, filepath.Join(dir, "nested.jsonl")} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("unaffected entry removed: %v", err)
		}
	}
}

func TestDiscardWithdrawnValueFilesToleratesMissingDirectory(t *testing.T) {
	removed, err := discardWithdrawnValueFiles(filepath.Join(t.TempDir(), "absent"), keepOnly())
	if err != nil || removed != 0 {
		t.Fatalf("removed = %d, err = %v; want 0, nil", removed, err)
	}
}

func TestDiscardWithdrawnValueFilesRejectsInvalidEvidenceWithoutRemoval(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "a-withdrawn.jsonl")
	bad := filepath.Join(dir, "b-invalid.jsonl")
	writeLakeFile(t, good, operationalValueLine("repository:octo/gone"))
	writeLakeFile(t, bad, "{not json\n")

	removed, err := discardWithdrawnValueFiles(dir, keepOnly("octo/api"))
	if err == nil {
		t.Fatal("invalid normalized evidence accepted")
	}
	if removed != 1 {
		t.Fatalf("removed before failure = %d, want 1", removed)
	}
	if _, statErr := os.Stat(bad); statErr != nil {
		t.Fatalf("invalid evidence removed: %v", statErr)
	}
}

func TestFilterOperationalValuesDiscardsDerivedFilesAcrossDirectories(t *testing.T) {
	lake := Lake{Directory: t.TempDir()}
	if err := lake.Prepare(); err != nil {
		t.Fatal(err)
	}
	paths := map[string]string{
		"runs":            filepath.Join(lake.RunsDirectory(), "a.jsonl"),
		"records":         filepath.Join(lake.RecordsDirectory(), "a.jsonl"),
		"runs payloads":   filepath.Join(lake.RunsDirectory(), ".payloads", "a.jsonl"),
		"record payloads": filepath.Join(lake.RecordsDirectory(), ".payloads", "a.jsonl"),
	}
	keptPath := filepath.Join(lake.RunsDirectory(), "kept.jsonl")
	for _, path := range paths {
		writeLakeFile(t, path, operationalValueLine("repository:octo/gone"))
	}
	writeLakeFile(t, keptPath, operationalValueLine("repository:octo/api"))

	if err := lake.filterOperationalValues(keepOnly("octo/api")); err != nil {
		t.Fatal(err)
	}
	for name, path := range paths {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s file retained: %v", name, err)
		}
	}
	if _, err := os.Stat(keptPath); err != nil {
		t.Fatalf("retained evidence removed: %v", err)
	}
}

func TestFilterOperationalValuesPropagatesInvalidEvidence(t *testing.T) {
	lake := Lake{Directory: t.TempDir()}
	if err := lake.Prepare(); err != nil {
		t.Fatal(err)
	}
	writeLakeFile(t, filepath.Join(lake.RecordsDirectory(), "bad.jsonl"), "{not json\n")
	if err := lake.filterOperationalValues(keepOnly()); err == nil {
		t.Fatal("invalid normalized evidence accepted")
	}
}
