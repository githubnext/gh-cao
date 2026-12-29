package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"testing"
)

func TestHistoryProxyAICDistribution(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	type sessionCost struct{ aic, latency int }
	var costs []sessionCost
	var replayed bool
	for repo := range 4 {
		for offset := range 1000 {
			run := scenario.HistoricalRun(repo, offset)
			if run.Conclusion == nil {
				continue
			}
			if _, startup := historyStartupFailure(run, scenario.Seed); startup {
				continue // No request, so no session cost.
			}
			name := repositoryName(repo)
			content, err := historySession(name, run, scenario.Seed)
			if err != nil {
				t.Fatal(err)
			}
			if !replayed {
				replay, err := historySession(name, run, scenario.Seed)
				if err != nil || !bytes.Equal(content, replay) {
					t.Fatalf("fixed seed and run did not replay: %v", err)
				}
				replayed = true
			}
			var cost sessionCost
			var baseline *float64
			for line := range bytes.Lines(content) {
				var event struct {
					Type string
					Data struct {
						AIC        *float64
						DurationMs int
					}
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				switch event.Type {
				case "firewall.token_usage":
					if event.Data.AIC == nil || *event.Data.AIC < 0 {
						t.Fatalf("run %d: request lacks valid AIC", run.ID)
					}
					cost.aic += int(math.Round(*event.Data.AIC * historyAICUnits))
					cost.latency += event.Data.DurationMs
				case "model.baseline_estimate":
					baseline = event.Data.AIC
				}
			}
			if want := historySessionAIC(run, scenario.Seed, cost.latency); cost.aic != want {
				t.Fatalf("run %d: allocated %d AIC units, want %d", run.ID, cost.aic, want)
			}
			if baseline != nil && int(math.Round(*baseline*historyAICUnits)) != (cost.aic*8+2)/5 {
				t.Fatalf("run %d: baseline %.4f disagrees with %d allocated AIC units", run.ID, *baseline, cost.aic)
			}
			costs = append(costs, cost)
		}
	}
	if len(costs) < 3000 {
		t.Fatalf("sampled %d sessions, want at least 3000", len(costs))
	}
	checkQuantile := func(label string, sample []sessionCost, percentile int, want float64) {
		t.Helper()
		values := make([]int, len(sample))
		for i, cost := range sample {
			values[i] = cost.aic
		}
		slices.Sort(values)
		got := float64(values[(len(values)-1)*percentile/100]) / historyAICUnits
		if math.Abs(got-want) > want*0.15 {
			t.Errorf("%s p%d: %.4f AIC, want %.4f within 15%%", label, percentile, got, want)
		}
	}
	for _, q := range []struct {
		percentile int
		want       float64
	}{{5, 0.662}, {25, 0.877}, {50, 1.502}, {75, 5.110}, {95, 11.828}} {
		checkQuantile("all sessions", costs, q.percentile, q.want)
	}

	// A fit sampled independently of workload would pass the marginals but
	// miss the observed cost difference between the latency quartiles.
	slices.SortFunc(costs, func(a, b sessionCost) int { return a.latency - b.latency })
	checkQuantile("fastest latency quartile", costs[:len(costs)/4], 50, 0.727)
	checkQuantile("slowest latency quartile", costs[3*len(costs)/4:], 50, 8.646)
}
