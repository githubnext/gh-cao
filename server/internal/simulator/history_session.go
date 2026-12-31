package simulator

import (
	"encoding/json"
	"fmt"
	"math"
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

// historySafeOutputKind is shared by usage artifacts and exact object reads.
// About one successful run in three publishes an output; failed runs publish
// nothing. The separate PRNG keeps every other draw of the session unchanged.
func historySafeOutputKind(run HistoricalRun, seed int64) string {
	if run.Conclusion == nil || *run.Conclusion != "success" {
		return ""
	}
	rng := rand.New(rand.NewPCG(uint64(seed)^0x5afe0, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	if rng.IntN(3) != 0 {
		return ""
	}
	if rng.IntN(4) == 0 {
		return "create_pull_request"
	}
	return "create_issue"
}

func historySafeOutput(repository string, run HistoricalRun, kind string) string {
	return fmt.Sprintf(`{"type":"%s","repo":"%s","provider":"github","status":"success","number":%d,"url":"%s"}`,
		kind, repository, run.ID, historySafeOutputURL(repository, kind, run.ID))
}

func historySafeOutputURL(repository, kind string, number int64) string {
	path := "issues"
	if kind == "create_pull_request" {
		path = "pull"
	}
	return fmt.Sprintf("https://github.com/%s/%s/%d", repository, path, number)
}

// historySteering reports the gateway steering warning a real run receives when
// it approaches a declared limit: a long agent loop nears its AI Credit budget
// (token_steering) and about one failed run in three nears its time limit
// (timeout_steering). A warning is not a failure. The separate PRNG keeps every
// other draw of the session unchanged.
func historySteering(run HistoricalRun, seed int64, turn, slots int) (string, string, bool) {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x57ee21, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	failed := run.Conclusion != nil && *run.Conclusion == "failure"
	if slots >= 16 && turn == slots*3/4 {
		return "token_steering", "The run has used most of its AI Credit budget; finish with the information already gathered.", true
	}
	if failed && rng.IntN(3) == 0 && turn == slots-1 {
		return "timeout_steering", "The run is approaching its time limit; wrap up and report progress.", true
	}
	return "", "", false
}

// historyBlockedEgressDestinations is the number of recurring disallowed
// destinations a simulated fleet reaches for.
const blockedEgressDestinations = 8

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

// historyDetection is the unified threat-detection result of the run. Runs
// whose agent job succeeded carry a clear verdict. About one failed run in four
// failed because detection found a threat: gh-aw blocks the safe outputs and
// fails the workflow, so a threat never accompanies a successful run. The other
// failures stop before detection starts and emit nothing. The separate PRNG
// keeps every other draw of the session unchanged.
func historyDetection(run HistoricalRun, seed int64) (string, bool) {
	if run.Conclusion == nil {
		return "", false
	}
	switch *run.Conclusion {
	case "success":
		return `{"jobResult":"success","conclusion":"success","promptInjection":false,"secretLeak":false,"maliciousPatch":false}`, true
	case "failure":
		rng := rand.New(rand.NewPCG(uint64(seed)^0xd37ec7, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
		if rng.IntN(4) != 0 {
			return "", false
		}
		flags := [3]bool{}
		flags[rng.IntN(len(flags))] = true
		return fmt.Sprintf(`{"jobResult":"failure","conclusion":"failure","reason":"threat_detected","promptInjection":%t,"secretLeak":%t,"maliciousPatch":%t}`,
			flags[0], flags[1], flags[2]), true
	}
	return "", false
}

// historyRouting reports whether the workflow runs behind gh-aw model routing
// and the proxy's pick for the run. About seven runs in ten are routed, as a
// fleet that has adopted routing for most but not all workflows would be; the
// pick stays on the synthetic model so token accounting is unchanged. The
// separate PRNG keeps every other draw of the session unchanged.
type historyRoutingChoice struct {
	routed        bool
	effort        string
	complexity    string
	taskType      string
	scope         string
	mode          string // resolved routing mode that selected the model
	objectiveMode string // configured objective mode; "auto" resolves to mode
	latencyMs     int
	attempts      int
}

func historyRoute(run HistoricalRun, seed int64) historyRoutingChoice {
	rng := rand.New(rand.NewPCG(uint64(seed)^0x20d7e, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	choice := historyRoutingChoice{routed: rng.IntN(10) < 7}
	choice.taskType, choice.scope, choice.complexity, choice.mode, choice.objectiveMode, choice.effort = historyRoutingLabels(run, seed)
	choice.latencyMs, choice.attempts = historyClassifierLatency(run, seed)
	return choice
}

// Classifier latency of the routing selection, in ms. The single-attempt
// core is log-normal with a router latency level that drifts between windows,
// so it is drawn as a two-level model: a log-location offset per two-hour UTC
// block (the block of the retry episodes) and a within-block log-normal. Two
// disjoint windows of one public upstream pool 86 single-attempt selections:
// 39 on 2026-12-23 07:10-11:18 UTC (mu 6.312, sigma 0.194, p50/p95 544/726 ms)
// and 47 on 2026-12-30 19:38-23:22 UTC (mu 6.014, sigma 0.263, p50/p95
// 398/584 ms, in-sample KS 0.13; the level fell from 491 to 398 ms across its
// three thirds). The pooled log mean is 6.149 and the pooled log standard
// deviation 0.277 (p5/p25/p50/p75/p95 of 293/364/494/565/695 ms), which splits
// into a within-block sigma of 0.23 and a between-block sd of 0.15 by moments.
// One 2.7 s observation is a router retry artefact and is covered by the
// retry model. The earlier single-window fit (mu 6.312, sigma 0.194) overstated
// the latest level by 37% at p50. Retried selections are fitted in
// history_routing_retry.go: they cluster in router degradation episodes.
const (
	historyClassifierMu       = 6.149
	historyClassifierSigma    = 0.23
	historyClassifierBlockSD  = 0.15
	historyClassifierBlockLen = 2 * time.Hour
)

// historyClassifierLevel returns the standard-normal log-location offset of
// the router latency in the two-hour block of the run's creation time. Its own
// PRNG stream keeps every other routing draw unchanged.
func historyClassifierLevel(run HistoricalRun, seed int64) float64 {
	block := uint64(run.CreatedAt.UnixNano() / int64(historyClassifierBlockLen)) // #nosec G115 -- bounded timestamp.
	rng := rand.New(rand.NewPCG(uint64(seed)^0x1a7e9c1d, block))                 // #nosec G115,G404 -- reproducible simulation, not security.
	return rng.NormFloat64()
}

func historyClassifierLatency(run HistoricalRun, seed int64) (latencyMs, attempts int) {
	rng := rand.New(rand.NewPCG(uint64(seed)^0xc1a551f1, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	core := math.Exp(historyClassifierMu + historyClassifierBlockSD*historyClassifierLevel(run, seed) + historyClassifierSigma*rng.NormFloat64())
	retry := rng.Float64() < historyClassifierRetryShare(run, seed)
	delay := math.Exp(historyClassifierRetryMu + historyClassifierRetrySigma*rng.NormFloat64())
	if !retry {
		return int(math.Round(core)), 1
	}
	return int(math.Round(core + delay)), 2
}

// historyCacheUsage reports reasoning tokens and the legacy cache fallback
// outside the calibrated success cohort. This does not affect AIC or timing.
func historyCacheUsage(run HistoricalRun, turn, input, output int) (cacheRead, cacheWrite, reasoning int) {
	context := 4_000 + int(uint64(run.ID)*2654435761%12_000) // #nosec G115 -- bounded deterministic fixture value.
	switch {
	case turn == 1:
		cacheWrite = context
	case input > 2:
		cacheRead, cacheWrite = context, input/4
	default:
		cacheRead = context + (turn-1)*(output/2)
	}
	return cacheRead, cacheWrite, output * (10 + (turn+int(run.ID%3))%3*10) / 100
}

// historySession models the request/tool loop with synthetic placeholder prose.
// Run IDs are unique across repositories in a history. A local PRNG makes
// pagination, concurrent downloads and adapter choice irrelevant to replay.
func historySession(repository string, run HistoricalRun, seed int64) ([]byte, error) {
	out, _, err := renderHistorySession(repository, run, seed, true)
	return out, err
}

func renderHistorySession(repository string, run HistoricalRun, seed int64, serialize bool) ([]byte, time.Time, error) {
	out, times, err := buildHistorySession(repository, run, seed, serialize)
	return out, times.end, err
}

// buildHistorySession can replay the same timeline for run, log and object
// reads without building or parsing a session archive.
func buildHistorySession(repository string, run HistoricalRun, seed int64, serialize bool) ([]byte, historySessionTiming, error) {
	return buildHistorySessionClock(repository, run, seed, serialize, true)
}

// historySessionClock returns the session clocks that the agent job window and
// job chain are placed against. Their issue time is the provisional one: the
// published issue is anchored to the safe_outputs job those clocks produce.
func historySessionClock(run HistoricalRun, seed int64) (historySessionTiming, error) {
	_, times, err := buildHistorySessionClock("", run, seed, false, false)
	return times, err
}

func buildHistorySessionClock(repository string, run HistoricalRun, seed int64, serialize, anchorIssue bool) ([]byte, historySessionTiming, error) {
	seed = run.sessionSeed(seed)
	rng := rand.New(rand.NewPCG(uint64(seed), uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	// Retain the legacy workload slots for request, tool and clock replay.
	// They are not the engine's reported assistant turn count.
	slots := historyShortTurnsMin + rng.IntN(historyShortTurnsSpan)
	if rng.IntN(historyLongSessionEvery) == 0 {
		slots = historyLongTurnsMin + rng.IntN(historyLongTurnsSpan)
	}
	var out, conclusion []byte
	var err error
	if serialize {
		conclusion, err = json.Marshal(run.Conclusion)
		if err != nil {
			return nil, historySessionTiming{}, err
		}
		out = make([]byte, 0, 1600+slots*1000)
	}
	elapsed := 0
	base := run.startedAt().UTC()
	clock := func() time.Time { return base.Add(time.Duration(elapsed) * time.Millisecond) }
	// Only fixed event names/components and simulator-owned JSON formats reach
	// this hot path. Non-literal strings from outside it must be JSON encoded.
	var usage *githubUsageCursor
	eventIn := func(phase, kind, component, data string, args ...any) {
		if !serialize || err != nil {
			return
		}
		if usage != nil {
			out, err = usage.appendThrough(out, clock())
			if err != nil {
				return
			}
		}
		out = append(out, `{"type":"`...)
		out = append(out, kind...)
		out = append(out, `","provenance":{"phase":"`...)
		out = append(out, phase...)
		out = append(out, `","component":"`...)
		out = append(out, component...)
		out = append(out, `"},"timestamp":"`...)
		out, err = clock().AppendText(out)
		out = append(out, `","data":`...)
		if len(args) == 0 {
			out = append(out, data...)
		} else {
			out = fmt.Appendf(out, data, args...)
		}
		out = append(out, '}', '\n')
	}
	versions := historyComponentVersions(repository)
	engine := historyEngine(repository)
	event := func(kind, component, data string, args ...any) { eventIn("agent", kind, component, data, args...) }
	event("session.format", "collector", `{"version":1}`)
	event("workflow.info", "workflow", `{"repository":%q,"runId":"%d","runAttempt":"%d","engineId":%q,"agentVersion":%q,"awfVersion":%q,"mcpgVersion":%q,"model":%q}`,
		repository, run.ID, run.Attempt, engine.id, versions.agent, versions.firewall, versions.gateway, engine.model)
	if run.Conclusion == nil {
		// The ledger had neither outcome nor usage. Emit only identification,
		// not a zero-cost session or a fabricated execution result.
		if err != nil {
			return nil, historySessionTiming{}, err
		}
		return out, historyPlanSessionTiming(run, seed, 0), nil
	}
	if wall, startup := historyStartupFailure(run, seed); startup {
		// The agent never started: no prompt, request, token or tool event,
		// only the failed execution and the agent job result.
		timing := historyPlanSessionTiming(run, seed, wall)
		if !serialize {
			return nil, timing, nil
		}
		usage = historyGitHubUsageTimeline(run, seed, timing).cursor()
		base = timing.start
		elapsed = int(wall.Milliseconds())
		eventIn("agent", "execution.result", "workflow", `{"outcome":"failure","exitCode":1,"durationMs":%d}`, elapsed)
		eventIn("conclusion", "workflow.job_result", "workflow", `{"jobId":"agent","result":"failure","durationMs":%d}`, elapsed)
		if err == nil {
			out, err = usage.appendThrough(out, time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC))
		}
		if err != nil {
			return nil, historySessionTiming{}, err
		}
		return out, timing, nil
	}
	requests := historyRequestCount(run, seed, slots)
	idle := historySessionIdle(run, seed, requests)
	var workload historyWorkload
	workload.draw(run, seed, rng, slots, requests, serialize)
	var toolMillis int
	for _, plan := range workload.turns[:slots] {
		toolMillis += plan.toolDuration
	}
	wall := workload.proxyMillis + toolMillis + idle.startup + idle.wrapup
	if workload.toolCalls > 0 {
		wall += idle.between
	}
	if *run.Conclusion == "failure" {
		// Real failures end sooner than the success-fitted workload implies.
		wall = historyFitFailedWall(&workload, &idle, requests, toolMillis+idle.startup+idle.wrapup)
	}
	timing := historyPlanSessionTiming(run, seed, time.Duration(wall)*time.Millisecond)
	if anchorIssue {
		timing.issue = historyAnchoredIssueTime(run, seed, timing)
	}
	if !serialize {
		return nil, timing, nil
	}
	route := historyRoute(run, seed)
	if route.routed {
		event("model.config", "workflow", `{"routing":{"enabled":true,"goal":"cost","mode":%q}}`, route.objectiveMode)
	}
	// The first calls precede the session start but follow the run start; the
	// closing cluster follows the session. Merge them in time order.
	usage = historyGitHubUsageTimeline(run, seed, timing).cursor()
	base = timing.start
	sessionID := "synthetic-" + strconv.FormatInt(run.ID, 10)
	if run.Attempt == 2 {
		sessionID += "-attempt2"
	}
	event("session.start", "agent", `{"sessionId":%q,"sourceEngine":%q,"model":%q}`, sessionID, engine.id, engine.model)
	elapsed += idle.startup
	// Keep prose generation independent of timing and tool choices.
	prose := rand.New(rand.NewPCG(uint64(run.ID), ^uint64(seed))) // #nosec G115,G404 -- deterministic fixture text.
	event("prompt.user", "prompt", `{"content":%q}`, historyText(prose))
	event("mcp.configuration", "mcp", `{"servers":[{"serverName":"github","transport":"stdio","tools":["get_file_contents","list_issues"]}]}`)
	for _, skill := range historySessionSkills(run, seed) {
		event("skill.invoked", "skill", `{"name":%q,"source":%q,"success":%t}`, skill.name, skill.source, skill.success)
	}
	evaluation := historyEvaluate(run, seed)
	event("experiment.assignment", "experiment", `{"assignments":{"prompt-style":%q}}`, evaluation.variant)
	if route.routed {
		event("firewall.model_routing", "firewall",
			`{"schema":"model-routing/v0.28.70","stage":"selection","provider":%q,"objective":{"goal":"cost","mode":%q},"labels":{"task_type":%q,"scope":%q,"task_complexity":%q},"mode":%q,"classifierAttempts":%d,"degradedClassification":false,"selectedModel":%q,"selectedEffort":%q,"router":{"name":"gh-aw-router","version":"0.1.3"},"latencyMs":%d,"eligibleChoices":3,"catalogueOverlap":3}`,
			engine.provider, route.objectiveMode, route.taskType, route.scope, route.complexity, route.mode, route.attempts, engine.model, route.effort, route.latencyMs)
	}
	totalAIC := historySessionAIC(run, seed, workload.proxyMillis)
	var localCalls, toolSlots int
	shortToolLoop := historyUsesShortToolCount(requests, toolMillis)
	success := *run.Conclusion == "success"
	var cacheReads, freshInput [historyMaxRequests]int
	var cacheWrites *rand.Rand
	var firstCacheRead, firstCacheWrite int
	if success {
		cacheWrites = historySampleCacheWrites(run, seed)
		_ = cacheWrites.Float64() // Preserve the stream position for request two onward.
		cacheSampler := historySampleCacheReads(run, seed)
		for i := 1; i < requests; i++ {
			cacheReads[i] = cacheSampler.next(i + 1)
		}
		firstCacheRead, firstCacheWrite = historyFirstCacheUsage(run, seed, cacheReads[1])
		freshInput = historyInputTokens(run, seed, cacheReads[:requests])
		if route.routed {
			workload.fitOutputTokens(run, seed, requests)
		}
		for _, plan := range workload.turns[:slots] {
			if plan.tool != "" {
				toolSlots += plan.toolDuration - 1 // Reserve one millisecond for each existing GitHub call.
			}
		}
		var pairedCalls int
		if shortToolLoop {
			pairedCalls = historyShortToolCallCount(run, seed, requests)
		} else {
			pairedCalls = historyToolCallCount(run, seed, requests)
		}
		localCalls = min(toolSlots, max(0, pairedCalls-workload.toolCalls))
	}
	localLabels := historySampleLocalToolLabels(run, seed, workload.toolCalls+localCalls, localCalls)
	nonShell := localCalls - localLabels.shell
	if success && !shortToolLoop {
		// The short-workload fit already budgets all paired calls. Elsewhere,
		// bound the augmentation at the 26-session cohort's paired-root p95;
		// the base workload can still emit its existing extremes.
		const augmentedPairedLimit = 45
		limit := min(toolSlots, augmentedPairedLimit-workload.toolCalls) - localLabels.shell
		nonShell = historyNonShellCapacity(run, seed, localLabels.shell, nonShell, limit)
		localCalls = localLabels.shell + nonShell
		localLabels.remaining = localCalls
	}
	shellFailures := historySampleShellFailures(run, seed, localLabels.shell)
	fileReadLabels := historySampleFileReadLabels(run, seed, nonShell)
	delegation := historyPlanDelegation(run, seed, requests, workload.toolCalls, idle.between)
	blockedEgress := historyPlanBlockedEgress(run, seed, requests, workload.toolCalls, serialize)
	var requestNumber, cumulativeWeight, allocatedAIC, tools, usedToolSlots, emittedLocal int
	for turn := 1; turn <= slots; turn++ {
		plan := workload.turns[turn-1]
		for requestNumber < plan.throughRequest {
			request := workload.requests[requestNumber]
			requestNumber++
			elapsed += request.latency
			// Round cumulative shares so the emitted request costs sum to
			// exactly the sampled total at the event's four-decimal precision.
			cumulativeWeight += request.priceWeight
			nextAIC := int((int64(totalAIC)*int64(cumulativeWeight) + int64(workload.priceWeight/2)) / int64(workload.priceWeight))
			aic := float64(nextAIC-allocatedAIC) / historyAICUnits
			allocatedAIC = nextAIC
			if route.routed {
				event("firewall.model_routing", "firewall",
					`{"schema":"model-routing/v0.28.70","stage":"request","provider":%q,"selectedModel":%q,"selectedEffort":%q,"requestId":"%s-%d","routed":"as_selected","deviations":[],"requestedModel":%q,"requestedEffort":%q,"outcome":"completed","status":200}`,
					engine.provider, engine.model, route.effort, sessionID, requestNumber, engine.model, route.effort)
			}
			cacheRead, cacheWrite, reasoning := historyCacheUsage(run, requestNumber, request.input, request.output)
			input := request.input
			if success {
				input = freshInput[requestNumber-1]
				if requestNumber == 1 {
					cacheRead, cacheWrite = firstCacheRead, firstCacheWrite
				} else {
					cacheRead = cacheReads[requestNumber-1]
					cacheWrite = historyCacheWrite(run, seed, cacheWrites, requestNumber, cacheRead, input)
				}
			}
			event("firewall.token_usage", "firewall",
				`{"requestId":"%s-%d","provider":%q,"model":%q,"status":200,"durationMs":%d,"aic":%.4f,"usage":{"inputTokens":%d,"outputTokens":%d,"cacheReadInputTokens":%d,"cacheCreationInputTokens":%d,"reasoningOutputTokens":%d}}`,
				sessionID, requestNumber, engine.provider, engine.model, request.latency, aic, input, request.output, cacheRead, cacheWrite, reasoning)
		}
		if code, message, warned := historySteering(run, seed, turn, slots); warned {
			event("firewall.steering", "firewall", `{"code":"%s","status":"%s","message":%q}`, code, code, message)
		}
		if plan.tool == "" {
			continue
		}
		// Allocate the sampled inter-call budget at tool boundaries without
		// changing any request or tool duration. Cumulative shares avoid loss
		// from rounding individual gaps.
		tools++
		nextToolStart := elapsed + historyInterToolGap(idle.between, workload.toolCalls, tools)
		if tools == delegation.boundary {
			delegation.emit(run, &elapsed, event)
		}
		elapsed = nextToolStart
		duration, size := plan.toolDuration, plan.size
		if localCalls > 0 {
			// Divide the existing tool window; keep the request clock, total
			// tool time and publication clock unchanged. Local calls have no
			// corresponding GitHub/MCP or firewall observation.
			usedToolSlots += duration - 1
			nextLocal := localCalls * usedToolSlots / toolSlots
			inWindow := nextLocal - emittedLocal
			for i := 1; i <= inWindow; i++ {
				localID := emittedLocal + i
				span := duration*i/(inWindow+1) - duration*(i-1)/(inWindow+1)
				label := localLabels.next()
				if label == historyOtherLocal {
					label = fileReadLabels.next()
				}
				failed := label == historyShellTool && shellFailures.next()
				event("tool.execution_start", "agent", `{"toolCallId":"synthetic-local-%d","toolName":"%s"}`, localID, label)
				elapsed += span
				event("tool.execution_complete", "agent", `{"toolCallId":"synthetic-local-%d","success":%t,"durationMs":%d}`, localID, !failed, span)
			}
			duration -= duration * inWindow / (inWindow + 1)
			emittedLocal = nextLocal
		}
		id := "synthetic-call-" + strconv.Itoa(turn)
		event("tool.execution_start", "agent", `{"toolCallId":"%s","toolName":"%s"}`, id, plan.tool)
		elapsed += duration
		event("firewall.http_access", "firewall", `{"host":"api.github.com","method":"GET","status":200,"bytes":%d,"durationMs":%d}`, size, duration)
		for host := blockedEgress.next(tools); host != ""; host = blockedEgress.next(tools) {
			event("firewall.http_access", "firewall", `{"host":"%s","method":"CONNECT","status":403,"decision":"TCP_DENIED:HIER_NONE","bytes":0,"durationMs":%d}`, host, plan.blockedDuration)
		}
		// A failed session ends on the tool error that stopped the agent,
		// as the enterprise simulator models: GitHub returned an MCP error
		// result over a successful HTTP exchange. No random draw is consumed,
		// so every other sampled stream stays unchanged.
		callStatus := "success"
		if *run.Conclusion == "failure" && tools == workload.toolCalls {
			callStatus = "error"
		}
		event("mcp.tool_call", "mcp", `{"serverName":"github","toolName":"%s","toolCallId":"%s","status":"%s","durationMs":%d,"inputSize":%d,"outputSize":%d}`, plan.tool, id, callStatus, duration, plan.inputSize, size)
		event("tool.execution_complete", "agent", `{"toolCallId":"%s","success":%t}`, id, callStatus == "success")
	}
	elapsed += idle.wrapup
	if route.routed {
		// The collector compares the routed main requests with the cost of a
		// named baseline model and records which usage sources it read.
		eventIn("conclusion", "model.baseline_estimate", "collector",
			`{"estimated":true,"baselineModel":"synthetic-baseline-model","aic":%.4f,"mainRequests":%d,"pricedRequests":%d,"unpricedRequests":0,"unattributedRequests":0,"complete":true}`,
			float64(totalAIC)*1.6/historyAICUnits, requests, requests)
		eventIn("agent", "session.collection", "collector",
			`{"sources":[{"component":"firewall","phase":"agent","path":"sandbox/firewall/logs/api-proxy-logs/token-usage.jsonl","events":%d}]}`, requests)
	}
	kind := historySafeOutputKind(run, seed)
	if kind == "create_pull_request" {
		event("safe_output.result", "safe-output", "%s", historySafeOutput(repository, run, kind))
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
	event("session.result", "agent", `{"status":%s,"numTurns":%d,"durationMs":%d,"totalCostUsd":%.6f}`,
		conclusion, historyTurnCount(run, seed, requests), elapsed, float64(workload.priceWeight)/1_000_000)
	event("execution.result", "execution", `{"outcome":%s,"exitCode":%d,"durationMs":%d}`, conclusion, exitCode, elapsed)
	// gh-aw records each job's result in the unified session. The agent job
	// result is the only evidence of the run's agent outcome that routing
	// analytics treat as known, so a synthetic session must carry it as a real
	// one does.
	event("workflow.job_result", "workflow", `{"jobId":"agent","result":%s,"durationMs":%d}`, conclusion, elapsed)
	if verdict, ok := historyDetection(run, seed); ok {
		eventIn("detection", "detection.result", "detection", "%s", verdict)
	}
	if kind == "create_issue" {
		elapsed = int(timing.issue.Sub(base).Milliseconds())
		eventIn("safe_outputs", "safe_output.result", "safe-output", "%s", historySafeOutput(repository, run, kind))
	}
	if usage != nil && err == nil {
		out, err = usage.appendThrough(out, time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC))
	}
	if err != nil {
		return nil, historySessionTiming{}, err
	}
	return out, timing, nil
}
