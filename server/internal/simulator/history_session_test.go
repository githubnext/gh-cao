package simulator

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestHistoryFleetOutcomeMix(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 10, AsOf: "2026-12-01T00:00:00Z"}}
	counts := map[string]int{}
	for repo := range 100 {
		for offset := range 100 {
			run := scenario.HistoricalRun(repo, offset)
			outcome := "unobserved"
			if run.Conclusion != nil {
				outcome = *run.Conclusion
			}
			if counts[outcome] == 0 {
				session, err := historySession(run, scenario.Seed)
				if err != nil {
					t.Fatal(err)
				}
				if run.Conclusion == nil {
					if bytes.Contains(session, []byte("token_usage")) || bytes.Contains(session, []byte("execution.result")) {
						t.Fatal("unobserved run reported usage or an outcome")
					}
				} else if !bytes.Contains(session, []byte(`"outcome":"`+outcome+`"`)) || !bytes.Contains(session, []byte("firewall.token_usage")) {
					t.Fatalf("%s run did not preserve outcome and usage", outcome)
				}
			}
			counts[outcome]++
		}
	}
	for outcome, expected := range map[string]int{"success": 5000, "failure": 1000, "skipped": 2000, "unobserved": 2000} {
		if got := counts[outcome]; got < expected-200 || got > expected+200 {
			t.Fatalf("outcome %s: %d/10000, want within two percentage points of %d/10000", outcome, got, expected)
		}
	}
}

func TestHistorySessionReplayAndTurnShape(t *testing.T) {
	run := HistoricalRun{Attempt: 1, CreatedAt: time.Unix(1_800_000_000, 0).UTC(), Conclusion: new("success")}
	short, long := false, false
	prompts := map[string]bool{}
	for seed := int64(1); seed <= 64; seed++ {
		content, err := historySession(run, seed)
		if err != nil {
			t.Fatal(err)
		}
		replay, err := historySession(run, seed)
		if err != nil || !bytes.Equal(content, replay) {
			t.Fatalf("seed %d did not replay", seed)
		}
		var requests, turns int
		var prompt, reply string
		previous := run.CreatedAt
		pending := map[string]bool{}
		for line := range bytes.Lines(content) {
			var event struct {
				Type      string
				Timestamp time.Time
				Data      struct {
					ToolCallID string
					NumTurns   int
					DurationMs int64
					Content    string
				}
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			if event.Timestamp.Before(previous) {
				t.Fatal("synthetic time went backwards")
			}
			previous = event.Timestamp
			switch event.Type {
			case "prompt.user":
				prompt = event.Data.Content
			case "assistant.message":
				reply = event.Data.Content
			case "firewall.token_usage":
				requests++
			case "tool.execution_start":
				pending[event.Data.ToolCallID] = true
			case "tool.execution_complete":
				if !pending[event.Data.ToolCallID] {
					t.Fatal("tool completion without matching start")
				}
				delete(pending, event.Data.ToolCallID)
			case "session.result":
				turns = event.Data.NumTurns
				if event.Data.DurationMs <= 0 || event.Data.DurationMs != event.Timestamp.Sub(run.CreatedAt).Milliseconds() {
					t.Fatal("session duration disagrees with event clock")
				}
			}
		}
		for _, text := range []string{prompt, reply} {
			if n := len(strings.Fields(text)); n < 6 || n > 20 || !strings.HasSuffix(text, ".") {
				t.Fatalf("seed %d: invalid synthetic text %q", seed, text)
			}
		}
		prompts[prompt] = true
		if len(pending) != 0 || requests != turns || turns < 2 || turns > 32 {
			t.Fatalf("seed %d: turns=%d requests=%d pending=%v", seed, turns, requests, pending)
		}
		short = short || turns <= 5
		long = long || turns >= 16
	}
	if len(prompts) < 2 {
		t.Fatal("prompt text did not vary by seed")
	}
	if !short || !long {
		t.Fatal("varying scenario seeds did not exercise both short and long sessions")
	}
}

func BenchmarkHistoryUsageFiles(b *testing.B) {
	run := HistoricalRun{Attempt: 1, CreatedAt: time.Unix(1_800_000_000, 0).UTC(), Conclusion: new("success")}
	b.ReportAllocs()
	for b.Loop() {
		run.ID++
		if _, err := historyUsageFiles("simulator/repo-00001", run, 1); err != nil {
			b.Fatal(err)
		}
	}
}
