package simulator

import (
	"slices"
	"testing"
	"time"
)

func failedRunForElapsed(id int64) HistoricalRun {
	return HistoricalRun{ID: id, Attempt: 1, CreatedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Status: "completed", Conclusion: new("failure")}
}

// Fitted to 56 failed attempts (9 fresh, 47 incident): pooled elapsed quantiles
// p5/p25/p50/p75/p95 of 420/447/484/534/650 s. The old model ended a failed run
// with its session (p50 131 s).
func TestHistoryFailedRunElapsedDistribution(t *testing.T) {
	const samples = 40_000
	elapsed, outside := make([]int64, 0, samples), make([]int64, 0, samples)
	for i := range samples {
		run := failedRunForElapsed(int64(i + 1))
		_, times, err := buildHistorySession("", run, 42, false)
		if err != nil {
			t.Fatal(err)
		}
		if !times.start.After(run.startedAt()) || !times.end.After(times.start) || !times.completion.After(times.end) {
			t.Fatalf("run %d: failed attempt must queue before and finish after its session: %+v", run.ID, times)
		}
		if updated := historyRunUpdatedAt(run, 42); !updated.Equal(times.completion) {
			t.Fatalf("run %d: updated_at %s differs from the session completion %s", run.ID, updated, times.completion)
		}
		elapsed = append(elapsed, times.completion.Sub(run.startedAt()).Milliseconds())
		outside = append(outside, (times.completion.Sub(run.startedAt()) - times.end.Sub(times.start)).Milliseconds())
	}
	again, _ := historySessionClock(failedRunForElapsed(7), 42)
	if first, _ := historySessionClock(failedRunForElapsed(7), 42); !first.completion.Equal(again.completion) || !first.start.Equal(again.start) {
		t.Fatal("replaying a failed run with the same seed changed its clocks")
	}
	if other, _ := historySessionClock(failedRunForElapsed(7), 43); other.completion.Equal(again.completion) {
		t.Fatal("the scenario seed did not change the failed run elapsed time")
	}
	slices.Sort(elapsed)
	var got [5]int64
	for i, target := range [...]struct{ p, millis int64 }{{5, 420_000}, {25, 447_000}, {50, 484_000}, {75, 534_000}, {95, 650_000}} {
		got[i] = elapsed[samples*target.p/100-1]
		// Shorter minimum window than observed at the tail; see the model comment.
		tolerance := int64(15)
		if target.p == 5 || target.p == 25 {
			tolerance = 10
		}
		if got[i]*100 < target.millis*(100-tolerance) || got[i]*100 > target.millis*(100+tolerance) {
			t.Errorf("failed elapsed p%d = %d ms; want %d ms within %d%%", target.p, got[i], target.millis, tolerance)
		}
	}
	slices.Sort(outside)
	t.Logf("n=%d failed elapsed ms p5/p25/p50/p75/p95=%v; outside-session p50=%d", samples, got, outside[samples/2])
}

func TestHistoryFailedAgentJobFollowsSessionClock(t *testing.T) {
	scenario := Scenario{Name: "failed-agent-job", Seed: 42, Repositories: 1,
		History: &History{Days: 2, RunsPerDay: 60, AsOf: "2026-10-01T12:00:00Z"}}
	var checked int
	for offset := range 120 {
		run := scenario.HistoricalRun(0, offset)
		if run.Conclusion == nil || *run.Conclusion != "failure" {
			continue
		}
		checked++
		_, times, err := buildHistorySession("", run, scenario.Seed, false)
		if err != nil {
			t.Fatal(err)
		}
		log, err := historyAgentStepLog(run, scenario.Seed)
		if err != nil {
			t.Fatal(err)
		}
		if want := times.start.Format("2006-01-02T15:04:05.000Z"); string(log[:len(want)]) != want {
			t.Fatalf("run %d: agent log starts at %q, want the session start %s", run.ID, log[:len(want)], want)
		}
		if !times.start.After(run.startedAt()) {
			t.Fatalf("run %d: failed attempt has no queue before its session", run.ID)
		}
	}
	if checked < 5 {
		t.Fatalf("only %d failed runs sampled", checked)
	}
}
