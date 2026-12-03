package collect

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/model"
)

func TestReviewedValueProcedureAdmitsOnlyTheFrozenGitReads(t *testing.T) {
	entry := remoteValueEntry{Repository: "github/gh-aw", Workflow: "schema-feature-coverage",
		Collector: ".github/value-measures/schema-feature-coverage.json", Start: "2026-03-05",
		Acquisition: &remoteValueAcquisition{Requirements: append([]remoteValueRequirement(nil), valueMeasureRequirements...)}}
	if err := reviewedValueProcedure(entry); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*remoteValueEntry){
		"other repository": func(e *remoteValueEntry) { e.Repository = "org/repo" },
		"api requests":     func(e *remoteValueEntry) { e.APIRequests = 1 },
		"other workflow":   func(e *remoteValueEntry) { e.Workflow = "other" },
		"missing start":    func(e *remoteValueEntry) { e.Start = "" },
		"widened reads": func(e *remoteValueEntry) {
			e.Acquisition.Requirements[0] = remoteValueRequirement{"github", "core", "github.repository-metadata.v1", "repository", "invocation"}
		},
		"duplicate read": func(e *remoteValueEntry) {
			e.Acquisition.Requirements[1] = e.Acquisition.Requirements[0]
		},
	} {
		t.Run(name, func(t *testing.T) {
			copied := entry
			copied.Acquisition = &remoteValueAcquisition{Requirements: append([]remoteValueRequirement(nil), valueMeasureRequirements...)}
			mutate(&copied)
			if err := reviewedValueProcedure(copied); err == nil {
				t.Fatal("accepted unreviewed value-measure registration")
			}
		})
	}
}

func TestValueMeasureEndIsTheLatestElapsedNoon(t *testing.T) {
	for now, want := range map[string]string{
		"2026-12-01T11:59:59Z": "2026-11-30T12:00:00Z",
		"2026-12-01T12:00:00Z": "2026-12-01T12:00:00Z",
		"2026-12-01T23:00:00Z": "2026-12-01T12:00:00Z",
	} {
		at, _ := time.Parse(time.RFC3339, now)
		if got := valueMeasureEnd(at).Format(time.RFC3339); got != want {
			t.Fatalf("valueMeasureEnd(%s) = %s, want %s", now, got, want)
		}
	}
}

func TestPreviousValueReadingsFailClosedOnChangedMeasure(t *testing.T) {
	var previous model.Row
	if err := json.Unmarshal([]byte(`{"id":"old","facts":[
		{"fact-kind":"snapshot","at":"2026-03-06T12:00:00Z","ref":"abc","value":0.25},
		{"fact-kind":"event","at":"2026-03-06T12:00:00Z","value":1}]}`), &previous); err != nil {
		t.Fatal(err)
	}
	readings, err := previousValueReadings(previous, "old")
	if err != nil || len(readings) != 1 || readings[0].SHA != "abc" || readings[0].Value.String() != "0.25" {
		t.Fatalf("previous readings were not restored: %+v %v", readings, err)
	}
	if _, err := previousValueReadings(previous, "new"); err == nil {
		t.Fatal("changed measure silently continued the accepted series")
	}
}

func TestReadValueMeasureRejectsSymlinks(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, ".github", "value-measures")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "elsewhere.json")
	if err := os.WriteFile(target, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(directory, "worker.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := readValueMeasure(t.Context(), root, ".github/value-measures/worker.json"); err == nil {
		t.Fatal("followed a symlinked value-measure declaration")
	}
	if _, err := readValueMeasure(t.Context(), root, ".github/value-measures/../x.json"); err == nil {
		t.Fatal("read an unconfined value-measure declaration")
	}
}
