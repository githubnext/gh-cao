package simulator

import (
	"slices"
	"testing"
)

func routingLatencyRun(id int64) HistoricalRun {
	return failedRunForElapsed(id)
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
			if latency < 3_000 {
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
	if share := float64(retried) / samples; share < 0.015 || share > 0.035 {
		t.Errorf("retry share = %.4f, want about 0.025", share)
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
