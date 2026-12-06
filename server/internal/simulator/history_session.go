package simulator

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"
)

// historyText generates placeholder prose from a closed vocabulary, never from
// recorded prompts, model responses or external text services.
func historyText(rng *rand.Rand) string {
	words := [...]string{"lorem", "ipsum", "dolor", "sit", "amet", "orbit", "radar", "rivet", "nebula", "quartz", "relay", "comet"}
	var text strings.Builder
	n := 6 + rng.IntN(15)
	text.Grow(n * 7)
	for i := range n {
		if i > 0 {
			text.WriteByte(' ')
		}
		text.WriteString(words[rng.IntN(len(words))])
	}
	text.WriteByte('.')
	return text.String()
}

// historySafeOutput reports the GitHub issue or pull request that a successful
// run created through a gh-aw safe output, as a real run's session would. About
// one successful run in three produces one; failed runs publish nothing. The
// separate PRNG keeps every other draw of the session unchanged.
func historySafeOutput(repository string, run HistoricalRun, seed int64) string {
	if run.Conclusion == nil || *run.Conclusion != "success" {
		return ""
	}
	rng := rand.New(rand.NewPCG(uint64(seed)^0x5afe0, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	if rng.IntN(3) != 0 {
		return ""
	}
	kind, path := "create_issue", "issues"
	if rng.IntN(4) == 0 {
		kind, path = "create_pull_request", "pull"
	}
	return fmt.Sprintf(`{"type":"%s","repo":"%s","provider":"github","status":"success","number":%d,"url":"https://github.com/%s/%s/%d"}`,
		kind, repository, run.ID, repository, path, run.ID)
}

// historySteering reports the gateway steering warning a real run receives when
// it approaches a declared limit: a long agent loop nears its AI Credit budget
// (token_steering) and about one failed run in three nears its time limit
// (timeout_steering). A warning is not a failure. The separate PRNG keeps every
// other draw of the session unchanged.
func historySteering(run HistoricalRun, seed int64, turn, turns int) (string, string, bool) {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x57ee21, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	failed := run.Conclusion != nil && *run.Conclusion == "failure"
	if turns >= 16 && turn == turns*3/4 {
		return "token_steering", "The run has used most of its AI Credit budget; finish with the information already gathered.", true
	}
	if failed && rng.IntN(3) == 0 && turn == turns-1 {
		return "timeout_steering", "The run is approaching its time limit; wrap up and report progress.", true
	}
	return "", "", false
}

// historyBlockedEgress reports an egress request the gh-aw firewall denied, as
// real agent sessions occasionally produce when a tool reaches for a domain
// outside the workflow's allow list. About one tool call in six is followed by
// one. The separate PRNG keeps every other draw of the session unchanged.
func historyBlockedEgress(run HistoricalRun, seed int64, turn int) (string, bool) {
	rng := rand.New(rand.NewPCG(uint64(seed)^0xf1e3a11, uint64(run.ID)<<8|uint64(turn))) // #nosec G115,G404 -- reproducible simulation, not security.
	if rng.IntN(6) != 0 {
		return "", false
	}
	service := [...]string{"registry", "packages", "telemetry", "cdn", "api", "mirror"}[rng.IntN(6)]
	domain := [...]string{"contoso.com", "contoso.net", "contoso.org", "contoso-cdn.com"}[rng.IntN(4)]
	return fmt.Sprintf("%s-%04x.%s", service, rng.IntN(0x10000), domain), true
}

// historyEvaluate reports the experiment assignment, grader result and eval
// answer that a gh-aw workflow with an A/B prompt experiment, a quality grader
// and a completion eval records in its session. Every observed run is assigned
// a variant. The grader scores about two runs in three, scoring successes
// higher than failures, and the eval answers YES for a success, NO for a
// failure and occasionally UNKNOWN. The separate PRNG keeps every other draw of
// the session unchanged.
type historyEvaluation struct {
	variant string
	graded  bool
	score   float64
	answer  string
}

func historyEvaluate(run HistoricalRun, seed int64) historyEvaluation {
	rng := rand.New(rand.NewPCG(uint64(seed)^0xe7a1b, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	result := historyEvaluation{variant: [...]string{"control", "candidate"}[rng.IntN(2)]}
	failed := run.Conclusion != nil && *run.Conclusion == "failure"
	result.graded = rng.IntN(3) != 0
	result.score = 0.55 + 0.4*rng.Float64()
	if failed {
		result.score = 0.1 + 0.4*rng.Float64()
	}
	result.answer = "YES"
	if failed {
		result.answer = "NO"
	}
	if rng.IntN(10) == 0 {
		result.answer = "UNKNOWN"
	}
	return result
}

// historySession models the request/tool loop with synthetic placeholder prose.
// Run IDs are unique across repositories in a history. A local PRNG makes
// pagination, concurrent downloads and adapter choice irrelevant to replay.
func historySession(repository string, run HistoricalRun, seed int64) ([]byte, error) {
	rng := rand.New(rand.NewPCG(uint64(seed), uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	turns := 2 + rng.IntN(4)
	if rng.IntN(16) == 0 {
		turns = 16 + rng.IntN(17)
	}
	conclusion, err := json.Marshal(run.Conclusion)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, 1600+turns*1000)
	elapsed := 0
	// Only fixed event names/components and simulator-owned JSON formats reach
	// this hot path. Non-literal strings from outside it must be JSON encoded.
	event := func(kind, component, data string, args ...any) {
		if err != nil {
			return
		}
		out = append(out, `{"type":"`...)
		out = append(out, kind...)
		out = append(out, `","provenance":{"phase":"agent","component":"`...)
		out = append(out, component...)
		out = append(out, `"},"timestamp":"`...)
		out, err = run.CreatedAt.UTC().Add(time.Duration(elapsed) * time.Millisecond).AppendText(out)
		out = append(out, `","data":`...)
		if len(args) == 0 {
			out = append(out, data...)
		} else {
			out = fmt.Appendf(out, data, args...)
		}
		out = append(out, '}', '\n')
	}
	event("session.format", "collector", `{"version":1}`)
	event("workflow.info", "workflow", `{"runId":"%d","engineId":"copilot","model":"synthetic-model"}`, run.ID)
	if run.Conclusion == nil {
		// The ledger had neither outcome nor usage. Emit only identification,
		// not a zero-cost session or a fabricated execution result.
		if err != nil {
			return nil, err
		}
		return out, nil
	}
	event("session.start", "agent", `{"sessionId":"synthetic-%d","sourceEngine":"copilot","model":"synthetic-model"}`, run.ID)
	// Keep prose generation independent of timing and tool choices.
	prose := rand.New(rand.NewPCG(uint64(run.ID), ^uint64(seed))) // #nosec G115,G404 -- deterministic fixture text.
	event("prompt.user", "prompt", `{"content":%q}`, historyText(prose))
	event("mcp.configuration", "mcp", `{"servers":[{"serverName":"github","transport":"stdio","tools":["get_file_contents","list_issues"]}]}`)
	event("skill.invoked", "skill", `{"name":"synthetic-review","source":"repository","success":true}`)
	evaluation := historyEvaluate(run, seed)
	event("experiment.assignment", "experiment", `{"assignments":{"prompt-style":%q}}`, evaluation.variant)
	var weightedTokens int
	for turn := 1; turn <= turns; turn++ {
		input := 2
		if turn == 1 || rng.IntN(4) == 0 {
			input = 1000 + rng.IntN(30_000)
		}
		output := 90 + rng.IntN(500)
		if turns >= 16 && rng.IntN(8) == 0 {
			output += 1000 + rng.IntN(4000)
		}
		latency := 900 + 3*output + rng.IntN(1000)
		elapsed += latency
		weightedTokens += input + 4*output
		event("firewall.token_usage", "firewall",
			`{"requestId":"synthetic-%d-%d","provider":"copilot","model":"synthetic-model","status":200,"durationMs":%d,"aic":%.4f,"usage":{"inputTokens":%d,"outputTokens":%d}}`,
			run.ID, turn, latency, float64(input+4*output)/10_000, input, output)
		if code, message, warned := historySteering(run, seed, turn, turns); warned {
			event("firewall.steering", "firewall", `{"code":"%s","status":"%s","message":%q}`, code, code, message)
		}
		if turn == turns || (turn > 1 && rng.IntN(4) == 0) {
			continue
		}
		tool := [...]string{"get_file_contents", "list_issues"}[rng.IntN(2)]
		id := "synthetic-call-" + strconv.Itoa(turn)
		event("tool.execution_start", "agent", `{"toolCallId":"%s","toolName":"%s"}`, id, tool)
		duration, size := 10+rng.IntN(600), 128+rng.IntN(8192)
		elapsed += duration
		event("firewall.http_access", "firewall", `{"host":"api.github.com","method":"GET","status":200,"bytes":%d,"durationMs":%d}`, size, duration)
		if host, blocked := historyBlockedEgress(run, seed, turn); blocked {
			event("firewall.http_access", "firewall", `{"host":"%s","method":"CONNECT","status":403,"decision":"TCP_DENIED:HIER_NONE","bytes":0,"durationMs":%d}`, host, 5+duration%40)
		}
		event("mcp.tool_call", "mcp", `{"serverName":"github","toolName":"%s","toolCallId":"%s","status":"success","durationMs":%d,"inputSize":%d,"outputSize":%d}`, tool, id, duration, 32+rng.IntN(128), size)
		event("tool.execution_complete", "agent", `{"toolCallId":"%s","success":true}`, id)
	}
	if safeOutput := historySafeOutput(repository, run, seed); safeOutput != "" {
		event("safe_output.result", "safe-output", "%s", safeOutput)
	}
	if evaluation.graded {
		event("grader.result", "grader",
			`{"run":{"id":"%d","attempt":%d},"results":[{"id":"answer-quality","name":"Answer quality","value":%.3f,"unit":"score","direction":"higher_is_better","threshold":0.7,"passed":%t,"status":"%s","experimentId":"prompt-style","variant":%q}]}`,
			run.ID, run.Attempt, evaluation.score, evaluation.score >= 0.7, map[bool]string{true: "passed", false: "failed"}[evaluation.score >= 0.7], evaluation.variant)
	}
	event("eval.result", "eval", `{"id":"task-completed","answer":"%s","experimentId":"prompt-style","variant":%q}`, evaluation.answer, evaluation.variant)
	exitCode := 0
	if *run.Conclusion == "failure" {
		exitCode = 1
	}
	event("assistant.message", "agent", `{"channel":"final","content":%q}`, historyText(prose))
	event("session.result", "agent", `{"status":%s,"numTurns":%d,"durationMs":%d,"totalCostUsd":%.6f}`, conclusion, turns, elapsed, float64(weightedTokens)/1_000_000)
	event("execution.result", "execution", `{"outcome":%s,"exitCode":%d,"durationMs":%d}`, conclusion, exitCode, elapsed)
	if err != nil {
		return nil, err
	}
	return out, nil
}
