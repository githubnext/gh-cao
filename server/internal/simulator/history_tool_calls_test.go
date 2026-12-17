package simulator

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestHistoryPairedToolCallDistribution(t *testing.T) {
	scenario := Scenario{Seed: 71, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	var all, light, short, heavy []int
	for repo := range 8 {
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
			var requests, calls, local, mcp, toolMillis int
			var started time.Time
			for line := range bytes.Lines(trace) {
				var event struct {
					Type      string
					Timestamp time.Time
					Data      struct{ ToolCallID, AgentID string }
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				if event.Data.AgentID != "" || event.Data.ToolCallID == historyDelegationCallID {
					continue // The base root workload is calibrated separately from delegation.
				}
				switch event.Type {
				case "tool.execution_start":
					started = event.Timestamp
					if strings.HasPrefix(event.Data.ToolCallID, "synthetic-local-") {
						local++
					}
				case "tool.execution_complete":
					calls++
					toolMillis += int(event.Timestamp.Sub(started).Milliseconds())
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
			if requests >= 5 && requests <= 8 && toolMillis <= 1000 {
				if len(short) == 0 {
					replay, err := historySession(repository, run, scenario.Seed)
					if err != nil || !bytes.Equal(trace, replay) {
						t.Fatalf("short tool loop did not replay for the same seed and run: %v", err)
					}
				}
				short = append(short, calls)
			}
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
	if len(short) < 200 {
		t.Fatalf("insufficient sample of quick 5–8 request tool loops: %d", len(short))
	}
	slices.Sort(short)
	var shortQuantiles [5]int
	for i, p := range [...]int{5, 25, 50, 75, 95} {
		shortQuantiles[i] = short[(len(short)*p-1)/100]
	}
	var distance float64
	for calls := 6; calls <= max(short[len(short)-1], 12); calls++ {
		want := 0.0
		switch {
		case calls >= 12:
			want = 1
		case calls >= 9:
			want = 0.8
		case calls >= 7:
			want = 0.6
		}
		upper, _ := slices.BinarySearch(short, calls+1)
		distance = max(distance, math.Abs(float64(upper)/float64(len(short))-want))
	}
	t.Logf("5–8 requests and at most 1s of root tool time: n=%d, paired root p5/p25/p50/p75/p95=%v, KS=%.3f", len(short), shortQuantiles, distance)
	if distance > 0.15 {
		t.Errorf("short tool count CDF distance %.3f, want at most 0.15", distance)
	}
	for _, q := range []struct{ p, got, want int }{{50, shortQuantiles[2], 7}, {95, shortQuantiles[4], 12}} {
		if q.got*100 < q.want*85 || q.got*100 > q.want*115 {
			t.Errorf("5–8 requests and at most 1s of root tool time: paired root p%d=%d, want %d within 15%%", q.p, q.got, q.want)
		}
	}
	slices.Sort(light)
	slices.Sort(heavy)
	if low, high := light[len(light)/2], heavy[len(heavy)/2]; high < 2*low {
		t.Errorf("paired calls did not track inference workload: light median %d, heavy median %d", low, high)
	}
}
