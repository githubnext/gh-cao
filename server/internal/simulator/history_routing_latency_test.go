package simulator

import (
	"math"
	"slices"
	"testing"
	"time"
)

// routingLatencyRun spreads runs over many two-hour router episodes.
func routingLatencyRun(id int64) HistoricalRun {
	run := failedRunForElapsed(id)
	run.CreatedAt = run.CreatedAt.Add(time.Duration(id%5_000) * 37 * time.Minute)
	return run
}

// Fitted to 40 routed attempts (2026-12-23 07:10-11:18 UTC): 39 single-attempt
// classifier latencies with p5/p25/p50/p75/p95 of 415/476/544/648/726 ms and one
// retried selection. The old uniform 300-1200 ms draw had p50 750 and p95 1155.
func TestHistoryClassifierLatencyDistribution(t *testing.T) {
	const samples = 60_000
	var single []int
	retried := 0
	for i := range samples {
		latency, attempts := historyClassifierLatency(routingLatencyRun(int64(i+1)), 42)
		switch attempts {
		case 1:
			single = append(single, latency)
		case 2:
			retried++
			if latency < 600 {
				t.Fatalf("a retried classification took only %d ms", latency)
			}
		default:
			t.Fatalf("attempts = %d", attempts)
		}
	}
	slices.Sort(single)
	quantile := func(p float64) float64 { return float64(single[int(p*float64(len(single)-1))]) }
	for _, want := range []struct {
		p, value float64
	}{{0.05, 415}, {0.25, 476}, {0.5, 544}, {0.75, 648}, {0.95, 726}} {
		if got := quantile(want.p); got < want.value*0.85 || got > want.value*1.15 {
			t.Errorf("p%.0f = %.0f ms, want %.0f ms within 15%%", want.p*100, got, want.value)
		}
	}
	if share := float64(retried) / samples; share < 0.27 || share > 0.39 {
		t.Errorf("retry share = %.4f, want about 0.33", share)
	}
}

// Retries arrive in episodes: 26 of 27 selections after 17:30 retried while all
// 20 before it did not. Each two-hour block must be either mostly healthy or
// mostly degraded, and retried selections take p5/p50/p95 of about 2.7/4.5/7.5 s
// (26 attempts, 2026-12-26 15:50-19:26 UTC; 1.8-6.3 s earlier).
func TestHistoryClassifierRetryEpisodes(t *testing.T) {
	const perBlock = 200
	base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	degraded, blocks := 0, 600
	var retried []int
	for b := range blocks {
		retries := 0
		for i := range perBlock {
			run := HistoricalRun{ID: int64(b*perBlock + i + 1), Attempt: 1, CreatedAt: base.Add(time.Duration(b)*historyClassifierRetryBlock + time.Duration(i)*30*time.Second)}
			latency, attempts := historyClassifierLatency(run, 7)
			if attempts == 2 {
				retries++
				retried = append(retried, latency)
			}
		}
		switch share := float64(retries) / perBlock; {
		case share > 0.8:
			degraded++
		case share > 0.1:
			t.Fatalf("block %d retry share %.2f is neither healthy nor degraded", b, share)
		}
	}
	if share := float64(degraded) / float64(blocks); share < 0.27 || share > 0.39 {
		t.Errorf("degraded block share = %.3f, want about 0.33", share)
	}
	slices.Sort(retried)
	q := func(p float64) float64 { return float64(retried[int(p*float64(len(retried)-1))]) }
	for _, want := range []struct{ p, value float64 }{{0.05, 2_700}, {0.5, 4_500}, {0.95, 7_500}} {
		if got := q(want.p); math.Abs(got-want.value) > want.value*0.15 {
			t.Errorf("retried p%.0f = %.0f ms, want %.0f ms within 15%%", want.p*100, got, want.value)
		}
	}
}

func TestHistoryClassifierLatencyIsReproducible(t *testing.T) {
	a, attemptsA := historyClassifierLatency(routingLatencyRun(9), 42)
	b, attemptsB := historyClassifierLatency(routingLatencyRun(9), 42)
	if a != b || attemptsA != attemptsB {
		t.Fatal("the same seed and run changed the classifier latency")
	}
	distinct := false
	for id := int64(1); id < 50 && !distinct; id++ {
		x, _ := historyClassifierLatency(routingLatencyRun(id), 42)
		y, _ := historyClassifierLatency(routingLatencyRun(id), 43)
		distinct = x != y
	}
	if !distinct {
		t.Fatal("the scenario seed did not change the classifier latency")
	}
	// The other routing draws must not depend on the latency stream.
	if got := historyRoute(routingLatencyRun(9), 42); got.latencyMs != a || got.attempts != attemptsA {
		t.Fatalf("route latency %d/%d differs from the stream %d/%d", got.latencyMs, got.attempts, a, attemptsA)
	}
}

func TestHistoryClassifierRetryShareIsReproducible(t *testing.T) {
	run := routingLatencyRun(11)
	if historyClassifierRetryShare(run, 42) != historyClassifierRetryShare(run, 42) {
		t.Fatal("the same seed and block changed the retry share")
	}
	distinct := false
	for id := int64(1); id < 200 && !distinct; id++ {
		distinct = historyClassifierRetryShare(routingLatencyRun(id), 42) != historyClassifierRetryShare(routingLatencyRun(id), 43)
	}
	if !distinct {
		t.Fatal("the scenario seed did not change the router episodes")
	}
}
