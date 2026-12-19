package simulator

import (
	"bytes"
	"encoding/json"
	"testing"
)

// Threat detection is part of every completed gh-aw run that reaches the
// detection job. The simulator must emit the unified detection.result with the
// same shape the native collector reads, and only failed runs may carry a threat.
func TestHistoryDetectionVerdicts(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	var clear, threats, silentFailures int
	for repo := range 3 {
		for offset := range 600 {
			run := scenario.HistoricalRun(repo, offset)
			if run.Conclusion == nil {
				continue
			}
			content, err := historySession(repositoryName(repo), run, scenario.Seed)
			if err != nil {
				t.Fatal(err)
			}
			var results []map[string]any
			for _, line := range bytes.Split(bytes.TrimSpace(content), []byte("\n")) {
				var event struct {
					Type       string         `json:"type"`
					Data       map[string]any `json:"data"`
					Provenance map[string]any `json:"provenance"`
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				if event.Type == "detection.result" {
					if event.Provenance["component"] != "detection" || event.Provenance["phase"] != "detection" {
						t.Fatalf("run %d: detection provenance %v", run.ID, event.Provenance)
					}
					results = append(results, event.Data)
				}
			}
			if len(results) > 1 {
				t.Fatalf("run %d: %d detection results", run.ID, len(results))
			}
			switch *run.Conclusion {
			case "success":
				if len(results) != 1 || results[0]["jobResult"] != "success" || results[0]["promptInjection"] != false ||
					results[0]["secretLeak"] != false || results[0]["maliciousPatch"] != false {
					t.Fatalf("successful run %d lacks a clear verdict: %v", run.ID, results)
				}
				clear++
			case "failure":
				if len(results) == 0 {
					silentFailures++
					continue
				}
				flags := 0
				for _, name := range []string{"promptInjection", "secretLeak", "maliciousPatch"} {
					if results[0][name] == true {
						flags++
					}
				}
				if results[0]["reason"] != "threat_detected" || flags != 1 {
					t.Fatalf("failed run %d has an inconsistent threat verdict: %v", run.ID, results[0])
				}
				threats++
			default:
				if len(results) != 0 {
					t.Fatalf("%s run %d must not report detection: %v", *run.Conclusion, run.ID, results)
				}
			}
			replay, err := historySession(repositoryName(repo), run, scenario.Seed)
			if err != nil || !bytes.Equal(content, replay) {
				t.Fatalf("run %d session is not deterministic: %v", run.ID, err)
			}
		}
	}
	if clear == 0 || threats == 0 || silentFailures == 0 {
		t.Fatalf("verdict coverage clear=%d threats=%d failures without detection=%d", clear, threats, silentFailures)
	}
}
