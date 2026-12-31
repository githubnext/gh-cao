package simulator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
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
				session, err := historySession(repositoryName(repo), run, scenario.Seed)
				if err != nil {
					t.Fatal(err)
				}
				switch {
				case run.Conclusion == nil:
					if bytes.Contains(session, []byte("token_usage")) || bytes.Contains(session, []byte("execution.result")) {
						t.Fatal("unobserved run reported usage or an outcome")
					}
				case !bytes.Contains(session, []byte(`"outcome":"`+outcome+`"`)) || !bytes.Contains(session, []byte("firewall.token_usage")):
					t.Fatalf("%s run did not preserve outcome and usage", outcome)
				case !bytes.Contains(session, []byte(`"type":"workflow.job_result"`)) || !bytes.Contains(session, []byte(`"jobId":"agent","result":"`+outcome+`"`)):
					t.Fatalf("%s run did not record its agent job result", outcome)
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
	short, long, distinctRequests := false, false, false
	prompts := map[string]bool{}
	for seed := int64(1); seed <= 64; seed++ {
		content, err := historySession("simulator/repo-00001", run, seed)
		if err != nil {
			t.Fatal(err)
		}
		replay, err := historySession("simulator/repo-00001", run, seed)
		if err != nil || !bytes.Equal(content, replay) {
			t.Fatalf("seed %d did not replay", seed)
		}
		var requests, turns int
		var prompt, reply string
		var sessionStart time.Time
		previous := run.CreatedAt
		pending := map[string]bool{}
		for line := range bytes.Lines(content) {
			var event struct {
				Type      string
				Timestamp time.Time
				Data      struct {
					ToolCallID string
					AgentID    string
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
			case "session.start":
				sessionStart = event.Timestamp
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
				if event.Data.AgentID != "" {
					continue
				}
				turns = event.Data.NumTurns
				if event.Data.DurationMs <= 0 || event.Data.DurationMs != event.Timestamp.Sub(sessionStart).Milliseconds() {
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
		if len(pending) != 0 || requests < 1 || requests > historyMaxRequests || turns < 1 || turns > requests {
			t.Fatalf("seed %d: turns=%d requests=%d pending=%v", seed, turns, requests, pending)
		}
		distinctRequests = distinctRequests || requests != turns
		short = short || turns <= 5
		long = long || turns >= 16
	}
	if len(prompts) < 2 {
		t.Fatal("prompt text did not vary by seed")
	}
	if !short || !long || !distinctRequests {
		t.Fatal("varying seeds did not exercise short sessions, long sessions and distinct request counts")
	}
}

func TestHistoryTurnAndProxyRequestCountDistributions(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	var counts, turnCounts []int
	var equal, distinct int
	for repo := range 8 {
		for offset := range 1000 {
			run := scenario.HistoricalRun(repo, offset)
			// These targets summarize successful attempts; failed attempts
			// have their own narrower request fit (history_failed_requests.go).
			if run.Conclusion == nil || *run.Conclusion != "success" {
				continue
			}
			content, err := historySession(repositoryName(repo), run, scenario.Seed)
			if err != nil {
				t.Fatal(err)
			}
			requestIDs := map[string]bool{}
			var turns int
			for line := range bytes.Lines(content) {
				var event struct {
					Type string
					Data struct {
						RequestID string
						NumTurns  int
					}
				}
				if err := json.Unmarshal(line, &event); err != nil {
					t.Fatal(err)
				}
				switch event.Type {
				case "firewall.token_usage":
					if event.Data.RequestID == "" || requestIDs[event.Data.RequestID] {
						t.Fatalf("run %d has a missing or duplicate request ID", run.ID)
					}
					requestIDs[event.Data.RequestID] = true
				case "session.result":
					turns = event.Data.NumTurns
				}
			}
			requests := len(requestIDs)
			if turns < 1 || turns > requests {
				t.Fatalf("turn count %d outside [1, %d] for run %d", turns, requests, run.ID)
			}
			counts = append(counts, requests)
			turnCounts = append(turnCounts, turns)
			if turns == requests {
				equal++
			} else {
				distinct++
			}
		}
	}
	if len(counts) < 3000 {
		t.Fatalf("insufficient sampled traces: %d", len(counts))
	}
	if equal == 0 || distinct == 0 {
		t.Fatal("expected both equal and distinct turn/request counts")
	}
	checkQuantiles := func(label string, sample []int, targets map[int]int) {
		t.Helper()
		slices.Sort(sample)
		for percentile, want := range targets {
			if got := sample[(len(sample)-1)*percentile/100]; got*100 < want*85 || got*100 > want*115 {
				t.Errorf("%s p%d=%d, want %d within 15%%", label, percentile, got, want)
			}
		}
	}
	checkQuantiles("proxy requests", counts, map[int]int{5: 5, 25: 9, 50: 13, 75: 18, 95: 32})
	// Pooled aggregate turn counts, Dec 7–8 UTC. Do not recalibrate the
	// underlying request-count workload to chase the lowest turn counts.
	checkQuantiles("assistant turns", turnCounts, map[int]int{25: 7, 50: 12, 75: 17, 95: 29})
}

func TestHistoryTurnCountConditionalOnProxyRequests(t *testing.T) {
	const samples = 5000
	for _, tc := range []struct {
		requests            int
		equalPercent        float64
		p50Min, p50Max, p95 int
	}{
		{12, 82, 0, 0, 2},
		{20, 46, 2, 2, 5},
		{30, 0, 4, 5, 11},
	} {
		var equal int
		extras := make([]int, 0, samples)
		for id := int64(1); id <= samples; id++ {
			extra := tc.requests - historyTurnCount(HistoricalRun{ID: id}, 17, tc.requests)
			if extra == 0 {
				equal++
			}
			extras = append(extras, extra)
		}
		slices.Sort(extras)
		if pct := float64(equal) * 100 / samples; pct < tc.equalPercent-3 || pct > tc.equalPercent+3 {
			t.Errorf("%d requests: equal count rate %.1f%%, want %.1f%% within 3 percentage points", tc.requests, pct, tc.equalPercent)
		}
		if p50, p95 := extras[(samples-1)*50/100], extras[(samples-1)*95/100]; p50 < tc.p50Min || p50 > tc.p50Max || p95 != tc.p95 {
			t.Errorf("%d requests: extra request p50/p95 = %d/%d, want [%d, %d]/%d", tc.requests, p50, p95, tc.p50Min, tc.p50Max, tc.p95)
		}
	}
}

func TestHistoryRequestOutputAndLatencyDistributions(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 100, AsOf: "2026-12-01T00:00:00Z"}}
	type request struct{ output, latency int }
	var requests []request
	for offset := range 1000 {
		run := scenario.HistoricalRun(0, offset)
		content, err := historySession(repositoryName(0), run, scenario.Seed)
		if err != nil {
			t.Fatal(err)
		}
		if offset == 0 {
			replay, err := historySession(repositoryName(0), run, scenario.Seed)
			if err != nil || !bytes.Equal(content, replay) {
				t.Fatalf("request output did not replay for the same seed and run: %v", err)
			}
		}
		legacyOutput := run.Conclusion == nil || *run.Conclusion != "success" || !historyRoute(run, scenario.Seed).routed
		previous := run.CreatedAt
		for line := range bytes.Lines(content) {
			var event struct {
				Type      string
				Timestamp time.Time
				Data      struct {
					Stage      string
					DurationMs int
					Usage      struct{ OutputTokens int }
				}
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			if event.Type == "firewall.model_routing" && event.Data.Stage == "request" {
				continue // routing annotation shares the request timestamp
			}
			if event.Type == "github_api.rate_limit" {
				continue // workflow accounting is on the run clock, not the request clock
			}
			if event.Type == "firewall.token_usage" {
				if elapsed := event.Timestamp.Sub(previous).Milliseconds(); elapsed != int64(event.Data.DurationMs) {
					t.Fatalf("request took %d ms on event clock, reported %d ms", elapsed, event.Data.DurationMs)
				}
				output := event.Data.Usage.OutputTokens
				if output <= 0 || (legacyOutput && (output < 70 || output > 17769)) {
					t.Fatalf("unexpected output token count %d (legacy=%t)", output, legacyOutput)
				}
				requests = append(requests, request{output, event.Data.DurationMs})
			}
			previous = event.Timestamp
		}
	}
	if len(requests) < 3000 {
		t.Fatalf("only %d requests in synthetic cohort", len(requests))
	}
	checkQuantile := func(label string, sample []request, percentile, want int) {
		t.Helper()
		latencies := make([]int, len(sample))
		for i, r := range sample {
			latencies[i] = r.latency
		}
		slices.Sort(latencies)
		if got := latencies[(len(sample)-1)*percentile/100]; got < want*85/100 || got > want*115/100 {
			t.Errorf("%s p%d latency = %d ms; want %d ms within 15%%", label, percentile, got, want)
		}
	}
	checkQuantile("all requests", requests, 50, 4635)
	checkQuantile("all requests", requests, 95, 41804)

	slices.SortStableFunc(requests, func(a, b request) int { return a.output - b.output })
	for _, target := range []struct{ percentile, want int }{{5, 121}, {25, 398}, {50, 802}, {75, 2949}, {95, 8524}} {
		if got := requests[(len(requests)-1)*target.percentile/100].output; got*100 < target.want*85 || got*100 > target.want*115 {
			t.Errorf("output tokens p%d = %d; want %d within 15%%", target.percentile, got, target.want)
		}
	}
	// Check the output-latency dependence as well as both marginals.
	for q, want := range []int{1888, 3301, 7553, 27821} {
		checkQuantile(fmt.Sprintf("output quartile %d", q+1), requests[q*len(requests)/4:(q+1)*len(requests)/4], 50, want)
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

func TestHistorySessionSafeOutputs(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 10, AsOf: "2026-12-01T00:00:00Z"}}
	var created, successful int
	for offset := range 100 {
		run := scenario.HistoricalRun(0, offset)
		session, err := historySession("simulator/repo-00001", run, scenario.Seed)
		if err != nil {
			t.Fatal(err)
		}
		has := bytes.Contains(session, []byte(`"type":"safe_output.result"`))
		if run.Conclusion == nil || *run.Conclusion != "success" {
			if has {
				t.Fatalf("run %d with conclusion %v reported a safe output", run.ID, run.Conclusion)
			}
			continue
		}
		successful++
		if !has {
			continue
		}
		created++
		for line := range bytes.Lines(session) {
			if !bytes.Contains(line, []byte(`"type":"safe_output.result"`)) {
				continue
			}
			var event struct {
				Type string
				Data struct {
					Type, Repo, Provider, Status, URL string
					Number                            int64
				}
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			if event.Type != "safe_output.result" {
				continue
			}
			path := "issues"
			if event.Data.Type == "create_pull_request" {
				path = "pull"
			}
			want := fmt.Sprintf("https://github.com/simulator/repo-00001/%s/%d", path, run.ID)
			if event.Data.Provider != "github" || event.Data.Status != "success" || event.Data.Repo != "simulator/repo-00001" ||
				event.Data.Number != run.ID || event.Data.URL != want {
				t.Fatalf("invalid safe output %+v, want URL %s", event.Data, want)
			}
		}
	}
	if created == 0 || created == successful {
		t.Fatalf("safe outputs on %d of %d successful runs, want a strict subset", created, successful)
	}
}

func TestHistorySessionBlockedEgress(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 10, AsOf: "2026-12-01T00:00:00Z"}}
	var blocked, allowed int
	hosts := map[string]int{}
	for offset := range 100 {
		run := scenario.HistoricalRun(0, offset)
		session, err := historySession("simulator/repo-00001", run, scenario.Seed)
		if err != nil {
			t.Fatal(err)
		}
		for line := range bytes.Lines(session) {
			var event struct {
				Type string
				Data struct {
					Host     string
					Status   json.RawMessage
					Decision string
				}
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			if event.Type != "firewall.http_access" {
				continue
			}
			if string(event.Data.Status) == "403" {
				blocked++
				if !strings.Contains(event.Data.Decision, "DENIED") || !strings.Contains(event.Data.Host, ".contoso") {
					t.Fatalf("blocked request is not a denied Contoso domain: %+v", event.Data)
				}
				hosts[event.Data.Host]++
			} else {
				allowed++
			}
		}
	}
	if blocked == 0 || allowed == 0 {
		t.Fatalf("blocked=%d allowed=%d, want both kinds of egress", blocked, allowed)
	}
	if len(hosts) < 2 {
		t.Fatalf("blocked hosts %v, want several destinations", hosts)
	}
	if len(hosts) > blockedEgressDestinations {
		t.Fatalf("blocked hosts %v, want at most %d recurring destinations", hosts, blockedEgressDestinations)
	}
	most, least := 0, blocked
	for _, count := range hosts {
		most, least = max(most, count), min(least, count)
	}
	if most < 2 || most <= least {
		t.Fatalf("blocked hosts %v, want recurring destinations with unequal frequency", hosts)
	}
}

func TestHistorySessionSteering(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 24, AsOf: "2026-12-01T00:00:00Z"}}
	codes := map[string]int{}
	for offset := range 240 {
		run := scenario.HistoricalRun(0, offset)
		session, err := historySession("simulator/repo-00001", run, scenario.Seed)
		if err != nil {
			t.Fatal(err)
		}
		for line := range bytes.Lines(session) {
			var event struct {
				Type string
				Data json.RawMessage
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			if event.Type != "firewall.steering" {
				continue
			}
			var data struct{ Code, Status, Message string }
			if err := json.Unmarshal(event.Data, &data); err != nil {
				t.Fatal(err)
			}
			if data.Code != data.Status || data.Message == "" {
				t.Fatalf("invalid steering warning %+v", data)
			}
			if data.Code == "timeout_steering" && (run.Conclusion == nil || *run.Conclusion != "failure") {
				t.Fatalf("run %d warned of a time limit without failing", run.ID)
			}
			codes[data.Code]++
		}
	}
	if codes["token_steering"] == 0 || codes["timeout_steering"] == 0 {
		t.Fatalf("steering warnings %v, want both types", codes)
	}
}

func TestHistorySessionExperimentEvidence(t *testing.T) {
	scenario := Scenario{Seed: 17, History: &History{Days: 10, RunsPerDay: 24, AsOf: "2026-12-01T00:00:00Z"}}
	variants, answers := map[string]int{}, map[string]int{}
	var graded, observed, scoreOfSuccess, scoreOfFailure int
	var successSum, failureSum float64
	for offset := range 240 {
		run := scenario.HistoricalRun(0, offset)
		session, err := historySession("simulator/repo-00001", run, scenario.Seed)
		if err != nil {
			t.Fatal(err)
		}
		replay, _ := historySession("simulator/repo-00001", run, scenario.Seed)
		if !bytes.Equal(session, replay) {
			t.Fatalf("run %d did not replay", run.ID)
		}
		assigned := ""
		for line := range bytes.Lines(session) {
			var event struct {
				Type string
				Data json.RawMessage
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			switch event.Type {
			case "experiment.assignment":
				var data struct{ Assignments map[string]string }
				if err := json.Unmarshal(event.Data, &data); err != nil || data.Assignments["prompt-style"] == "" {
					t.Fatalf("invalid assignment %s", event.Data)
				}
				assigned = data.Assignments["prompt-style"]
				variants[assigned]++
			case "grader.result":
				var data struct {
					Run     struct{ ID string }
					Results []struct {
						ID      string
						Value   float64
						Variant string
					}
				}
				if err := json.Unmarshal(event.Data, &data); err != nil || len(data.Results) != 1 || data.Run.ID != fmt.Sprint(run.ID) {
					t.Fatalf("invalid grader result %s", event.Data)
				}
				if data.Results[0].Variant != assigned {
					t.Fatalf("grader variant %q, assigned %q", data.Results[0].Variant, assigned)
				}
				graded++
				if *run.Conclusion == "failure" {
					failureSum += data.Results[0].Value
					scoreOfFailure++
				} else {
					successSum += data.Results[0].Value
					scoreOfSuccess++
				}
			case "eval.result":
				var data struct{ ID, Answer, Variant string }
				if err := json.Unmarshal(event.Data, &data); err != nil || data.ID == "" || data.Variant != assigned {
					t.Fatalf("invalid eval %s", event.Data)
				}
				if data.Answer == "YES" && *run.Conclusion == "failure" {
					t.Fatalf("run %d failed but eval answered YES", run.ID)
				}
				answers[data.Answer]++
				observed++
			}
		}
	}
	if len(variants) != 2 || graded == 0 || observed == 0 || answers["YES"] == 0 || answers["NO"] == 0 || answers["UNKNOWN"] == 0 {
		t.Fatalf("variants %v graded %d evals %v, want every state", variants, graded, answers)
	}
	if scoreOfSuccess == 0 || scoreOfFailure == 0 || successSum/float64(scoreOfSuccess) <= failureSum/float64(scoreOfFailure) {
		t.Fatal("successful runs should score higher than failed runs")
	}
}

func TestHistorySessionModelRoutingEvidence(t *testing.T) {
	scenario := Scenario{Seed: 23, History: &History{Days: 10, RunsPerDay: 24, AsOf: "2026-12-01T00:00:00Z"}}
	var routed, unrouted int
	for offset := range 240 {
		run := scenario.HistoricalRun(0, offset)
		session, err := historySession("simulator/repo-00001", run, scenario.Seed)
		if err != nil {
			t.Fatal(err)
		}
		replay, _ := historySession("simulator/repo-00001", run, scenario.Seed)
		if !bytes.Equal(session, replay) {
			t.Fatalf("run %d did not replay", run.ID)
		}
		counts := map[string]int{}
		stages := map[string]int{}
		var baselinePhase string
		var mainRequests, pricedRequests, receiptRequests int
		var identified bool
		for line := range bytes.Lines(session) {
			var event struct {
				Type       string
				Provenance struct{ Phase string }
				Data       struct {
					Stage, Repository            string
					RunID                        string `json:"runId"`
					MainRequests, PricedRequests int
					Sources                      []struct{ Events int }
				}
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			counts[event.Type]++
			switch event.Type {
			case "firewall.model_routing":
				stages[event.Data.Stage]++
			case "model.baseline_estimate":
				baselinePhase = event.Provenance.Phase
				mainRequests, pricedRequests = event.Data.MainRequests, event.Data.PricedRequests
			case "session.collection":
				for _, source := range event.Data.Sources {
					receiptRequests += source.Events
				}
			case "workflow.info":
				identified = event.Data.Repository == "simulator/repo-00001" && event.Data.RunID == strconv.FormatInt(run.ID, 10)
			}
		}
		if run.Conclusion == nil {
			continue
		}
		if !identified {
			t.Fatalf("run %d workflow.info lacks its repository and run identity", run.ID)
		}
		if counts["model.config"] == 0 {
			unrouted++
			if counts["firewall.model_routing"] != 0 || counts["model.baseline_estimate"] != 0 {
				t.Fatalf("run %d without routing recorded routing evidence", run.ID)
			}
			continue
		}
		routed++
		requests := counts["firewall.token_usage"]
		if stages["selection"] != 1 || stages["request"] != requests || counts["model.baseline_estimate"] != 1 || baselinePhase != "conclusion" {
			t.Fatalf("run %d routing evidence: stages=%v counts=%v baseline phase=%q", run.ID, stages, counts, baselinePhase)
		}
		if mainRequests != requests || pricedRequests != requests || receiptRequests != requests {
			t.Fatalf("run %d: got %d usage records but %d main, %d priced, %d collected requests", run.ID, requests, mainRequests, pricedRequests, receiptRequests)
		}
	}
	if routed == 0 || unrouted == 0 || routed < unrouted {
		t.Fatalf("routed=%d unrouted=%d, want most runs routed and some unrouted", routed, unrouted)
	}
}

// Real agent requests report prompt-cache and reasoning tokens beside input and
// output; the dashboard's token statistics need every class to be observable.
func TestHistorySessionReportsEveryTokenClass(t *testing.T) {
	for id := int64(1); id <= 40; id++ {
		run := HistoricalRun{ID: id, Attempt: 1, CreatedAt: time.Unix(1_800_000_000, 0).UTC(), Conclusion: new("success")}
		content, err := historySession("simulator/repo-00001", run, 9)
		if err != nil {
			t.Fatal(err)
		}
		var read, wrote, reasoned, requests int
		for line := range bytes.Lines(content) {
			var event struct {
				Type string
				Data struct {
					Usage struct {
						InputTokens, OutputTokens, CacheReadInputTokens, CacheCreationInputTokens, ReasoningOutputTokens int
					}
				}
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			if event.Type != "firewall.token_usage" {
				continue
			}
			usage := event.Data.Usage
			if usage.CacheReadInputTokens < 0 || usage.CacheCreationInputTokens < 0 || usage.ReasoningOutputTokens < 0 || usage.ReasoningOutputTokens > usage.OutputTokens {
				t.Fatalf("run %d: implausible usage %+v", id, usage)
			}
			requests++
			read += usage.CacheReadInputTokens
			wrote += usage.CacheCreationInputTokens
			reasoned += usage.ReasoningOutputTokens
		}
		if requests == 0 || read == 0 || wrote == 0 || reasoned == 0 {
			t.Fatalf("run %d: cacheRead=%d cacheWrite=%d reasoning=%d over %d requests", id, read, wrote, reasoned, requests)
		}
	}
}

func TestHistorySessionIdentifiesComponentVersions(t *testing.T) {
	scenario := Scenario{Seed: 17}
	for _, repository := range []string{"simulator/repo-00001", "simulator/repo-00002", "simulator/repo-00003"} {
		testHistorySessionComponentVersions(t, scenario, repository)
	}
	if historyComponentVersions("simulator/repo-00001") != historyComponentVersions("simulator/repo-00003") {
		t.Fatal("repositories on the same compiler must share component versions")
	}
	stale, current := historyComponentVersions("simulator/repo-00002"), historyComponentVersions("simulator/repo-00001")
	if stale.agent == current.agent {
		t.Fatalf("repository lagging the compiler runs agent %s, same as the current fleet", stale.agent)
	}
}

func testHistorySessionComponentVersions(t *testing.T, scenario Scenario, repository string) {
	t.Helper()
	want := historyComponentVersions(repository)
	for _, conclusion := range []*string{nil, new("success"), new("failure")} {
		run := HistoricalRun{ID: 7, Attempt: 1, CreatedAt: time.Unix(1_800_000_000, 0).UTC(), Conclusion: conclusion}
		session, err := historySession(repository, run, scenario.Seed)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for line := range bytes.Lines(session) {
			var event struct {
				Type string
				Data struct{ AgentVersion, AwfVersion, McpgVersion string }
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			if event.Type != "workflow.info" {
				continue
			}
			found = true
			if event.Data.AgentVersion != want.agent || event.Data.AwfVersion != want.firewall || event.Data.McpgVersion != want.gateway {
				t.Fatalf("%s workflow.info versions = %+v, want %+v", repository, event.Data, want)
			}
		}
		if !found {
			t.Fatal("session has no workflow.info event")
		}
	}
}

// TestHistorySessionAgentJobResult keeps the agent job result in step with the
// run conclusion and absent for an unobserved run, as in a real gh-aw session.
func TestHistorySessionAgentJobResult(t *testing.T) {
	for _, conclusion := range []*string{new("success"), new("failure"), nil} {
		run := HistoricalRun{ID: 7, Attempt: 1, CreatedAt: time.Unix(1_800_000_000, 0).UTC(), Conclusion: conclusion}
		content, err := historySession("simulator/repo-00001", run, 3)
		if err != nil {
			t.Fatal(err)
		}
		var results []string
		for line := range bytes.Lines(content) {
			var event struct {
				Type string
				Data struct {
					JobID  string `json:"jobId"`
					Result string
				}
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			if event.Type == "workflow.job_result" {
				if event.Data.JobID != "agent" {
					t.Fatalf("unexpected job %q", event.Data.JobID)
				}
				results = append(results, event.Data.Result)
			}
		}
		if conclusion == nil {
			if len(results) != 0 {
				t.Fatalf("unobserved run reported job results %v", results)
			}
			continue
		}
		if len(results) != 1 || results[0] != *conclusion {
			t.Fatalf("agent job results = %v, want [%s]", results, *conclusion)
		}
	}
}

func TestHistoryEngineSpreadsFleetAcrossEngines(t *testing.T) {
	seen := map[string]string{}
	for _, repository := range []string{"simulator/repo-00001", "simulator/repo-00002", "simulator/repo-00003"} {
		engine := historyEngine(repository)
		if other, dup := seen[engine.id]; dup {
			t.Fatalf("%s and %s run the same engine %s", repository, other, engine.id)
		}
		seen[engine.id] = repository
	}
	if historyEngine("simulator/repo-00004") != historyEngine("simulator/repo-00001") ||
		historyEngine("simulator/repo-00002-renamed") != historyEngine("simulator/repo-00002") {
		t.Fatal("engine assignment must be stable per repository and across renames")
	}
	if got := historyEngine("simulator/repo-00001"); got.id != "copilot" {
		t.Fatalf("first repository engine = %q, want copilot", got.id)
	}
	for _, repository := range []string{"simulator/repo-00001", "simulator/repo-00002", "simulator/repo-00003"} {
		want := historyEngine(repository)
		run := HistoricalRun{ID: 7, Attempt: 1, CreatedAt: time.Unix(1_800_000_000, 0).UTC(), Conclusion: new("success")}
		session, err := historySession(repository, run, 17)
		if err != nil {
			t.Fatal(err)
		}
		files, err := historyUsageFiles(repository, run, 17)
		if err != nil {
			t.Fatal(err)
		}
		var info struct {
			EngineID   string `json:"engine_id"`
			EngineName string `json:"engine_name"`
			Model      string `json:"model"`
		}
		if err := json.Unmarshal(files["aw_info.json"], &info); err != nil {
			t.Fatal(err)
		}
		if info.EngineID != want.id || info.EngineName != want.name || info.Model != want.model {
			t.Fatalf("%s aw_info engine = %+v, want %+v", repository, info, want)
		}
		if !bytes.Contains(session, []byte(`"engineId":"`+want.id+`"`)) || !bytes.Contains(session, []byte(`"model":"`+want.model+`"`)) {
			t.Fatalf("%s session does not identify engine %s and model %s", repository, want.id, want.model)
		}
	}
}
