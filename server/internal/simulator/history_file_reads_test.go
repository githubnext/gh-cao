package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestHistoryFileReadLabelsInSession(t *testing.T) {
	scenario := Scenario{Seed: 42, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-10T00:00:00Z"}}
	var all, small []historyFileReadSample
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
						AgentID    string
						Success    bool
						DurationMs int
					}
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				data := event.Data
				if data.AgentID != "" {
					continue
				}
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
			sample := historyFileReadSample{reads: reads, slots: slots}
			all = append(all, sample)
			if slots > 0 && slots <= 10 {
				small = append(small, sample)
			}
		}
	}
	if !replayed || len(all) < 4000 || len(small) < 2000 {
		t.Fatalf("insufficient successful traces: %d overall, %d small, replayed=%t", len(all), len(small), replayed)
	}
	t.Run("all", func(t *testing.T) { assertHistoryFileReadFit(t, all) })
	t.Run("one_to_ten_slots", func(t *testing.T) { assertHistoryFileReadFit(t, small) })
}

type historyFileReadSample struct{ reads, slots int }

func assertHistoryFileReadFit(t *testing.T, samples []historyFileReadSample) {
	t.Helper()
	var maxSlots int
	for _, sample := range samples {
		maxSlots = max(maxSlots, sample.slots)
	}
	// Compare the emitted count distribution to the fitted model at the same
	// slot exposures. A change in slot capacity can shift raw quantiles.
	observed, expected := make([]float64, maxSlots+1), make([]float64, maxSlots+1)
	slotCounts := make([]int, maxSlots+1)
	for _, sample := range samples {
		observed[sample.reads]++
		slotCounts[sample.slots]++
	}
	for slots, count := range slotCounts {
		if count == 0 {
			continue
		}
		for reads, mass := range historyFileReadMass(slots) {
			expected[reads] += float64(count) * mass
		}
	}
	quantile := func(masses []float64, p int) int {
		var cumulative float64
		for reads, mass := range masses {
			cumulative += mass
			if cumulative >= float64(p*len(samples))/100 {
				return reads
			}
		}
		t.Fatalf("missing p%d in file-read distribution", p)
		return 0
	}
	for _, p := range []int{50, 95} {
		got, want := quantile(observed, p), quantile(expected, p)
		t.Logf("n=%d; file reads p%d=%d, exposure-matched fit=%d", len(samples), p, got, want)
		if math.Abs(float64(got-want)) > 0.15*float64(want) {
			t.Errorf("file reads p%d=%d, want %d within 15%%", p, got, want)
		}
	}
	if delta := math.Abs(observed[0]-expected[0]) / float64(len(samples)); delta > 0.025 {
		t.Errorf("zero-read share differs from the fit by %.3f, want at most .025", delta)
	}
}

// Enumerate the fitted count PMF instead of taking draws from the labeler
// under test. Each step spreads probability over one more read or non-read.
func historyFileReadMass(slots int) []float64 {
	alpha, beta := 1.79, 1.36
	if slots <= 10 {
		alpha, beta = 0.77, 2.07
	}
	mass := make([]float64, slots+1)
	mass[0] = 1
	for seen := range slots {
		for reads := seen; reads >= 0; reads-- {
			p := (alpha + float64(reads)) / (alpha + beta + float64(seen))
			mass[reads+1] += mass[reads] * p
			mass[reads] *= 1 - p
		}
	}
	return mass
}
