package simulator

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
)

func TestHistoryBlockedEgressPlanDeterministicAndIndependent(t *testing.T) {
	run := HistoricalRun{ID: 424242}
	first := historyPlanBlockedEgress(run, 17, 30, 12, true)
	second := historyPlanBlockedEgress(run, 17, 30, 12, true)
	if !slices.Equal(first.at, second.at) || len(first.at) == 0 {
		t.Fatalf("plans differ or are empty for a fixed seed: %v %v", first.at, second.at)
	}
	other := historyPlanBlockedEgress(run, 18, 30, 12, true)
	if slices.Equal(first.at, other.at) && historyBlockedEgressHost(run, 17, 0) == historyBlockedEgressHost(run, 18, 0) {
		t.Fatal("a different seed reproduced the same plan and host")
	}
	if clockOnly := historyPlanBlockedEgress(run, 17, 30, 12, false); len(clockOnly.at) != 0 {
		t.Fatalf("clock-only replay planned %v", clockOnly.at)
	}
	if none := historyPlanBlockedEgress(run, 17, 30, 0, true); len(none.at) != 0 {
		t.Fatalf("a session without GitHub tool calls planned %v", none.at)
	}
	if !slices.IsSorted(first.at) || first.at[0] < 1 || first.at[len(first.at)-1] > 12 {
		t.Fatalf("denials %v are not ordered tool calls in 1..12", first.at)
	}
}

// The fit comes from 29 sessions with 6 sessions having denials, 1 to 5 each.
func TestHistoryBlockedEgressPlanMatchesFittedDistribution(t *testing.T) {
	const samples = 20000
	withDenials := func(requests int) float64 {
		n := 0
		for id := range samples {
			if len(historyPlanBlockedEgress(HistoricalRun{ID: int64(id + 1)}, 17, requests, 20, true).at) > 0 {
				n++
			}
		}
		return float64(n) / samples
	}
	if share := withDenials(15); share > 0.02 {
		t.Fatalf("sessions with 15 requests have denials %.3f of the time, want near zero", share)
	}
	if share := withDenials(19); share > 0.08 {
		t.Fatalf("sessions with 19 requests have denials %.3f of the time, want at most 0.08", share)
	}
	if share := withDenials(22); share < 0.85 || share > 0.97 {
		t.Fatalf("sessions with 22 requests have denials %.3f of the time, want 0.91", share)
	}
	var counts []int
	var positions []int
	for id := range samples {
		plan := historyPlanBlockedEgress(HistoricalRun{ID: int64(id + 1)}, 17, 30, 1000, true)
		if len(plan.at) > 0 {
			counts = append(counts, len(plan.at))
			positions = append(positions, plan.at...)
		}
	}
	total := 0
	for _, count := range counts {
		total += count
	}
	if mean := float64(total) / float64(len(counts)); mean < 2.83*0.85 || mean > 2.83*1.15 {
		t.Fatalf("mean denials per affected session %.2f, want 2.83 within 15%%", mean)
	}
	slices.Sort(counts)
	if p50, p95 := counts[len(counts)/2], counts[len(counts)*95/100]; p50 < 2 || p50 > 3 || p95 < 4 || p95 > 6 {
		t.Fatalf("denials per affected session p50/p95 %d/%d, want about 2.5/5", p50, p95)
	}
	slices.Sort(positions)
	p5, p50, p95 := positions[len(positions)*5/100], positions[len(positions)/2], positions[len(positions)*95/100]
	if p5 < 230 || p5 > 330 || p50 < 380*85/100 || p50 > 380*115/100 || p95 < 720*85/100 || p95 > 720 {
		t.Fatalf("denial positions p5/p50/p95 %d/%d/%d of 1000 calls, want about 280/380/720", p5, p50, p95)
	}
}

func TestHistorySessionBlockedEgressFollowsAgentWork(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 30, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	var short, shortDenied, long, longDenied int
	for offset := range 1500 {
		run := scenario.HistoricalRun(0, offset)
		if run.Conclusion == nil {
			continue
		}
		session, err := historySession("simulator/repo-00001", run, scenario.Seed)
		if err != nil {
			t.Fatal(err)
		}
		requests, denied := 0, 0
		for line := range bytes.Lines(session) {
			var event struct {
				Type string
				Data struct{ Status json.RawMessage }
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			switch {
			case event.Type == "firewall.token_usage":
				requests++
			case event.Type == "firewall.http_access" && string(event.Data.Status) == "403":
				denied++
			}
		}
		if requests >= 22 {
			long++
			if denied > 0 {
				longDenied++
			}
		} else {
			short++
			if denied > 0 {
				shortDenied++
			}
		}
	}
	if long < 100 || short < 500 {
		t.Fatalf("sample has %d long and %d short sessions", long, short)
	}
	if share := float64(longDenied) / float64(long); share < 0.9 {
		t.Fatalf("sessions with 22 or more requests had denials %.2f of the time, want about 1", share)
	}
	if share := float64(shortDenied) / float64(short); share > 0.06 {
		t.Fatalf("shorter sessions had denials %.3f of the time, want near zero", share)
	}
}
