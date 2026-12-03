package adxtrace

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseRunCandidateDerivesKeyAndDirectory(t *testing.T) {
	logs := filepath.Join(t.TempDir(), "logs")
	tests := []struct {
		name string
		run  map[string]any
		want candidate
		key  string
	}{
		{
			name: "defaults directory from run id and completed day",
			run:  map[string]any{"status": "completed", "repository": "Octo/API", "run_id": "42", "run_attempt": "2", "completed_at": "2026-03-01T23:30:00-05:00"},
			key:  "42:2", want: candidate{run: "42", directory: "run-42", day: "2026-03-02", attempt: 2},
		},
		{
			name: "organization qualifies a bare repository and database id is the fallback identity",
			run:  map[string]any{"status": "completed", "organization": "octo", "repository": "api", "database_id": "7", "run_attempt": "1", "updated_at": "2026-03-01T00:00:00Z"},
			key:  "7:1", want: candidate{run: "7", directory: "run-7", day: "2026-03-01", attempt: 1},
		},
		{
			name: "absolute logs path becomes relative to the logs root",
			run:  map[string]any{"status": "completed", "repository": "octo/api", "run_id": "9", "run_attempt": "1", "completed_at": "2026-03-01T00:00:00Z", "logs_path": filepath.Join(logs, "run-9", "x")},
			key:  "9:1", want: candidate{run: "9", directory: filepath.Join("run-9", "x"), day: "2026-03-01", attempt: 1},
		},
		{
			name: "escaping directory is cleared",
			run:  map[string]any{"status": "completed", "repository": "octo/api", "run_id": "9", "run_attempt": "1", "completed_at": "2026-03-01T00:00:00Z", "logs_path": "../outside"},
			key:  "9:1", want: candidate{run: "9", directory: "", day: "2026-03-01", attempt: 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, got, ok, err := parseRunCandidate("run", tt.run, "octo/api", logs)
			if err != nil || !ok {
				t.Fatalf("parseRunCandidate ok=%v err=%v", ok, err)
			}
			if key != tt.key || got != tt.want {
				t.Fatalf("got %q %+v, want %q %+v", key, got, tt.key, tt.want)
			}
		})
	}
}

func TestParseRunCandidateSkipsNonCompletedRecords(t *testing.T) {
	for name, kind := range map[string]string{"other kind": "job", "empty kind": ""} {
		_, _, ok, err := parseRunCandidate(kind, map[string]any{"status": "completed"}, "octo/api", t.TempDir())
		if ok || err != nil {
			t.Fatalf("%s: ok=%v err=%v, want skipped", name, ok, err)
		}
	}
	_, _, ok, err := parseRunCandidate("run", map[string]any{"status": "in_progress", "repository": "other/repo"}, "octo/api", t.TempDir())
	if ok || err != nil {
		t.Fatalf("in-progress run: ok=%v err=%v, want skipped before scope checks", ok, err)
	}
}

func TestParseRunCandidateRejectsInvalidRuns(t *testing.T) {
	valid := func() map[string]any {
		return map[string]any{"status": "completed", "repository": "octo/api", "run_id": "42", "run_attempt": "1", "completed_at": "2026-03-01T00:00:00Z"}
	}
	tests := []struct {
		name   string
		mutate func(map[string]any)
		want   string
	}{
		{"out of scope repository", func(r map[string]any) { r["repository"] = "octo/other" }, "out-of-scope"},
		{"missing identity", func(r map[string]any) { delete(r, "run_id") }, "invalid trace run identity"},
		{"non numeric identity", func(r map[string]any) { r["run_id"] = "abc" }, "invalid trace run identity"},
		{"zero attempt", func(r map[string]any) { r["run_attempt"] = "0" }, "exact run attempt"},
		{"missing attempt", func(r map[string]any) { delete(r, "run_attempt") }, "exact run attempt"},
		{"missing timestamp", func(r map[string]any) { delete(r, "completed_at") }, "completed-run timestamp"},
		{"malformed timestamp", func(r map[string]any) { r["completed_at"] = "yesterday" }, "completed-run timestamp"},
		{"non string logs path", func(r map[string]any) { r["logs_path"] = 3 }, "invalid trace source directory"},
		{"blank logs path", func(r map[string]any) { r["logs_path"] = "  " }, "invalid trace source directory"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			run := valid()
			tt.mutate(run)
			_, _, ok, err := parseRunCandidate("run", run, "octo/api", t.TempDir())
			if ok || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("ok=%v err=%v, want error containing %q", ok, err, tt.want)
			}
		})
	}
}

func TestMergeCandidateReconcilesRepeatedAttempts(t *testing.T) {
	base := candidate{run: "1", directory: "run-1", day: "2026-03-01", attempt: 1}
	tests := []struct {
		name       string
		existing   *candidate
		incoming   candidate
		wantStored bool
		wantErr    bool
		wantFinal  candidate
	}{
		{"new key is stored", nil, base, true, false, base},
		{"identical repeat is replaced idempotently", &base, base, true, false, base},
		{"directoryless repeat never replaces a directory", &base, candidate{run: "1", day: "2026-03-01", attempt: 1}, false, false, base},
		{"directoryless record is upgraded by a directory", &candidate{run: "1", day: "2026-03-01", attempt: 1}, base, true, false, base},
		{"same directory and day is kept", &base, base, true, false, base},
		{"different directories are ambiguous", &base, candidate{run: "1", directory: "run-1b", day: "2026-03-01", attempt: 1}, false, true, base},
		{"same directory on another day is ambiguous", &base, candidate{run: "1", directory: "run-1", day: "2026-03-02", attempt: 1}, false, true, base},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := map[string]candidate{}
			if tt.existing != nil {
				out["1:1"] = *tt.existing
			}
			stored, err := mergeCandidate(out, "1:1", tt.incoming)
			if stored != tt.wantStored || (err != nil) != tt.wantErr {
				t.Fatalf("stored=%v err=%v, want stored=%v err=%v", stored, err, tt.wantStored, tt.wantErr)
			}
			if tt.existing != nil && !tt.wantStored && !tt.wantErr {
				if out["1:1"] != *tt.existing {
					t.Fatalf("existing candidate changed: %+v", out["1:1"])
				}
			}
			if tt.wantErr && out["1:1"] != tt.wantFinal {
				t.Fatalf("ambiguous merge mutated state: %+v", out["1:1"])
			}
			if tt.wantStored && out["1:1"] != tt.incoming {
				t.Fatalf("incoming candidate not stored: %+v", out["1:1"])
			}
		})
	}
}

func TestReadCandidatesEnforcesCapacityAndPropagatesErrors(t *testing.T) {
	line := func(id string) string {
		return `{"kind":"run","run":{"status":"completed","repository":"octo/api","run_id":"` + id + `","run_attempt":"1","completed_at":"2026-03-01T00:00:00Z"}}` + "\n"
	}
	out := map[string]candidate{}
	if err := readCandidates(t.Context(), strings.NewReader(line("1")+line("1")+line("2")), "octo/api", t.TempDir(), out, 2); err != nil || len(out) != 2 {
		t.Fatalf("within capacity: err=%v candidates=%d", err, len(out))
	}
	out = map[string]candidate{}
	if err := readCandidates(t.Context(), strings.NewReader(line("1")+line("2")+line("3")), "octo/api", t.TempDir(), out, 2); !errors.Is(err, ErrCapacity) {
		t.Fatalf("err = %v, want ErrCapacity", err)
	}
	if err := readCandidates(t.Context(), strings.NewReader("not json\n"), "octo/api", t.TempDir(), map[string]candidate{}, 2); err == nil {
		t.Fatal("malformed shard line accepted")
	}
	out = map[string]candidate{}
	if err := readCandidates(t.Context(), strings.NewReader(`{"kind":"job"}`+"\n"+line("5")), "octo/api", t.TempDir(), out, 2); err != nil || len(out) != 1 {
		t.Fatalf("non-run records: err=%v candidates=%d", err, len(out))
	}
}
