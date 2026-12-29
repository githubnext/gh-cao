package simulator

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"testing"
)

// failedRequestSample draws the request count of a run the way the session does.
func failedRequestSample(run HistoricalRun, seed int64) int {
	rng := rand.New(rand.NewPCG(uint64(run.sessionSeed(seed)), uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	slots := historyShortTurnsMin + rng.IntN(historyShortTurnsSpan)
	if rng.IntN(historyLongSessionEvery) == 0 {
		slots = historyLongTurnsMin + rng.IntN(historyLongTurnsSpan)
	}
	return historyRequestCount(run, seed, slots)
}

// 39 pooled failed sessions: p5/p25/p50/p75/p95 of 9/11/12/13/16 requests.
// The success-fitted marginal gave about 5/8/12/17/30.
func TestHistoryFailedRequestCountDistribution(t *testing.T) {
	const samples = 60_000
	counts := make([]int, 0, samples)
	for i := range samples {
		counts = append(counts, failedRequestSample(failedRunForElapsed(int64(i+1)), 42))
	}
	slices.Sort(counts)
	var got [5]int
	for i, target := range [...]struct{ p, want int }{{5, 9}, {25, 11}, {50, 12}, {75, 13}, {95, 16}} {
		got[i] = counts[samples*target.p/100-1]
		if float64(got[i]) < float64(target.want)*0.85 || float64(got[i]) > float64(target.want)*1.15+0.5 {
			t.Errorf("failed request count p%d = %d; want %d within 15%%", target.p, got[i], target.want)
		}
	}
	tail := 0
	for _, c := range counts {
		if c >= 24 {
			tail++
		}
	}
	if share := float64(tail) / samples; share < 0.015 || share > 0.045 {
		t.Errorf("long failed sessions share %.4f; want about 0.03", share)
	}
	t.Logf("n=%d failed requests p5/p25/p50/p75/p95=%v max=%d long share %.4f", samples, got, counts[samples-1], float64(tail)/samples)
}

// Successful attempts keep the success-fitted marginal.
func TestHistoryFailedRequestCountLeavesSuccessUnchanged(t *testing.T) {
	const samples = 20_000
	counts := make([]int, 0, samples)
	for i := range samples {
		run := failedRunForElapsed(int64(i + 1))
		run.Conclusion = new("success")
		counts = append(counts, failedRequestSample(run, 42))
	}
	slices.Sort(counts)
	if p95 := counts[samples*95/100-1]; p95 < 24 {
		t.Errorf("success request count p95 = %d; want the wide success-fitted tail", p95)
	}
}

func TestHistoryFailedRequestCountMonotoneAndBounded(t *testing.T) {
	previous := 0
	for rank := 0.0; rank < 1; rank += 1.0 / 4096 {
		count := historyFailedRequestCount(rank)
		if count < 1 || count > historyMaxRequests {
			t.Fatalf("rank %.5f gave %d requests", rank, count)
		}
		if rank < 1-historyFailedRequestTailShare && count < previous {
			t.Fatalf("body count fell from %d to %d at rank %.5f", previous, count, rank)
		}
		previous = count
	}
}

// The serialized session emits exactly the planned number of proxy requests
// and replays for a fixed seed.
func TestHistoryFailedRequestCountSerialization(t *testing.T) {
	for id := int64(1); id <= 100; id++ {
		run := failedRunForElapsed(id)
		if _, startup := historyStartupFailure(run, 42); startup {
			continue // Never started: no proxy requests (see history_startup_failure_test.go).
		}
		content, _, err := buildHistorySession("owner/repo", run, 42, true)
		if err != nil {
			t.Fatal(err)
		}
		replay, _, err := buildHistorySession("owner/repo", run, 42, true)
		if err != nil || !bytes.Equal(content, replay) {
			t.Fatalf("run %d: fixed seed did not replay: %v", id, err)
		}
		var requests int
		for line := range bytes.Lines(content) {
			var event struct{ Type string }
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			if event.Type == "firewall.token_usage" {
				requests++
			}
		}
		if want := failedRequestSample(run, 42); requests != want {
			t.Fatalf("run %d: %d proxy requests, want %d", id, requests, want)
		}
	}
}
