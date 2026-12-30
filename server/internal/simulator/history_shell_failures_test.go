package simulator

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
)

func TestHistoryShellFailureDistribution(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-10T00:00:00Z"}}
	var counts []int
	var affected, shellCalls, failures, repeats int
	for repo := range 4 {
		for offset := range 1000 {
			run := scenario.HistoricalRun(repo, offset)
			repository := repositoryName(repo)
			trace, end, err := renderHistorySession(repository, run, scenario.Seed, true)
			if err != nil {
				t.Fatal(err)
			}
			succeeded := run.Conclusion != nil && *run.Conclusion == "success"
			started := map[string]string{}
			var failed int
			for line := range bytes.Lines(trace) {
				var event struct {
					Type string
					Data struct {
						ToolCallID string
						ToolName   string
						AgentID    string
						Success    *bool
					}
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				d := event.Data
				if d.AgentID != "" {
					continue
				}
				switch event.Type {
				case "tool.execution_start":
					if _, exists := started[d.ToolCallID]; exists {
						t.Fatal("duplicate tool start")
					}
					started[d.ToolCallID] = d.ToolName
				case "tool.execution_complete":
					label, paired := started[d.ToolCallID]
					if !paired || d.Success == nil {
						t.Fatal("completion lacks a paired start or explicit outcome")
					}
					delete(started, d.ToolCallID)
					if succeeded && label == historyShellTool {
						shellCalls++
					} else if succeeded && !*d.Success {
						// A failed run may end on one failed MCP call; see history_mcp_failure_test.go.
						t.Fatal("failure fit applied outside root shell calls in successful runs")
					}
					if !*d.Success {
						failed++
					}
				}
			}
			if len(started) != 0 {
				t.Fatal("tool start without completion")
			}
			if !succeeded {
				continue
			}
			if failed > 2 {
				t.Fatalf("session had %d shell failures, beyond the fitted cap", failed)
			}
			if failed == 2 {
				repeats++
			}
			if failed > 0 {
				if affected == 0 {
					// Replay an affected run, not just a run with no failures.
					replay, replayEnd, err := renderHistorySession(repository, run, scenario.Seed, true)
					_, clockEnd, clockErr := renderHistorySession(repository, run, scenario.Seed, false)
					if err != nil || clockErr != nil || !bytes.Equal(trace, replay) || !end.Equal(replayEnd) || !end.Equal(clockEnd) {
						t.Fatalf("trace or clock replay diverged: %v, %v", err, clockErr)
					}
				}
				affected++
			}
			failures += failed
			counts = append(counts, failed)
		}
	}
	if len(counts) < 1900 || shellCalls < 20_000 {
		t.Fatalf("insufficient sample: %d successful runs, %d shell calls", len(counts), shellCalls)
	}
	slices.Sort(counts)
	var quantiles [5]int
	for i, p := range [...]int{5, 25, 50, 75, 95} {
		quantiles[i] = counts[(len(counts)*p-1)/100] // Nearest rank for a discrete count.
	}
	affectedRate, errorRate := float64(affected)/float64(len(counts)), float64(failures)/float64(shellCalls)
	t.Logf("runs=%d shell calls=%d affected=%d failures=%d; affected rate=%.4f call failure rate=%.4f; count quantiles=%v", len(counts), shellCalls, affected, failures, affectedRate, errorRate, quantiles)
	if quantiles[2] != 0 || quantiles[4] != 2 {
		t.Errorf("shell failures per session p50/p95 = %d/%d; want 0/2", quantiles[2], quantiles[4])
	}
	// Observed 10/23 affected sessions, 6/23 with two failures, and 16/340
	// failed calls. Check the mass at two rather than a brittle p75: the
	// discrete CDF jumps from one to two very close to the 75th percentile.
	repeatRate := float64(repeats) / float64(len(counts))
	if affectedRate < 0.35 || affectedRate > 0.51 || errorRate < 0.038 || errorRate > 0.057 || repeatRate < 0.20 || repeatRate > 0.32 {
		t.Errorf("rates outside tolerance: affected sessions %.3f, two failures %.3f, failed shell calls %.3f", affectedRate, repeatRate, errorRate)
	}
}
