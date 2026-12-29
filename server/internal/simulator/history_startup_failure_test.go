package simulator

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
)

// Share of failed attempts that never start the agent: 9 of 50 (non-incident
// windows of one public upstream); agent-job wall p5/p25/p50/p75/p95 of
// 60/88/104/130/170 s (pooled n=44).
func TestHistoryStartupFailureDistribution(t *testing.T) {
	const samples = 60_000
	walls := make([]int64, 0, samples/4)
	for i := range samples {
		if wall, ok := historyStartupFailure(failedRunForElapsed(int64(i+1)), 42); ok {
			walls = append(walls, wall.Milliseconds())
		}
	}
	if share := float64(len(walls)) / samples; share < 0.18*0.9 || share > 0.18*1.1 {
		t.Errorf("start-up share = %.4f; want 0.18 within 10%%", share)
	}
	slices.Sort(walls)
	var got [5]int64
	for i, target := range [...]struct{ p, millis int64 }{{5, 60_000}, {25, 88_000}, {50, 104_000}, {75, 130_000}, {95, 170_000}} {
		got[i] = walls[int64(len(walls))*target.p/100-1]
		if got[i]*100 < target.millis*85 || got[i]*100 > target.millis*115 {
			t.Errorf("start-up wall p%d = %d ms; want %d ms within 15%%", target.p, got[i], target.millis)
		}
	}
	t.Logf("n=%d of %d start-up wall ms p5/p25/p50/p75/p95=%v min=%d max=%d", len(walls), samples, got, walls[0], walls[len(walls)-1])
}

func TestHistoryStartupFailureOnlyAffectsFailures(t *testing.T) {
	for _, conclusion := range []*string{nil, new("success"), new("cancelled"), new("skipped")} {
		for id := int64(1); id <= 2_000; id++ {
			run := failedRunForElapsed(id)
			run.Conclusion = conclusion
			if _, ok := historyStartupFailure(run, 42); ok {
				t.Fatalf("conclusion %v run %d must not be a start-up failure", conclusion, id)
			}
		}
	}
	// Deterministic for a fixed seed and attempt, independent of other draws.
	for id := int64(1); id <= 500; id++ {
		run := failedRunForElapsed(id)
		first, ok1 := historyStartupFailure(run, 42)
		second, ok2 := historyStartupFailure(run, 42)
		if first != second || ok1 != ok2 {
			t.Fatalf("run %d: fixed seed did not replay", id)
		}
	}
}

// A start-up failure has no assistant session: no prompt, request, token or
// tool event, and an agent job result that spans the planned window.
func TestHistoryStartupFailureSession(t *testing.T) {
	found := 0
	for id := int64(1); id <= 400 && found < 20; id++ {
		run := failedRunForElapsed(id)
		wall, ok := historyStartupFailure(run, 42)
		if !ok {
			continue
		}
		found++
		content, times, err := buildHistorySession("owner/repo", run, 42, true)
		if err != nil {
			t.Fatal(err)
		}
		replay, _, err := buildHistorySession("owner/repo", run, 42, true)
		if err != nil || !bytes.Equal(content, replay) {
			t.Fatalf("run %d: fixed seed did not replay: %v", id, err)
		}
		if got := times.end.Sub(times.start); got != wall {
			t.Fatalf("run %d: session window %v, want start-up wall %v", id, got, wall)
		}
		var result, jobResult int
		for line := range bytes.Lines(content) {
			var event struct {
				Type string
				Data struct {
					Outcome, Result, JobID string
					DurationMs             int
				}
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			switch event.Type {
			case "firewall.token_usage", "prompt.user", "session.start", "session.result", "assistant.message", "tool.execution_start", "mcp.tool_call":
				t.Fatalf("run %d: start-up failure emitted %s", id, event.Type)
			case "execution.result":
				result++
				if event.Data.Outcome != "failure" || int64(event.Data.DurationMs) != wall.Milliseconds() {
					t.Fatalf("run %d: execution result %+v", id, event.Data)
				}
			case "workflow.job_result":
				jobResult++
				if event.Data.JobID != "agent" || event.Data.Result != "failure" || int64(event.Data.DurationMs) != wall.Milliseconds() {
					t.Fatalf("run %d: agent job result %+v", id, event.Data)
				}
			}
		}
		if result != 1 || jobResult != 1 {
			t.Fatalf("run %d: %d execution results and %d agent job results, want one each", id, result, jobResult)
		}
		log, err := historyAgentStepLog(run, 42)
		if err != nil || !bytes.Contains(log, []byte("Agent setup failed.")) || bytes.Contains(log, []byte("Agent loop started.")) {
			t.Fatalf("run %d: step log %q, %v", id, log, err)
		}
		// The elapsed-time fit still ends the run after the detection and
		// conclusion jobs: the run outlives the short agent job.
		if remainder := times.completion.Sub(times.end); remainder < 60_000_000_000 {
			t.Fatalf("run %d: only %v after the agent job", id, remainder)
		}
	}
	if found < 20 {
		t.Fatalf("found %d start-up failures, want 20", found)
	}
}
