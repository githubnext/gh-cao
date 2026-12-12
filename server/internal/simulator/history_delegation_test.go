package simulator

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
	"time"
)

func TestHistoryDelegatedToolDistribution(t *testing.T) {
	s := Scenario{Seed: 42, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-10T00:00:00Z"}}
	type cohort struct {
		root, all, child []int
		delegated        int
	}
	var byWorkload [3]cohort
	var overall cohort
	var requestCounts []int
	var replayed bool
	for repo := range 8 {
		for offset := range 1000 {
			run := s.HistoricalRun(repo, offset)
			if run.Conclusion == nil {
				continue
			}
			repository := repositoryName(repo)
			trace, end, err := renderHistorySession(repository, run, s.Seed, true)
			if err != nil {
				t.Fatal(err)
			}
			requests, root, child := historyTraceDelegatedTools(t, trace)
			if *run.Conclusion != "success" {
				if child != 0 {
					t.Fatal("delegation fit applied outside successful sessions")
				}
				continue
			}
			if child > 0 && !replayed {
				replay, replayEnd, err := renderHistorySession(repository, run, s.Seed, true)
				_, clockEnd, clockErr := renderHistorySession(repository, run, s.Seed, false)
				if err != nil || clockErr != nil || !bytes.Equal(trace, replay) || !end.Equal(replayEnd) || !end.Equal(clockEnd) {
					t.Fatalf("delegated session or clock did not replay: %v, %v", err, clockErr)
				}
				replayed = true
			}
			requestCounts = append(requestCounts, requests)
			band := 1
			if requests <= 10 {
				band = 0
			} else if requests >= 20 {
				band = 2
			}
			for _, c := range []*cohort{&byWorkload[band], &overall} {
				c.root = append(c.root, root)
				c.all = append(c.all, root+child)
				if child > 0 {
					c.delegated++
					c.child = append(c.child, child)
				}
			}
		}
	}
	quantiles := func(sample []int) (out [5]int) {
		if len(sample) != 0 {
			slices.Sort(sample)
			for i, p := range [...]int{5, 25, 50, 75, 95} {
				out[i] = sample[(len(sample)*p-1)/100]
			}
		}
		return out
	}
	for i, c := range append(byWorkload[:], overall) {
		t.Logf("cohort %d: n=%d delegated=%d; p5/p25/p50/p75/p95 root=%v all=%v positive child=%v", i, len(c.all), c.delegated, quantiles(c.root), quantiles(c.all), quantiles(c.child))
	}
	t.Logf("proxy requests p5/p25/p50/p75/p95: %v", quantiles(requestCounts))
	if !replayed || len(overall.all) < 4000 {
		t.Fatal("insufficient sample or no delegated trace to replay")
	}
	// Compare both the fleet marginal and the child component conditional on
	// requests, so calibrating only total counts cannot hide a scope mismatch.
	all := quantiles(overall.all)
	for _, q := range []struct{ p, got, want int }{{50, all[2], 31}, {95, all[4], 61}} {
		if q.got*100 < q.want*85 || q.got*100 > q.want*115 {
			t.Errorf("all-agent p%d=%d, want %d within 15%%", q.p, q.got, q.want)
		}
	}
	for i, want := range [...]struct {
		rate     float64
		p50, p95 int
	}{{0, 0, 0}, {0.357, 2, 6}, {0.917, 9, 14}} {
		c := byWorkload[i]
		if len(c.all) < 200 {
			t.Fatalf("cohort %d: only %d runs", i, len(c.all))
		}
		if got := float64(c.delegated) / float64(len(c.all)); got < want.rate-0.03 || got > want.rate+0.03 {
			t.Errorf("cohort %d: delegation share %.3f, want %.3f within 3 percentage points", i, got, want.rate)
		}
		qs := quantiles(c.child)
		if qs[2] != want.p50 || qs[4] != want.p95 {
			t.Errorf("cohort %d: child count p50/p95 %d/%d, want %d/%d", i, qs[2], qs[4], want.p50, want.p95)
		}
	}
}

func historyTraceDelegatedTools(t *testing.T, trace []byte) (requests, root, child int) {
	t.Helper()
	type key struct{ agent, call string }
	pending := map[key]time.Time{}
	var parent, agent string
	var opened, result, done bool
	var previous time.Time
	for line := range bytes.Lines(trace) {
		var e struct {
			Type      string
			Timestamp time.Time
			Data      struct {
				AgentID, ToolCallID, ParentToolCallID, ToolName string
				DurationMs                                      int64
			}
		}
		if err := json.Unmarshal(line, &e); err != nil {
			t.Fatal(err)
		}
		if e.Timestamp.Before(previous) {
			t.Fatal("delegated session timestamps went backwards")
		}
		previous = e.Timestamp
		d := e.Data
		id := key{d.AgentID, d.ToolCallID}
		switch e.Type {
		case "firewall.token_usage":
			requests++
		case "tool.execution_start":
			if d.ToolCallID == "" || !pending[id].IsZero() {
				t.Fatal("unidentified or duplicate tool start")
			}
			pending[id] = e.Timestamp
			if d.ToolName == historyDelegationTool {
				if parent != "" || d.AgentID != "" {
					t.Fatal("extra or non-root delegation task")
				}
				parent = d.ToolCallID
			}
			if d.AgentID != "" && (!opened || done) {
				t.Fatal("child tool outside delegation")
			}
		case "tool.execution_complete":
			start := pending[id]
			if start.IsZero() {
				t.Fatal("completion without a start")
			}
			delete(pending, id)
			if d.AgentID == "" {
				root++
				if parent != "" && d.ToolCallID == parent && (!done || d.DurationMs <= 0 || e.Timestamp.Sub(start).Milliseconds() != d.DurationMs) {
					t.Fatal("parent task completed before its child or has an invalid interval")
				}
			} else {
				if !opened || done || (agent != "" && agent != d.AgentID) || d.DurationMs <= 0 || e.Timestamp.Sub(start).Milliseconds() != d.DurationMs {
					t.Fatal("unmatched or invalid child interval")
				}
				agent = d.AgentID
				child++
			}
		case "subagent.started":
			if parent == "" || d.ToolCallID != parent || opened || pending[key{"", parent}].IsZero() {
				t.Fatal("delegation without a root task start")
			}
			opened = true
		case "session.result":
			if d.AgentID != "" {
				if !opened || result || done || agent != d.AgentID || parent != d.ParentToolCallID {
					t.Fatal("child result did not link the child tools to their root task")
				}
				result = true
			}
		case "subagent.completed":
			if !opened || !result || done || d.ToolCallID != parent || child == 0 {
				t.Fatal("unmatched child completion")
			}
			done = true
		}
	}
	if len(pending) != 0 || (parent != "" && !done) {
		t.Fatal("unfinished tool or delegation")
	}
	return
}
