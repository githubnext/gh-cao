package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"testing"
)

func TestHistoryShellToolDistribution(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-10T00:00:00Z"}}
	var counts []int
	var sumX, sumY, sumXY, sumXX, sumYY float64
	for repo := range 4 {
		for offset := range 1000 {
			run := scenario.HistoricalRun(repo, offset)
			trace, end, err := renderHistorySession(repositoryName(repo), run, scenario.Seed, true)
			if err != nil {
				t.Fatal(err)
			}
			if run.Conclusion == nil || *run.Conclusion != "success" {
				if bytes.Contains(trace, []byte(`"toolName":"bash"`)) {
					t.Fatal("applied the successful-run fit to a different conclusion")
				}
				continue
			}
			if len(counts) == 0 {
				replay, replayEnd, err := renderHistorySession(repositoryName(repo), run, scenario.Seed, true)
				_, clockEnd, clockErr := renderHistorySession(repositoryName(repo), run, scenario.Seed, false)
				if err != nil || clockErr != nil || !bytes.Equal(trace, replay) || !end.Equal(replayEnd) || !end.Equal(clockEnd) {
					t.Fatalf("trace or clock replay diverged: %v, %v", err, clockErr)
				}
			}
			var total, shell int
			for line := range bytes.Lines(trace) {
				var event struct {
					Type string
					Data struct{ ToolName, AgentID string }
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				if event.Type == "tool.execution_start" && event.Data.AgentID == "" {
					total++
					if event.Data.ToolName == "bash" {
						shell++
					}
				}
			}
			counts = append(counts, shell)
			x, y := float64(total), float64(shell)
			sumX, sumY, sumXY, sumXX, sumYY = sumX+x, sumY+y, sumXY+x*y, sumXX+x*x, sumYY+y*y
		}
	}
	if len(counts) < 1900 {
		t.Fatalf("only %d synthetic successful runs", len(counts))
	}
	slices.Sort(counts)
	var quantiles [5]int
	for i, p := range [...]int{5, 25, 50, 75, 95} {
		quantiles[i] = counts[(len(counts)-1)*p/100]
	}
	n := float64(len(counts))
	r := (n*sumXY - sumX*sumY) / math.Sqrt((n*sumXX-sumX*sumX)*(n*sumYY-sumY*sumY))
	t.Logf("n=%d; shell call p5/p25/p50/p75/p95: %v; shell vs total tool calls Pearson r=%.3f", len(counts), quantiles, r)
	// Observed paired root shell calls (25 successful Copilot attempts). The
	// shell count should scale with workload, not replace total tool volume.
	for _, target := range []struct {
		p    int
		got  int
		want float64
	}{{50, quantiles[2], 14}, {95, quantiles[4], 25.4}} {
		if math.Abs(float64(target.got)-target.want) > target.want*0.15 {
			t.Errorf("shell calls p%d = %d, want %.1f within 15%%", target.p, target.got, target.want)
		}
	}
	if !(r >= 0.55 && r <= 0.90) {
		t.Errorf("shell vs total tool calls r=%.3f; want near the observed 0.70", r)
	}
}
