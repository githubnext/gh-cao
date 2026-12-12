package simulator

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestHistoryExclusiveToolTimeDistribution(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	var all, light, heavy []int
	var extended int
	for repo := range 4 {
		for offset := range 1000 {
			run := scenario.HistoricalRun(repo, offset)
			if run.Conclusion == nil || *run.Conclusion != "success" {
				continue
			}
			repository := repositoryName(repo)
			trace, err := historySession(repository, run, scenario.Seed)
			if err != nil {
				t.Fatal(err)
			}
			if len(all) == 0 {
				replay, err := historySession(repository, run, scenario.Seed)
				if err != nil || !bytes.Equal(trace, replay) {
					t.Fatalf("tool trace did not replay: %v", err)
				}
			}
			tool, proxy, end := historyTraceToolTime(t, trace)
			if len(all) == 0 {
				_, replayEnd, err := renderHistorySession(repository, run, scenario.Seed, false)
				if err != nil || !replayEnd.Equal(end) {
					t.Fatalf("clock-only replay = %s, %v; want %s", replayEnd, err, end)
				}
			}
			all = append(all, tool)
			if tool >= 10_000 {
				extended++
				if tool < 23_000 {
					t.Fatalf("tool time %d ms falls in the gap between modes", tool)
				}
			}
			switch {
			case proxy <= 76_100:
				light = append(light, tool)
			case proxy >= 203_400:
				heavy = append(heavy, tool)
			}
		}
	}
	if len(all) < 1900 || len(light) < 400 || len(heavy) < 400 {
		t.Fatalf("too few traces: all=%d light=%d heavy=%d", len(all), len(light), len(heavy))
	}
	slices.Sort(all)
	// Successful sessions, Dec 8–9 UTC. Check both modes, not just the tail.
	for _, target := range []struct{ percentile, want int }{{5, 776}, {25, 1220}, {50, 2290}, {75, 63_900}, {95, 186_700}} {
		got := all[(len(all)-1)*target.percentile/100]
		if got*100 < target.want*85 || got*100 > target.want*115 {
			t.Errorf("exclusive tool time p%d = %d ms; want %d ms within 15%%", target.percentile, got, target.want)
		}
	}
	if share := float64(extended) / float64(len(all)); share < 0.365 || share > 0.425 {
		t.Errorf("extended tool-time share %.3f, want about 0.395", share)
	}
	slices.Sort(light)
	slices.Sort(heavy)
	if low, high := light[len(light)/2], heavy[len(heavy)/2]; high < 2*low {
		t.Errorf("tool time did not track proxy workload: light median %d ms, heavy median %d ms", low, high)
	}
}

func historyTraceToolTime(t *testing.T, trace []byte) (tool, proxy int, end time.Time) {
	t.Helper()
	var previousEnd, toolStart time.Time
	var toolID, mcpID string
	var httpDuration, mcpDuration int
	for line := range bytes.Lines(trace) {
		var event struct {
			Type      string
			Timestamp time.Time
			Data      struct {
				ToolCallID string
				AgentID    string
				DurationMs int
				Method     string
			}
		}
		if err := json.Unmarshal(line, &event); err != nil {
			t.Fatal(err)
		}
		if event.Data.AgentID != "" {
			continue // A child interval is already covered by its root task.
		}
		switch event.Type {
		case "session.start":
			previousEnd = event.Timestamp
		case "firewall.token_usage":
			start := event.Timestamp.Add(-time.Duration(event.Data.DurationMs) * time.Millisecond)
			if toolID != "" || start.Before(previousEnd) {
				t.Fatal("proxy request overlaps a tool or another proxy request")
			}
			proxy += event.Data.DurationMs
			previousEnd = event.Timestamp
		case "tool.execution_start":
			if toolID != "" || event.Data.ToolCallID == "" || event.Timestamp.Before(previousEnd) {
				t.Fatal("overlapping or unidentified tool start")
			}
			toolID, toolStart = event.Data.ToolCallID, event.Timestamp
			mcpID, httpDuration, mcpDuration = "", 0, 0
		case "firewall.http_access":
			if event.Data.Method == "GET" {
				httpDuration = event.Data.DurationMs
			}
		case "mcp.tool_call":
			mcpID, mcpDuration = event.Data.ToolCallID, event.Data.DurationMs
		case "tool.execution_complete":
			duration := int(event.Timestamp.Sub(toolStart).Milliseconds())
			if toolID == "" || toolID != event.Data.ToolCallID || duration <= 0 {
				t.Fatal("unpaired or non-positive tool interval")
			}
			if strings.HasPrefix(toolID, "synthetic-local-") || toolID == historyDelegationCallID {
				if mcpID != "" || httpDuration != 0 || duration != event.Data.DurationMs {
					t.Fatal("local tool reports remote activity or disagrees with its interval")
				}
			} else if toolID != mcpID || duration != mcpDuration || duration != httpDuration {
				t.Fatalf("tool interval disagrees with its observations: interval %d ms, MCP %d ms, HTTP %d ms", duration, mcpDuration, httpDuration)
			}
			tool += duration
			toolID, previousEnd = "", event.Timestamp
		case "session.result":
			end = event.Timestamp
		}
	}
	if toolID != "" || end.IsZero() || end.Before(previousEnd) {
		t.Fatal("tool or request time extends beyond the session")
	}
	return tool, proxy, end
}
