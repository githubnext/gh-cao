package simulator

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
)

// Failed agent-job duration: 77 pooled failed attempts (30 fresh, 47 incident)
// with p5/p25/p50/p75/p95 of 62/94/121/152/198 s. The success-fitted workload
// alone gave 33/80/132/206/429 s.
func TestHistoryFailedSessionWallDistribution(t *testing.T) {
	const samples = 40_000
	wall := make([]int64, 0, samples)
	for i := range samples {
		run := failedRunForElapsed(int64(i + 1))
		times, err := historySessionClock(run, 42)
		if err != nil {
			t.Fatal(err)
		}
		wall = append(wall, times.end.Sub(times.start).Milliseconds())
	}
	slices.Sort(wall)
	var got [5]int64
	for i, target := range [...]struct{ p, millis int64 }{{5, 62_000}, {25, 94_000}, {50, 121_000}, {75, 152_000}, {95, 198_000}} {
		got[i] = wall[samples*target.p/100-1]
		if got[i]*100 < target.millis*85 || got[i]*100 > target.millis*115 {
			t.Errorf("failed session wall p%d = %d ms; want %d ms within 15%%", target.p, got[i], target.millis)
		}
	}
	t.Logf("n=%d failed session wall ms p5/p25/p50/p75/p95=%v max=%d", samples, got, wall[samples-1])
}

func TestHistoryFailedWallTargetIsMonotone(t *testing.T) {
	previous := 0
	for natural := 0; natural <= 2_000_000; natural += 997 {
		target := historyFailedWallTarget(natural)
		if target < previous {
			t.Fatalf("target %d at natural wall %d fell below %d", target, natural, previous)
		}
		previous = target
	}
	if first, last := historyFailedWallTarget(0), historyFailedWallTarget(1<<40); first != 38_000 || last != 391_000 {
		t.Fatalf("bounds %d and %d, want 38000 and 391000", first, last)
	}
}

// The stretched clocks must stay consistent in the serialized session: the
// request latencies sum to the session proxy time that prices it, and the
// session result spans the planned window.
func TestHistoryFailedSessionWallSerialization(t *testing.T) {
	for id := int64(1); id <= 200; id++ {
		run := failedRunForElapsed(id)
		if _, startup := historyStartupFailure(run, 42); startup {
			continue // Never started: no session result (see history_startup_failure_test.go).
		}
		content, times, err := buildHistorySession("owner/repo", run, 42, true)
		if err != nil {
			t.Fatal(err)
		}
		replay, _, err := buildHistorySession("owner/repo", run, 42, true)
		if err != nil || !bytes.Equal(content, replay) {
			t.Fatalf("run %d: fixed seed did not replay: %v", id, err)
		}
		var latency, duration, requests int
		for line := range bytes.Lines(content) {
			var event struct {
				Type string
				Data struct{ DurationMs int }
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			switch event.Type {
			case "firewall.token_usage":
				if event.Data.DurationMs < 1 {
					t.Fatalf("run %d: request latency %d ms", id, event.Data.DurationMs)
				}
				latency += event.Data.DurationMs
				requests++
			case "session.result":
				duration = event.Data.DurationMs
			}
		}
		if want := times.end.Sub(times.start).Milliseconds(); int64(duration) != want {
			t.Fatalf("run %d: session result spans %d ms, planned window %d ms", id, duration, want)
		}
		if int64(latency) > int64(duration) || requests == 0 {
			t.Fatalf("run %d: %d ms of request latency exceeds the %d ms session", id, latency, duration)
		}
	}
}
