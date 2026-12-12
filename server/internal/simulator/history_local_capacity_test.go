package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"testing"
)

func TestHistoryNonShellCapacityDistribution(t *testing.T) {
	scenario := Scenario{Seed: 42, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-10T00:00:00Z"}}
	var capacity, total []int
	var replayed bool
	var shellBands, tail [2]int
	for repo := range 8 {
		for offset := range 1000 {
			run := scenario.HistoricalRun(repo, offset)
			if run.Conclusion == nil || *run.Conclusion != "success" {
				continue
			}
			trace, end, err := renderHistorySession(repositoryName(repo), run, scenario.Seed, true)
			if err != nil {
				t.Fatal(err)
			}
			var local, tools, shell int
			for line := range bytes.Lines(trace) {
				var event struct {
					Type string
					Data struct{ ToolName, AgentID string }
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				if event.Type == "tool.execution_start" && event.Data.AgentID == "" {
					tools++
					switch event.Data.ToolName {
					case historyFileReadTool, historyOtherLocal:
						local++
					case historyShellTool:
						shell++
					}
				}
			}
			band := 0
			if shell > 12 {
				band = 1
			}
			shellBands[band]++
			if local > 19 {
				tail[band]++
			}
			if local >= 34 && !replayed {
				replay, replayEnd, err := renderHistorySession(repositoryName(repo), run, scenario.Seed, true)
				_, clockEnd, clockErr := renderHistorySession(repositoryName(repo), run, scenario.Seed, false)
				if err != nil || clockErr != nil || !bytes.Equal(trace, replay) || !end.Equal(replayEnd) || !end.Equal(clockEnd) {
					t.Fatalf("tail trace or clock did not replay: %v, %v", err, clockErr)
				}
				replayed = true
			}
			capacity = append(capacity, local)
			total = append(total, tools)
		}
	}
	if len(capacity) < 4000 {
		t.Fatalf("only %d successful traces", len(capacity))
	}
	quantiles := func(sample []int) (out [5]int) {
		slices.Sort(sample)
		for i, p := range [...]int{5, 25, 50, 75, 95} {
			out[i] = sample[(len(sample)*p-1)/100]
		}
		return out
	}
	got := quantiles(capacity)
	t.Logf("n=%d; p5/p25/p50/p75/p95: non-shell local=%v, all paired root=%v; tail counts by shell band=%v of %v", len(capacity), got, quantiles(total), tail, shellBands)
	// 26 successful Copilot sessions, Dec 10–11 UTC. The tail has only five
	// observations; check central and upper coverage without freezing draws.
	for _, q := range []struct{ p, got, want int }{{50, got[2], 8}, {95, got[4], 34}} {
		if math.Abs(float64(q.got-q.want)) > 0.15*float64(q.want) {
			t.Errorf("non-shell local calls p%d=%d, want %d within 15%%", q.p, q.got, q.want)
		}
	}
	if low, high := float64(tail[0])/float64(shellBands[0]), float64(tail[1])/float64(shellBands[1]); low < 0.20 || high < 0.03 || low < 3*high {
		t.Errorf("non-shell tail should be more common in light shell workloads; shares %.3f and %.3f", low, high)
	}
	if !replayed {
		t.Error("no high-capacity trace replayed")
	}
}
