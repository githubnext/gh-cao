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

// Fitted to 86 single-attempt classifier latencies of two disjoint windows
// (39 on 2026-12-23, 47 on 2026-12-30): pooled p5/p25/p50/p75/p95 of
// 293/364/494/565/695 ms. The previous single-window fit had 400/483/551/627/761
// ms and overstated the latest window (398 ms p50) by about 40%.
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
	}{{0.05, 293}, {0.25, 364}, {0.5, 494}, {0.75, 565}, {0.95, 695}} {
		if got := quantile(want.p); got < want.value*0.85 || got > want.value*1.15 {
			t.Errorf("p%.0f = %.0f ms, want %.0f ms within 15%%", want.p*100, got, want.value)
		}
	}
	if share := float64(retried) / samples; share < 0.27 || share > 0.39 {
		t.Errorf("retry share = %.4f, want about 0.33", share)
	}
}

// The router latency level drifts between windows (p50 544 ms on 2026-12-23,
// 398 ms on 2026-12-30): each two-hour block shifts the log-location by a
// shared offset with sd about 0.15 (moments of the pooled windows), and the
// level is the same for every run of a block.
func TestHistoryClassifierLatencyDriftsBetweenBlocks(t *testing.T) {
	const blocks, perBlock = 400, 120
	base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	var means []float64
	for b := range blocks {
		var sum float64
		var n int
		for i := range perBlock {
			run := HistoricalRun{ID: int64(b*perBlock + i + 1), Attempt: 1, CreatedAt: base.Add(time.Duration(b)*historyClassifierBlockLen + time.Duration(i)*30*time.Second)}
			if latency, attempts := historyClassifierLatency(run, 11); attempts == 1 {
				sum += math.Log(float64(latency))
				n++
			}
		}
		if n >= 60 { // healthy router blocks keep enough single attempts
			means = append(means, sum/float64(n))
		}
	}
	if len(means) < blocks/2 {
		t.Fatalf("only %d healthy blocks", len(means))
	}
	var grand, spread float64
	for _, m := range means {
		grand += m
	}
	grand /= float64(len(means))
	for _, m := range means {
		spread += (m - grand) * (m - grand)
	}
	sd := math.Sqrt(spread / float64(len(means)-1))
	// Block means add the within-block sigma/sqrt(n) of about 0.02.
	if sd < 0.12 || sd > 0.19 {
		t.Errorf("between-block sd of the log latency = %.3f, want about 0.15", sd)
	}
	if math.Abs(grand-historyClassifierMu) > 0.03 {
		t.Errorf("grand log mean = %.3f, want %.3f", grand, historyClassifierMu)
	}
	same := func(a, b time.Time) bool {
		x, _ := historyClassifierLatency(HistoricalRun{ID: 5, Attempt: 1, CreatedAt: a}, 11)
		y, _ := historyClassifierLatency(HistoricalRun{ID: 5, Attempt: 1, CreatedAt: b}, 11)
		return x == y
	}
	if !same(base.Add(10*time.Minute), base.Add(100*time.Minute)) {
		t.Error("runs of one two-hour block must share the latency level")
	}
	if historyClassifierLevel(HistoricalRun{CreatedAt: base}, 11) == historyClassifierLevel(HistoricalRun{CreatedAt: base.Add(2 * historyClassifierBlockLen)}, 11) {
		t.Error("distinct blocks should draw distinct latency levels")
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
