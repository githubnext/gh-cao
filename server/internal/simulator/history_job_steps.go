package simulator

import (
	"math"
	"math/rand/v2"
	"time"
)

// historyJobStep is one runner step of the agent job. A zero cvPercent draws an
// exponential duration (sub-second to second steps); otherwise the duration is
// log-normal with that coefficient of variation. maxMs bounds the draw.
type historyJobStep struct {
	name      string
	cohort    uint8 // 0 in every inventory, 1 or 2 only in that workflow shape
	meanMs    int
	cvPercent int
	maxMs     int
	skipped   bool
}

const (
	historyAgentExecuteStep = "Execute GitHub Copilot CLI"
	historyJobPostSteps     = 5 // post-run steps ending with "Complete job"
)

// Per-step mean durations and spread were fitted from the Actions job
// inventories of 43 completed Copilot agent jobs from one public gh-aw
// upstream, 2026-12-21 04:38-09:22 UTC. The mean of second-resolution
// start/end differences is unbiased for the true mean, so the continuous
// draws below reproduce the observed second-quantized clocks after the
// timestamps are truncated. Step names are the compiler's fixed vocabulary; the
// two real workflow shapes (22 with PR data prefetch, 21 with the Node.js SDK,
// integrity filters and PR diff prefetch) share every other step.
// Pairwise correlations between heavy steps were within +/-0.3 on 43 jobs, so
// steps are drawn independently. The agent step takes the session window.
var historyAgentJobSteps = [...]historyJobStep{
	{"Set up job", 0, 1791, 62, 9000, false},
	{"Checkout actions folder", 0, 5093, 55, 11000, false},
	{"Setup Scripts", 0, 7279, 12, 11000, false},
	{"Set runtime paths", 0, 70, 0, 2000, false},
	{"Mask OTLP telemetry headers", 0, 0, 0, 0, false},
	{"Checkout repository (gh-aw default)", 0, 16186, 24, 32000, false},
	{"Initialize agent execution evidence", 0, 0, 0, 0, false},
	{"Create gh-aw temp directory", 0, 0, 0, 0, false},
	{"Configure gh CLI for GitHub Enterprise", 0, 70, 0, 2000, false},
	{"Download activation artifact", 0, 1953, 47, 5000, false},
	{"Cache (synthetic-prefetch-v1)", 0, 465, 0, 2000, false},
	{"Cache (synthetic-prefetch-v1)", 0, 0, 0, 0, true},
	{"Configure Git credentials", 0, 70, 0, 2000, false},
	{"Checkout PR branch", 0, 2256, 0, 11000, false},
	{"Install GitHub Copilot CLI", 0, 6860, 76, 28000, false},
	{"Install AWF binary", 0, 2256, 52, 7000, false},
	{"Install GitHub Copilot SDK (Node.js)", 2, 3000, 27, 5000, false},
	{"Determine automatic lockdown mode for GitHub MCP Server", 0, 488, 0, 2000, false},
	{"Parse integrity filter lists", 2, 0, 0, 0, false},
	{"Restore agent config folders from base branch", 0, 395, 0, 2000, false},
	{"Restore inline sub-agents from activation artifact", 0, 47, 0, 2000, false},
	{"Restore inline skills from activation artifact", 0, 47, 0, 2000, false},
	{"Pre-fetch PR data", 1, 2000, 58, 5000, false},
	{"Pre-fetch PR diff and review comments", 2, 1333, 85, 5000, false},
	{"Download container images", 0, 16628, 18, 25000, false},
	{"Prepare Safe Outputs Directories", 0, 70, 0, 2000, false},
	{"Generate Safe Outputs Config", 0, 23, 0, 2000, false},
	{"Generate Safe Outputs Tools", 0, 93, 0, 2000, false},
	{"Start MCP Gateway", 0, 11651, 25, 22000, false},
	{"Mount MCP servers as CLIs", 0, 116, 0, 2000, false},
	{"Record checkouts for threat detection", 0, 163, 0, 2000, false},
	{"Clean credentials", 0, 0, 0, 0, false},
	{"Audit pre-agent workspace", 0, 47, 0, 2000, false},
	{"Prepare model-routing conversation", 0, 116, 0, 2000, false},
	{"Start CLI Proxy", 0, 1535, 32, 3000, false},
	{"Install trusted system prompt skills", 0, 0, 0, 0, false},
	{"Execute GitHub Copilot CLI", 0, 0, 0, 0, false},
	{"Verify and clean trusted system prompt skills", 0, 70, 0, 2000, false},
	{"Stop CLI Proxy", 0, 209, 0, 2000, false},
	{"Detect agent errors", 0, 140, 0, 2000, false},
	{"Configure Git credentials", 0, 70, 0, 2000, false},
	{"Copy Copilot session state files to logs", 0, 23, 0, 2000, false},
	{"Stop MCP Gateway", 0, 1023, 15, 3000, false},
	{"Redact secrets in logs", 0, 1070, 89, 7000, false},
	{"Validate recovery envelopes before upload", 0, 186, 0, 2000, false},
	{"Append agent step summary", 0, 23, 0, 2000, false},
	{"Copy Safe Outputs", 0, 23, 0, 2000, false},
	{"Ingest agent output", 0, 349, 0, 2000, false},
	{"Parse agent logs for step summary", 0, 930, 67, 3000, false},
	{"Parse MCP Gateway logs for step summary", 0, 140, 0, 2000, false},
	{"Print firewall logs", 0, 628, 0, 2000, false},
	{"Parse token usage for step summary", 0, 233, 0, 2000, false},
	{"Print AWF reflect summary", 0, 163, 0, 2000, false},
	{"Generate observability summary", 0, 23, 0, 2000, false},
	{"Write agent output placeholder if missing", 0, 47, 0, 2000, false},
	{"Emit OTLP job conclusion before artifacts", 0, 1000, 37, 3000, false},
	{"Validate recovery envelopes before upload", 0, 233, 0, 2000, false},
	{"Upload agent output fallback artifact", 0, 1186, 42, 3000, false},
	{"Upload agent artifacts", 0, 1581, 39, 4000, false},
	{"Post Cache (synthetic-prefetch-v1)", 0, 721, 0, 2000, false},
	{"Post Checkout repository (gh-aw default)", 0, 233, 0, 2000, false},
	{"Post Setup Scripts", 0, 116, 0, 2000, false},
	{"Post Checkout actions folder", 0, 233, 0, 2000, false},
	{"Complete job", 0, 23, 0, 2000, false},
}

// historyJobMinSetup is half the shortest observed pre-agent setup (63 s).
// Issue-publishing runs with almost no slack before the session keep an
// unmodeled inventory rather than an implausibly compressed setup.
const historyJobMinSetup = 30 * time.Second

const historyJobShapeOneShare = 22.0 / 43 // PR data prefetch shape; the rest use shape two.

// Whole-second empirical quantiles (p0/p5/p25/p50/p75/p95/p100 in ms) from the
// same 43 jobs: job creation to start, start to first step, and last step to
// job completion.
var (
	historyJobQueueMs  = [7]int{5000, 5000, 6000, 6000, 7000, 18000, 22000}
	historyJobPickupMs = [7]int{0, 0, 1000, 1000, 1000, 2000, 2000}
	historyJobTailMs   = [7]int{1000, 1000, 2000, 3000, 4000, 6000, 8000}
)

// historyJobStartupLagMs holds the empirical quantiles (p0/p5/p25/p50/p75/p95/
// p100 in ms) of the time from the start of the engine execution step to the
// first session event (session.start or session.init). Fitted from 30
// successful agent attempts of one public gh-aw upstream across four engines,
// 2027-01-01 07:00-10:00 UTC; the whole-second step clock truncates its start,
// so half a second is removed from each observed gap (24.4 to 43.2 s; p50
// 28.5 s; split-half KS 0.20). The harness boots the firewall, MCP gateway and
// agent container inside this step before the first session event.
var historyJobStartupLagMs = [7]int{23900, 24300, 25400, 28000, 32300, 41500, 42700}

// historyJobWindow is the agent job clock and step inventory of a successful
// attempt. Times keep millisecond precision; the API truncates them to the
// second resolution of Actions.
type historyJobWindow struct {
	created, started, completed time.Time
	// startupLag is the time from the start of the execution step to the
	// session start, which the step clock absorbs.
	startupLag time.Duration
	steps      []historyJobStepClock
}

type historyJobStepClock struct {
	number         int
	name           string
	skipped        bool
	started, ended time.Time
}

func historyDrawStep(rng *rand.Rand, step historyJobStep) time.Duration {
	if step.meanMs == 0 || step.maxMs == 0 {
		return 0
	}
	mean := float64(step.meanMs)
	var millis float64
	if step.cvPercent == 0 {
		millis = -mean * math.Log(1-rng.Float64())
	} else {
		cv := float64(step.cvPercent) / 100
		sigma2 := math.Log(1 + cv*cv)
		millis = math.Exp(math.Log(mean) - sigma2/2 + math.Sqrt(sigma2)*rng.NormFloat64())
	}
	return time.Duration(min(millis, float64(step.maxMs))) * time.Millisecond
}

// historyAgentJobWindow places the fitted runner steps around the agent step,
// which keeps the exact session window shared with logs and events. Only
// successful attempts are modeled: setup steps must precede the session, and
// other conclusions start their session at run start. It returns false for
// those attempts, and for the ~2% of successful ones with under 30 s of slack
// before the session, so callers leave steps unmodeled rather than invent them.
func historyAgentJobWindow(run HistoricalRun, seed int64) (historyJobWindow, bool) {
	if run.Conclusion == nil || *run.Conclusion != "success" {
		return historyJobWindow{}, false
	}
	times, err := historySessionClock(run, seed)
	if err != nil {
		return historyJobWindow{}, false
	}
	// A separate stream per attempt keeps every other draw unchanged.
	rng := rand.New(rand.NewPCG(uint64(run.sessionSeed(seed))^0x6a6f6273746570, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	cohort := uint8(2)
	if rng.Float64() < historyJobShapeOneShare {
		cohort = 1
	}
	queue := time.Duration(historyClockQuantile(rng.Float64(), historyJobQueueMs)) * time.Millisecond
	// A separate stream keeps the startup lag from shifting any other draw.
	lagRNG := rand.New(rand.NewPCG(uint64(run.sessionSeed(seed))^0x7374617274756c, uint64(run.ID))) // #nosec G115,G404 -- reproducible simulation, not security.
	lag := time.Duration(historyClockQuantile(lagRNG.Float64(), historyJobStartupLagMs)) * time.Millisecond
	pickup := time.Duration(historyClockQuantile(rng.Float64(), historyJobPickupMs)) * time.Millisecond
	tail := time.Duration(historyClockQuantile(rng.Float64(), historyJobTailMs)) * time.Millisecond
	var inventory []historyJobStep
	var durations []time.Duration
	agent := -1
	for _, step := range historyAgentJobSteps {
		if step.cohort != 0 && step.cohort != cohort {
			continue
		}
		if step.name == historyAgentExecuteStep {
			agent = len(inventory)
		}
		inventory = append(inventory, step)
		durations = append(durations, historyDrawStep(rng, step))
	}
	var before, after time.Duration
	for i, d := range durations {
		if i < agent {
			before += d
		} else if i > agent {
			after += d
		}
	}
	// The existing run model leaves ample time on both sides of the session
	// for most successful runs. Compress proportionally when it does not.
	budgetBefore := times.start.Sub(run.startedAt()) - pickup
	budgetAfter := times.completion.Sub(times.end) - tail
	if budgetBefore < historyJobMinSetup || budgetAfter < historyJobMinSetup {
		return historyJobWindow{}, false
	}
	scale := func(d time.Duration, total, budget time.Duration) time.Duration {
		if total <= budget {
			return d
		}
		return time.Duration(float64(d) * float64(budget) / float64(total))
	}
	// The execution step begins before the session does. Runs with little slack
	// keep the minimum setup, so the lag yields first.
	lag = max(0, min(lag, budgetBefore-historyJobMinSetup))
	budgetBefore -= lag
	window := historyJobWindow{startupLag: lag, steps: make([]historyJobStepClock, len(inventory))}
	agentStart := times.start.Add(-lag)
	cursor := agentStart
	for i := agent - 1; i >= 0; i-- {
		d := scale(durations[i], before, budgetBefore)
		window.steps[i] = historyJobStepClock{name: inventory[i].name, skipped: inventory[i].skipped, started: cursor.Add(-d), ended: cursor}
		cursor = cursor.Add(-d)
	}
	window.started = cursor.Add(-pickup)
	window.created = window.started.Add(-queue)
	if window.created.Before(run.startedAt()) {
		window.created = run.startedAt()
	}
	window.steps[agent] = historyJobStepClock{name: inventory[agent].name, started: agentStart, ended: times.end}
	cursor = times.end
	for i := agent + 1; i < len(inventory); i++ {
		d := scale(durations[i], after, budgetAfter)
		window.steps[i] = historyJobStepClock{name: inventory[i].name, skipped: inventory[i].skipped, started: cursor, ended: cursor.Add(d)}
		cursor = cursor.Add(d)
	}
	window.completed = cursor.Add(tail)
	// GitHub numbers the post-run steps from 2*main-3, after the hidden slots
	// of the main phase (the same offset in every observed job).
	main := len(window.steps) - historyJobPostSteps
	for i := range window.steps {
		window.steps[i].number = i + 1
		if i >= main {
			window.steps[i].number = 2*main - 3 + i - main
		}
	}
	return window, true
}

// jobSteps renders the clocks as Actions job steps with whole-second timestamps.
func (w historyJobWindow) jobSteps() []any {
	steps := make([]any, len(w.steps))
	for i, step := range w.steps {
		conclusion := "success"
		if step.skipped {
			conclusion = "skipped"
		}
		steps[i] = map[string]any{
			"name": step.name, "status": "completed", "conclusion": conclusion, "number": step.number,
			"started_at":   step.started.UTC().Truncate(time.Second).Format(time.RFC3339),
			"completed_at": step.ended.UTC().Truncate(time.Second).Format(time.RFC3339),
		}
	}
	return steps
}
