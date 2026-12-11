package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestHistoryFileReadLabelsInSession(t *testing.T) {
	scenario := Scenario{Seed: 42, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-10T00:00:00Z"}}
	var counts, opportunities []int
	replayed := false
	for repo := range 8 {
		for offset := range 1000 {
			run := scenario.HistoricalRun(repo, offset)
			trace, err := historySession(repositoryName(repo), run, scenario.Seed)
			if err != nil {
				t.Fatal(err)
			}
			if run.Conclusion == nil || *run.Conclusion != "success" {
				if bytes.Contains(trace, []byte(`"toolName":"view"`)) {
					t.Fatal("file-read calibration applied outside successful sessions")
				}
				continue
			}
			var reads, slots int
			pending := map[string]bool{}
			for line := range bytes.Lines(trace) {
				var event struct {
					Type string
					Data struct {
						ToolCallID string
						ToolName   string
						Success    bool
						DurationMs int
					}
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				data := event.Data
				switch event.Type {
				case "tool.execution_start":
					if data.ToolName == "view" {
						if !strings.HasPrefix(data.ToolCallID, "synthetic-local-") || pending[data.ToolCallID] {
							t.Fatalf("file read must label an existing unique local call: %+v", data)
						}
						pending[data.ToolCallID] = true
						reads++
					}
					if data.ToolName == "view" || data.ToolName == "local_tool" {
						slots++
					}
				case "tool.execution_complete":
					if pending[data.ToolCallID] {
						if !data.Success || data.DurationMs <= 0 {
							t.Fatalf("relabelled local call lost its completion metadata: %+v", data)
						}
						delete(pending, data.ToolCallID)
					}
				case "mcp.tool_call":
					if data.ToolName == "view" || strings.HasPrefix(data.ToolCallID, "synthetic-local-") {
						t.Fatal("local file read incorrectly became an MCP call")
					}
				}
			}
			if len(pending) > 0 {
				t.Fatal("unpaired file-read tools")
			}
			if reads > 0 && !replayed {
				replay, err := historySession(repositoryName(repo), run, scenario.Seed)
				if err != nil || !bytes.Equal(trace, replay) {
					t.Fatalf("file-read positions did not replay: %v", err)
				}
				replayed = true
			}
			counts = append(counts, reads)
			opportunities = append(opportunities, slots)
		}
	}
	if len(counts) < 4000 {
		t.Fatalf("insufficient successful traces: %d", len(counts))
	}
	quantiles := func(sample []int) (out [5]int) {
		slices.Sort(sample)
		for i, p := range [...]int{5, 25, 50, 75, 95} {
			out[i] = sample[(len(sample)*p+99)/100-1]
		}
		return out
	}
	got := quantiles(counts)
	t.Logf("n=%d; p5/p25/p50/p75/p95: file reads=%v, non-shell local slots=%v", len(counts), got, quantiles(opportunities))
	// Expected quantiles of the fitted conditional distribution marginalized
	// over this scenario's existing non-shell local slot counts. These are
	// not the unadjusted quantiles of the mined workloads.
	for _, q := range []struct{ p, got, want int }{{50, got[2], 2}, {95, got[4], 13}} {
		if math.Abs(float64(q.got-q.want)) > 0.15*float64(q.want) {
			t.Errorf("file reads p%d=%d, want %d within 15%%", q.p, q.got, q.want)
		}
	}
}
