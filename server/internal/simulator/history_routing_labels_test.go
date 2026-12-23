package simulator

import (
	"math"
	"testing"
)

// Fitted to 44 routed attempts (2026-12-23 21:15-22:43 UTC). The former model
// always reported chore/repository, uniform easy/medium/hard complexity and
// low/medium/high effort.
func TestHistoryRoutingLabelDistribution(t *testing.T) {
	const samples = 80_000
	counts := map[string]int{}
	routed := 0
	for i := range samples {
		route := historyRoute(failedRunForElapsed(int64(i+1)), 42)
		if !route.routed {
			continue
		}
		routed++
		for _, key := range []string{
			"type=" + route.taskType, "scope=" + route.scope, "complexity=" + route.complexity,
			"mode=" + route.mode, "objective=" + route.objectiveMode, "effort=" + route.effort,
			"pair=" + route.taskType + "/" + route.scope, "modeEffort=" + route.mode + "/" + route.effort,
		} {
			counts[key]++
		}
	}
	if share := float64(routed) / samples; share < 0.69 || share > 0.71 {
		t.Fatalf("routed share = %.4f, want the unchanged 0.70", share)
	}
	for key, want := range map[string]float64{
		"type=review": 25.0 / 44, "type=chore": 10.0 / 44, "type=fix": 4.0 / 44, "type=analyze": 3.0 / 44,
		"scope=multi_file": 27.0 / 44, "scope=subsystem": 16.0 / 44,
		"complexity=medium": 32.0 / 44, "complexity=hard": 7.0 / 44, "complexity=easy": 4.0 / 44,
		"mode=economy": 34.0 / 44, "mode=balanced": 10.0 / 44,
		"objective=economy": 33.0 / 44, "objective=auto": 6.0 / 44,
		"effort=xhigh": 29.0 / 44, "effort=medium": 9.0 / 44, "effort=high": 4.0 / 44, "effort=max": 2.0 / 44,
		"pair=review/multi_file": 22.0 / 44, "pair=chore/subsystem": 7.0 / 44,
		"modeEffort=economy/xhigh": 24.0 / 44, "modeEffort=balanced/high": 3.0 / 44,
	} {
		got := float64(counts[key]) / float64(routed)
		if math.Abs(got-want) > 0.015 {
			t.Errorf("%s share = %.4f, want %.4f", key, got, want)
		}
	}
	// Observed combinations only: an easy-looking draw never invents a tier.
	for _, key := range []string{"effort=low", "scope=repository", "type=coding"} {
		if counts[key] != 0 {
			t.Errorf("unobserved label %s was generated %d times", key, counts[key])
		}
	}
}

func TestHistoryRoutingLabelsAreReproducible(t *testing.T) {
	a := historyRoute(failedRunForElapsed(9), 42)
	if b := historyRoute(failedRunForElapsed(9), 42); a != b {
		t.Fatalf("the same seed and run changed the routing choice: %+v vs %+v", a, b)
	}
	distinct := false
	for id := int64(1); id < 200 && !distinct; id++ {
		x, y := historyRoute(failedRunForElapsed(id), 42), historyRoute(failedRunForElapsed(id), 43)
		distinct = x.taskType != y.taskType || x.complexity != y.complexity || x.effort != y.effort || x.mode != y.mode
	}
	if !distinct {
		t.Fatal("the scenario seed did not change the routing labels")
	}
}

// The labels use their own stream, so adding them leaves the routed decision
// and the classifier latency of every run unchanged.
func TestHistoryRoutingLabelsKeepOtherDraws(t *testing.T) {
	for id := int64(1); id < 200; id++ {
		run := failedRunForElapsed(id)
		route := historyRoute(run, 42)
		latency, attempts := historyClassifierLatency(run, 42)
		if route.latencyMs != latency || route.attempts != attempts {
			t.Fatalf("run %d: classifier draw changed", id)
		}
	}
}
