package simulator

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
)

func TestWorkloadExportConclusionDependencies(t *testing.T) {
	scenario, err := LoadScenario([]byte(`{"name":"workload-dependencies","repositories":1,"seed":42,
		"history":{"days":1,"runs_per_day":100,"as_of":"2026-12-29T20:00:00Z"}}`))
	if err != nil {
		t.Fatal(err)
	}
	records, err := scenario.WorkloadRecords()
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name      string
		runID     int64
		withEvals bool
	}{
		{name: "without evals", runID: 1},
		{name: "with evals and delayed safe outputs", runID: 6, withEvals: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index := slices.IndexFunc(records, func(record WorkloadRecord) bool {
				return record.RunID == tc.runID && record.Attempt == 1
			})
			if index < 0 {
				t.Fatalf("missing fixture run %d", tc.runID)
			}
			jobs := map[string]WorkloadJob{}
			for _, job := range records[index].Jobs {
				jobs[job.Name] = job
			}
			assertDependencies := func(jobName string, names ...string) {
				t.Helper()
				job, ok := jobs[jobName]
				if !ok {
					t.Fatalf("missing fixture job %s", jobName)
				}
				ids := make([]int64, 0, len(names))
				for _, name := range names {
					dependency, ok := jobs[name]
					if !ok {
						t.Fatalf("missing fixture prerequisite %s", name)
					}
					ids = append(ids, dependency.ID)
				}
				if !slices.Equal(job.Dependencies, names) || !slices.Equal(job.DependencyIDs, ids) {
					t.Errorf("%s dependencies = %v / %v, want %v / %v", jobName, job.Dependencies, job.DependencyIDs, names, ids)
				}
			}

			assertDependencies("safe_outputs", "detection")
			if _, hasPush := jobs["push_evals_state"]; hasPush != tc.withEvals {
				t.Fatal("fixture no longer matches the expected evals topology")
			}
			if !tc.withEvals {
				assertDependencies("conclusion", "safe_outputs")
				return
			}

			assertDependencies("evals", "detection")
			assertDependencies("push_evals_state", "evals")
			assertDependencies("conclusion", "safe_outputs", "push_evals_state")

			// Replay with new completion times so recorded timestamps cannot mask a missing edge.
			finishedAt := map[int64]int{jobs["push_evals_state"].ID: 10, jobs["safe_outputs"].ID: 20}
			readyAt := 0
			for _, id := range jobs["conclusion"].DependencyIDs {
				readyAt = max(readyAt, finishedAt[id])
			}
			if readyAt != finishedAt[jobs["safe_outputs"].ID] {
				t.Errorf("conclusion ready at %d, before delayed safe_outputs at %d", readyAt, finishedAt[jobs["safe_outputs"].ID])
			}
		})
	}
}

func TestWorkloadExportRerunUsageAndStableOrder(t *testing.T) {
	scenario, err := LoadScenario([]byte(`{"name":"offline-workload-fixture","repositories":1,"seed":42,
		"history":{"days":1,"runs_per_day":2,"as_of":"2026-12-29T20:00:00Z",
		"rerun_without_usage_id":2,"rerun_with_usage_id":1}}`))
	if err != nil {
		t.Fatal(err)
	}

	records, err := scenario.WorkloadRecords()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 4 {
		t.Fatalf("got %d attempt records, want 4", len(records))
	}

	run1 := records[0]
	run1Rerun := records[1]
	if run1.RunID != 1 || run1.Attempt != 1 || run1Rerun.RunID != 1 || run1Rerun.Attempt != 2 {
		t.Fatalf("unexpected run 1 attempts: %+v %+v", run1, run1Rerun)
	}
	if !run1.Usage.Present || run1.Usage.GitHubAPICalls == nil ||
		!run1Rerun.Usage.Present || run1Rerun.Usage.GitHubAPICalls == nil {
		t.Fatal("the producing rerun and first attempt must retain independent usage")
	}

	cancelled := records[3]
	if cancelled.Attempt != 2 || cancelled.AgentStartStatus != "cancelled_before_agent" ||
		cancelled.Usage.Present || cancelled.Usage.MissingReason != "cancelled_before_agent" ||
		cancelled.Usage.GitHubAPICalls != nil {
		t.Fatalf("cancelled rerun inherited usage or model state: %+v", cancelled)
	}

	var first bytes.Buffer
	if err := scenario.WriteWorkloadJSONL(&first); err != nil {
		t.Fatal(err)
	}
	var second bytes.Buffer
	if err := scenario.WriteWorkloadJSONL(&second); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("workload export changed across replay")
	}
	for _, line := range bytes.Split(bytes.TrimSpace(first.Bytes()), []byte("\n")) {
		var decoded WorkloadRecord
		if err := json.Unmarshal(line, &decoded); err != nil {
			t.Fatalf("invalid exported JSONL: %v", err)
		}
		if decoded.Schema != WorkloadSchemaName || decoded.SchemaVersion != WorkloadSchemaVersion ||
			decoded.Generator != WorkloadGeneratorName || decoded.GeneratorVersion != WorkloadGeneratorVer {
			t.Fatalf("invalid workload envelope: %+v", decoded)
		}
	}
}
