package simulator

import (
	"bytes"
	"encoding/json"
	"testing"
)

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
