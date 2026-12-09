package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"testing"
)

func TestHistoryRoutedSessionOutputByProxyWorkload(t *testing.T) {
	scenario := Scenario{Seed: 19, History: &History{Days: 20, RunsPerDay: 200, AsOf: "2026-12-01T00:00:00Z"}}
	cohorts := [...]struct {
		name     string
		rates    []float64
		p50, p95 float64
	}{
		{name: "at most 6 seconds per request", p50: 194.2, p95: 219.7},
		{name: "over 6 seconds per request", p50: 222.0, p95: 233.5},
	}
	repository := repositoryName(0)
	var replayRun HistoricalRun
	var replayBytes []byte
	var budgetMismatches int
	for offset := range 4000 {
		run := scenario.HistoricalRun(0, offset)
		if run.Conclusion == nil || *run.Conclusion != "success" || !historyRoute(run, scenario.Seed).routed {
			continue
		}
		content, err := historySession(repository, run, scenario.Seed)
		if err != nil {
			t.Fatal(err)
		}
		if replayBytes == nil {
			replayRun, replayBytes = run, content
		}
		var requests, tokens, proxyMillis int
		for line := range bytes.Lines(content) {
			if !bytes.Contains(line, []byte(`"type":"firewall.token_usage"`)) {
				continue
			}
			var event struct {
				Data struct {
					DurationMs int
					Usage      struct{ OutputTokens int }
				}
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			requests++
			tokens += event.Data.Usage.OutputTokens
			proxyMillis += event.Data.DurationMs
		}
		if requests == 0 || proxyMillis == 0 {
			t.Fatal("successful routed session has no timed proxy token usage")
		}
		if tokens != historySessionOutputTokens(run, scenario.Seed, requests, proxyMillis) {
			budgetMismatches++
		}
		idx := 0
		if proxyMillis > 6000*requests {
			idx = 1
		}
		cohorts[idx].rates = append(cohorts[idx].rates, 1000*float64(tokens)/float64(proxyMillis))
	}

	// Replay after drawing other sessions to rule out a shared random stream.
	replay, err := historySession(repository, replayRun, scenario.Seed)
	if err != nil || !bytes.Equal(replayBytes, replay) {
		t.Fatalf("routed output did not replay for the same scenario and run: %v", err)
	}
	if budgetMismatches != 0 {
		t.Errorf("%d sessions did not emit exactly the sampled token budget", budgetMismatches)
	}
	for _, c := range cohorts {
		if len(c.rates) < 100 {
			t.Fatalf("%s: only %d synthetic sessions", c.name, len(c.rates))
		}
		slices.Sort(c.rates)
		for p, want := range map[int]float64{50: c.p50, 95: c.p95} {
			got := c.rates[(len(c.rates)-1)*p/100]
			if math.Abs(got-want) > want*0.05 {
				t.Errorf("%s: p%d = %.1f tokens/s, want %.1f within 5%%", c.name, p, got, want)
			}
		}
	}
}
