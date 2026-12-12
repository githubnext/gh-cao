package simulator

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestHistoryPairedToolCallDistribution(t *testing.T) {
	scenario := Scenario{Seed: 71, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	var all, light, heavy []int
	for repo := range 4 {
		for offset := range 1000 {
			run := scenario.HistoricalRun(repo, offset)
			repository := repositoryName(repo)
			trace, err := historySession(repository, run, scenario.Seed)
			if err != nil {
				t.Fatal(err)
			}
			if run.Conclusion == nil || *run.Conclusion != "success" {
				if bytes.Contains(trace, []byte(`"toolCallId":"synthetic-local-`)) {
					t.Fatal("applied the successful-attempt calibration to a run without a successful conclusion")
				}
				continue
			}
			if len(all) == 0 {
				replay, err := historySession(repository, run, scenario.Seed)
				if err != nil || !bytes.Equal(trace, replay) {
					t.Fatalf("tool calls did not replay for the same seed and run: %v", err)
				}
			}
			var requests, calls, local, mcp int
			for line := range bytes.Lines(trace) {
				var event struct {
					Type string
					Data struct{ ToolCallID, AgentID string }
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				if event.Data.AgentID != "" || event.Data.ToolCallID == historyDelegationCallID {
					continue // The base root workload is calibrated separately from delegation.
				}
				switch event.Type {
				case "tool.execution_start":
					if strings.HasPrefix(event.Data.ToolCallID, "synthetic-local-") {
						local++
					}
				case "tool.execution_complete":
					calls++
				case "mcp.tool_call":
					mcp++
				case "firewall.token_usage":
					requests++
				}
			}
			if calls < 7 || calls > 52 || mcp == 0 || calls != local+mcp {
				t.Fatalf("invalid counts: %d paired tools, %d local, %d MCP", calls, local, mcp)
			}
			all = append(all, calls)
			switch {
			case requests <= 10:
				light = append(light, calls)
			case requests >= 20:
				heavy = append(heavy, calls)
			}
		}
	}
	if len(all) < 1900 || len(light) < 600 || len(heavy) < 300 {
		t.Fatalf("insufficient sample: all=%d light=%d heavy=%d", len(all), len(light), len(heavy))
	}
	slices.Sort(all)
	for _, target := range []struct {
		percentile int
		want       float64
	}{{5, 8.2}, {25, 15}, {50, 24}, {75, 33}, {95, 40.8}} {
		got := all[(len(all)-1)*target.percentile/100]
		if float64(got) < target.want*0.85 || float64(got) > target.want*1.15 {
			t.Errorf("paired calls p%d = %d; want %.1f within 15%%", target.percentile, got, target.want)
		}
	}
	slices.Sort(light)
	slices.Sort(heavy)
	if low, high := light[len(light)/2], heavy[len(heavy)/2]; high < 2*low {
		t.Errorf("paired calls did not track inference workload: light median %d, heavy median %d", low, high)
	}
}
