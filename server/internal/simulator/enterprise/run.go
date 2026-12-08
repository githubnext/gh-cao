package enterprise

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

type tokenUsage struct {
	Input      float64 `json:"total_input_tokens"`
	Output     float64 `json:"total_output_tokens"`
	CacheRead  float64 `json:"total_cache_read_tokens"`
	CacheWrite float64 `json:"total_cache_write_tokens"`
	Reasoning  float64 `json:"total_reasoning_tokens"`
	AIC        float64 `json:"total_aic"`
}

type issueStatus struct {
	State       string  `json:"state"`
	Closed      bool    `json:"closed"`
	StateReason *string `json:"state_reason"`
	ClosedAt    *string `json:"closed_at"`
	ObservedAt  string  `json:"observed_at"`
}

// SafeOutput is a synthesized safe-output delivery observation.
type SafeOutput struct {
	Type        string      `json:"type"`
	Repo        string      `json:"repo"`
	Number      int         `json:"number"`
	URL         string      `json:"url"`
	Timestamp   string      `json:"timestamp"`
	IssueStatus issueStatus `json:"github_issue_status"`
}

type toolCall struct {
	ID         string  `json:"tool_call_id"`
	Server     string  `json:"server_name"`
	Tool       string  `json:"tool_name"`
	Timestamp  string  `json:"timestamp"`
	Status     string  `json:"status"`
	InputSize  float64 `json:"input_size"`
	OutputSize float64 `json:"output_size"`
}

type skillActivation struct {
	Name        string  `json:"name"`
	Source      string  `json:"source"`
	Timestamp   string  `json:"timestamp"`
	Invocations float64 `json:"invocation_count"`
	Failed      int     `json:"failed_count"`
	Status      string  `json:"status"`
}

type domainCounts struct {
	Host    string
	Allowed float64
	Blocked float64
}

// domainRequests preserves firewall host order, which drives session event order.
type domainRequests []domainCounts

func (requests domainRequests) MarshalJSON() ([]byte, error) {
	var buffer bytes.Buffer
	buffer.WriteByte('{')
	for index, entry := range requests {
		if index > 0 {
			buffer.WriteByte(',')
		}
		host, err := json.Marshal(entry.Host)
		if err != nil {
			return nil, err
		}
		buffer.Write(host)
		fmt.Fprintf(&buffer, `:{"allowed":%s,"blocked":%s}`, formatNumber(entry.Allowed), formatNumber(entry.Blocked))
	}
	buffer.WriteByte('}')
	return buffer.Bytes(), nil
}

type frictionTokens struct {
	Input  float64 `json:"input"`
	Output float64 `json:"output"`
	Total  float64 `json:"total"`
}

type frictionCost struct {
	AIC       float64        `json:"aic"`
	Tokens    frictionTokens `json:"tokens"`
	Turns     float64        `json:"turns"`
	ToolCalls float64        `json:"tool_calls"`
	LatencyMs float64        `json:"latency_ms"`
}

type friction struct {
	MeasurementState      string       `json:"measurement_state"`
	CanonicalUnit         string       `json:"canonical_unit"`
	Sources               []string     `json:"sources"`
	TotalEvents           float64      `json:"total_events"`
	TotalOccurrences      float64      `json:"total_occurrences"`
	CountedOccurrences    float64      `json:"counted_occurrences"`
	SuppressedOccurrences float64      `json:"suppressed_occurrences"`
	LinkedInvocations     float64      `json:"linked_invocations"`
	Unattributed          float64      `json:"unattributed_occurrences"`
	Cost                  frictionCost `json:"cost"`
	TotalRunAIC           float64      `json:"total_run_aic"`
	Ratio                 float64      `json:"friction_ratio"`
}

type graderResult struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Source          string  `json:"source"`
	Value           float64 `json:"value"`
	Status          string  `json:"status"`
	Passed          bool    `json:"passed"`
	Unit            string  `json:"unit"`
	Direction       string  `json:"direction"`
	Threshold       float64 `json:"threshold"`
	Timestamp       string  `json:"timestamp"`
	Included        bool    `json:"included"`
	EvaluatorDigest string  `json:"evaluatorDigest"`
	ExperimentID    string  `json:"experimentId"`
	Variant         string  `json:"variant"`
}

type evalResult struct {
	ID           string `json:"id"`
	Answer       string `json:"answer"`
	RunID        string `json:"runId"`
	Timestamp    string `json:"timestamp"`
	ExperimentID string `json:"experimentId"`
	Variant      string `json:"variant"`
}

type finding struct {
	Title     string `json:"title"`
	Severity  string `json:"severity"`
	Timestamp string `json:"timestamp"`
}

type recommendation struct {
	Action   string `json:"action"`
	Priority string `json:"priority"`
}

type noop struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

// Run is one synthesized gh-aw audit run in the production collector shape.
type Run struct {
	ID             int        `json:"run_id"`
	Attempt        string     `json:"run_attempt"`
	Organization   string     `json:"organization"`
	Repository     string     `json:"repository"`
	WorkflowName   string     `json:"workflow_name"`
	WorkflowPath   string     `json:"workflow_path"`
	DisplayTitle   string     `json:"display_title"`
	Event          string     `json:"event"`
	Status         string     `json:"status"`
	Conclusion     *string    `json:"conclusion"`
	Classification string     `json:"classification"`
	CreatedAt      string     `json:"created_at"`
	StartedAt      string     `json:"started_at"`
	UpdatedAt      string     `json:"updated_at"`
	Branch         string     `json:"branch"`
	HeadSHA        string     `json:"head_sha"`
	URL            string     `json:"url"`
	RolloutMode    string     `json:"rollout_mode"`
	Duration       string     `json:"duration"`
	ActionMinutes  float64    `json:"action_minutes"`
	Engine         string     `json:"engine"`
	EngineID       string     `json:"engine_id"`
	AgentID        string     `json:"agent_id"`
	AgentVersion   string     `json:"agent_version"`
	EngineVersion  string     `json:"engine_version"`
	GhAwVersion    string     `json:"gh_aw_version"`
	AgentRuntime   string     `json:"agent_runtime"`
	Model          string     `json:"model"`
	ModelID        string     `json:"model_id"`
	RequestedModel string     `json:"requested_model"`
	ResolvedModel  string     `json:"resolved_model"`
	Firewall       string     `json:"firewall_version"`
	Gateway        string     `json:"gateway_version"`
	Tokens         tokenUsage `json:"token_usage_summary"`
	APICalls       float64    `json:"github_api_calls"`
	SafeItems      int        `json:"safe_items_count"`
	ErrorCount     int        `json:"error_count"`
	FailureKind    string     `json:"failure_kind,omitempty"`
	FailureJob     string     `json:"failure_job,omitempty"`
	FailureStep    string     `json:"failure_step,omitempty"`
	FailureMessage string     `json:"failure_message,omitempty"`
	MCPToolUsage   struct {
		ToolCalls []toolCall `json:"tool_calls"`
	} `json:"mcp_tool_usage"`
	Skills           []skillActivation `json:"skill_activations"`
	FirewallAnalysis struct {
		Requests domainRequests `json:"requests_by_domain"`
	} `json:"firewall_analysis"`
	SafeOutputs []SafeOutput `json:"safe_outputs"`
	Audit       struct {
		KeyFindings     []finding        `json:"key_findings"`
		Recommendations []recommendation `json:"recommendations"`
		Noops           []noop           `json:"noops"`
	} `json:"audit"`
	Friction    friction `json:"friction"`
	Experiments struct {
		Assignments map[string]string `json:"assignments"`
	} `json:"experiments"`
	Graders struct {
		Results []graderResult `json:"results"`
	} `json:"graders"`
	Evals []evalResult `json:"evals"`
	// Session is the run's aw_session.jsonl document for production parsing.
	Session string `json:"-"`
}

type runInput struct {
	repository     string
	workflow       workflow
	workflowIndex  int
	runID          int
	day, ordinal   int
	now            float64
	profile        profile
	coverageDomain string
}

func runSample(in runInput) Run {
	repository, definition, profile, now, day := in.repository, in.workflow, in.profile, in.now, in.day
	sample := distributionFor(fmt.Sprintf("%s:%s:%d:%d", repository, definition.ID, day, in.ordinal))
	candidate := sample.random() < 0.5
	complexity := math.Min(12, math.Max(0.15, sample.lognormal(profile.complexity, 0.8)))
	incident := day == 5 || day == 6
	incidentScale := 1.0
	if incident {
		incidentScale = 2.5
	}
	actionRequired, pendingWeight := 0.0, 0.0
	if day < 3 {
		actionRequired = 0.06
	}
	if day == 0 {
		pendingWeight = 0.12
	}
	outcome := weighted(sample, []choice[string]{
		{"success", 1 - profile.failureRate*incidentScale},
		{"failure", profile.failureRate * incidentScale},
		{"timed_out", 0.012 * complexity}, {"cancelled", 0.025},
		{"action_required", actionRequired},
		{"pending", pendingWeight},
	})
	pending := outcome == "pending"
	approvalRequired := outcome == "action_required"
	failed := outcome == "failure" || outcome == "timed_out"
	successful := outcome == "success"
	models := []choice[string]{{"gpt-5.3-codex", 0.2}, {"claude-sonnet-5.5", 0.3}, {"claude-haiku-5.5", 0.5}}
	if complexity > 1.5 {
		models = []choice[string]{{"gpt-5.3-codex", 0.6}, {"claude-sonnet-5.5", 0.35}, {"claude-haiku-5.5", 0.05}}
	}
	model := weighted(sample, models)
	durationMedian := 260 * complexity
	if candidate {
		durationMedian *= 0.85
	}
	if failed {
		durationMedian *= 1.6
	}
	plannedDuration := round(math.Min(7200, math.Max(15, sample.lognormal(durationMedian, 0.5))))
	today := math.Floor(now/dayMs) * dayMs
	dayStart := today - float64(day)*dayMs
	availableTime := dayMs
	if day == 0 {
		availableTime = now - today
	}
	latestHour := math.Max(0, availableTime-plannedDuration*1000) / 3_600_000
	var hour float64
	if latestHour > 8 && sample.random() < 0.8 {
		hour = 8 + sample.random()*(math.Min(19, latestHour)-8)
	} else {
		hour = sample.random() * latestHour
	}
	var start float64
	if pending {
		start = now - round(sample.random()*plannedDuration*800)
	} else {
		start = dayStart + round(hour*3_600_000)
	}
	durationSeconds := (now - start) / 1000
	if !pending {
		durationSeconds = math.Min(plannedDuration, durationSeconds)
	}
	startedAt := isoTime(start)
	completedMs := math.Floor(start + durationSeconds*1000)
	completedAt := isoTime(completedMs)
	input := round(sample.lognormal(8500*complexity, 0.35))
	output := round(sample.lognormal(900*complexity, 0.45))
	cacheRead := round(input * (1.5 + sample.random()*5))
	cacheWrite := round(input * (1 + sample.random()*2))
	// Illustrative model-relative prices, not a quotation of provider billing.
	price := map[string]float64{"gpt-5.3-codex": 1.4, "claude-sonnet-5.5": 1, "claude-haiku-5.5": 0.3}[model]
	aic := fixed((input+cacheRead*0.1+cacheWrite*1.25+output*4)/6000*price, 4)
	tokens := tokenUsage{Input: input, Output: output, CacheRead: cacheRead, CacheWrite: cacheWrite,
		Reasoning: round(output * sample.random() * 0.6), AIC: aic}
	outputCount := 0
	if successful && sample.random() < profile.outputRate {
		outputCount = int(math.Min(8, float64(1+sample.poisson(profile.batchSize))))
	}
	observedAt := isoTime(now)
	safeOutputs := make([]SafeOutput, 0, outputCount)
	for index := range outputCount {
		pullRequest := sample.random() < profile.pullRequestRate
		resolutionScale := 1.0
		if pullRequest {
			resolutionScale = 0.7
		}
		resolutionHours := sample.lognormal(profile.resolutionDays*24*resolutionScale, 1)
		closed := resolutionHours*3_600_000 < now-completedMs
		number := in.runID*100 + index + 1
		kind, path := "create_issue", "issues"
		if pullRequest {
			kind, path = "create_pull_request", "pull"
		}
		status := issueStatus{State: "open", ObservedAt: observedAt}
		if closed {
			reason, closedAt := "completed", isoTime(completedMs+resolutionHours*3_600_000)
			status = issueStatus{State: "closed", Closed: true, StateReason: &reason, ClosedAt: &closedAt, ObservedAt: observedAt}
		}
		safeOutputs = append(safeOutputs, SafeOutput{Type: kind, Repo: repository, Number: number,
			URL: fmt.Sprintf("https://github.com/%s/%s/%d", repository, path, number), Timestamp: completedAt, IssueStatus: status})
	}
	mode := "review"
	if sample.random() < 0.7 {
		mode = "live"
	}
	apiCalls := math.Max(2, float64(sample.poisson(3*complexity)))
	blockedRate := 0.06
	if incident {
		blockedRate = 0.18
	}
	blocked := sample.random() < blockedRate || in.coverageDomain != ""
	blockedDomain := in.coverageDomain
	if blockedDomain == "" {
		blockedDomain = blockedDomains[in.runID%len(blockedDomains)]
	}
	failureScale := 1.0
	if failed {
		failureScale = 3
	}
	frictionEvents := float64(sample.poisson(1 + complexity*failureScale))
	frictionRatio := 0.0
	if frictionEvents > 0 {
		median := 0.045
		if failed {
			median = 0.22
		}
		frictionRatio = math.Min(0.7, sample.lognormal(median, 0.65))
	}
	qualityMedian := 0.9
	if failed {
		qualityMedian = 0.58
	}
	quality := fixed(math.Min(0.99, math.Max(0.2, sample.lognormal(qualityMedian, 0.09))), 3)
	passed := quality >= 0.8
	failureKind := "timeout"
	if outcome != "timed_out" {
		rateLimit := 0.15
		if incident {
			rateLimit = 0.4
		}
		failureKind = weighted(sample, []choice[string]{{"tool_error", 0.5}, {"rate_limit", rateLimit}, {"validation_error", 0.25}})
	}
	toolCount := int(math.Min(24, float64(sample.poisson(4*complexity*profile.toolIntensity))))
	orchestrator, worker := definition.Role == "orchestrator", definition.Role == "worker"
	pick := func(condition bool, yes, no float64) float64 {
		if condition {
			return yes
		}
		return no
	}
	toolChoices := make([]choice[mcpTool], 0, 5+len(observedMcpTools))
	toolChoices = append(toolChoices, []choice[mcpTool]{
		{mcpTool{"github", "get_file_contents"}, 3},
		{mcpTool{"github", "list_issues"}, pick(orchestrator, 4, 1)},
		{mcpTool{"github", "search_code"}, pick(definition.ID == "security-review", 5, 2)},
		{mcpTool{"github", "pull_request_read"}, pick(worker, 3, 1)},
		{mcpTool{"bash", "bash"}, pick(worker, 4, 1)},
	}...)
	for _, tool := range observedMcpTools {
		toolChoices = append(toolChoices, choice[mcpTool]{tool, 0.5})
	}
	toolCalls := make([]toolCall, 0, toolCount)
	githubCalls := 0.0
	for index := range toolCount {
		tool := weighted(sample, toolChoices)
		status := "success"
		if failed && index == 0 {
			status = "failure"
		}
		call := toolCall{ID: fmt.Sprintf("sample-tool-%d-%d", in.runID, index), Server: tool.server, Tool: tool.tool,
			Timestamp: isoTime(start + durationSeconds*1000*float64(index+1)/float64(toolCount+1)), Status: status}
		call.InputSize = round(sample.lognormal(100*complexity, 0.4))
		call.OutputSize = round(sample.lognormal(1000*complexity, 0.7))
		if tool.server == "github" {
			githubCalls++
		}
		toolCalls = append(toolCalls, call)
	}
	apiCalls = math.Max(apiCalls, githubCalls)
	var approved domainRequests
	for _, domain := range approvedDomains {
		allowed := float64(sample.poisson(domain.weight * math.Min(3, complexity)))
		if allowed > 0 {
			approved = append(approved, domainCounts{Host: domain.value, Allowed: allowed})
		}
	}
	var skillNames []string
	for _, name := range []string{definition.ID, "test-validation"} {
		if sample.random() < profile.skillRate {
			skillNames = append(skillNames, name)
		}
	}
	skills := make([]skillActivation, 0, len(skillNames))
	for _, name := range skillNames {
		skill := skillActivation{Name: name, Source: "repository", Timestamp: startedAt,
			Invocations: math.Min(5, float64(1+sample.poisson(complexity))), Status: "invoked"}
		if failed {
			skill.Failed, skill.Status = 1, "failed"
		}
		skills = append(skills, skill)
	}
	variant := "baseline"
	if candidate {
		variant = "focused"
	}
	run := Run{
		ID: in.runID, Attempt: "1", Organization: owner, Repository: repository,
		WorkflowName: definition.Name, WorkflowPath: ".github/workflows/" + definition.ID + ".md",
		Event: "schedule", Status: "completed", Classification: outcome,
		CreatedAt: startedAt, StartedAt: startedAt, UpdatedAt: completedAt,
		Branch: "main", HeadSHA: digest(fmt.Sprintf("%s:%d", repository, in.runID))[:40],
		URL:         fmt.Sprintf("https://github.com/%s/actions/runs/%d", repository, in.runID),
		RolloutMode: mode, Duration: formatNumber(durationSeconds) + "s", ActionMinutes: durationSeconds / 60,
		Engine: "Copilot", EngineID: "copilot", AgentID: "copilot", AgentVersion: "1.0.106",
		EngineVersion: "1.0.106", GhAwVersion: "1.2.2", AgentRuntime: "actions",
		Model: model, ModelID: model, RequestedModel: "auto", ResolvedModel: model,
		Firewall: "0.9.0", Gateway: "0.8.0", Tokens: tokens, APICalls: apiCalls, SafeItems: len(safeOutputs),
		Skills: skills, SafeOutputs: safeOutputs,
	}
	if worker {
		run.DisplayTitle = fmt.Sprintf("Synthetic %s · %s · %s", definition.Name, repository, mode)
		run.Event = "workflow_dispatch"
	} else {
		run.DisplayTitle = fmt.Sprintf("Synthetic %s: %s", definition.Name, definition.Goal)
	}
	if pending {
		run.Status = "in_progress"
	} else {
		conclusion := outcome
		run.Conclusion = &conclusion
	}
	if failed {
		run.ErrorCount = 1
		run.FailureKind, run.FailureJob, run.FailureStep = failureKind, "agent", definition.Name
		run.FailureMessage = fmt.Sprintf("Synthetic %s interrupted by %s.", definition.Name, strings.ReplaceAll(failureKind, "_", " "))
	}
	run.MCPToolUsage.ToolCalls = toolCalls
	registryMean := 2.0
	if in.workflowIndex == 0 {
		registryMean = 12
	}
	requests := domainRequests{
		{Host: "api.github.com", Allowed: apiCalls},
		{Host: "registry.npmjs.org", Allowed: float64(sample.poisson(registryMean))},
	}
	requests = append(requests, approved...)
	if blocked {
		requests = append(requests, domainCounts{Host: blockedDomain, Blocked: float64(1 + sample.poisson(1))})
	}
	run.FirewallAnalysis.Requests = requests
	run.Audit.KeyFindings = []finding{}
	run.Audit.Recommendations = []recommendation{}
	run.Audit.Noops = []noop{}
	if failed {
		run.Audit.KeyFindings = []finding{{"Synthetic package access needs review", "warning", completedAt}}
	}
	if frictionRatio > 0.1 {
		run.Audit.Recommendations = []recommendation{{"Reduce repeated metadata requests with one bounded batch", "medium"}}
	}
	if successful && outputCount == 0 {
		run.Audit.Noops = []noop{{"Repository already meets the synthetic baseline", "success"}}
	}
	frictionAIC := 0.0
	if frictionEvents > 0 {
		frictionAIC = aic * frictionRatio
	}
	frictionInput, frictionOutput := round(input*frictionRatio), round(output*frictionRatio)
	run.Friction = friction{
		MeasurementState: "measured", CanonicalUnit: "aic", Sources: []string{"agent"}, TotalEvents: frictionEvents,
		TotalOccurrences: frictionEvents, CountedOccurrences: frictionEvents, LinkedInvocations: frictionEvents,
		Cost: frictionCost{AIC: frictionAIC, Tokens: frictionTokens{frictionInput, frictionOutput, frictionInput + frictionOutput},
			Turns: frictionEvents, ToolCalls: frictionEvents, LatencyMs: round(durationSeconds * 1000 * frictionRatio)},
		TotalRunAIC: aic, Ratio: frictionRatio,
	}
	run.Experiments.Assignments = map[string]string{"review-strategy": variant}
	grade := graderResult{ID: "change-quality", Name: "Change quality", Source: "workflow", Value: quality,
		Status: "fail", Passed: passed, Unit: "ratio", Direction: "higher_is_better", Threshold: 0.8,
		Timestamp: completedAt, Included: true, EvaluatorDigest: digest("synthetic-quality-v1"),
		ExperimentID: "review-strategy", Variant: variant}
	answer := "NO"
	if passed {
		grade.Status, answer = "pass", "YES"
	}
	run.Graders.Results = []graderResult{grade}
	run.Evals = []evalResult{{ID: "behavior-preserved", Answer: answer, RunID: fmt.Sprint(in.runID),
		Timestamp: completedAt, ExperimentID: "review-strategy", Variant: variant}}
	if pending || approvalRequired || outcome == "cancelled" || outcome == "timed_out" {
		run.SafeOutputs = []SafeOutput{}
		run.SafeItems = 0
		run.Graders.Results = []graderResult{}
		run.Evals = []evalResult{}
	} else if sample.random() >= profile.evaluationRate {
		run.Graders.Results = []graderResult{}
		run.Evals = []evalResult{}
	}
	if approvalRequired {
		run.Tokens = tokenUsage{}
		run.MCPToolUsage.ToolCalls = []toolCall{}
		run.Skills = []skillActivation{}
		run.FirewallAnalysis.Requests = domainRequests{}
		run.APICalls = 0
		run.Friction.TotalEvents, run.Friction.TotalOccurrences, run.Friction.CountedOccurrences = 0, 0, 0
		run.Friction.LinkedInvocations, run.Friction.TotalRunAIC, run.Friction.Ratio = 0, 0, 0
		run.Friction.Cost = frictionCost{}
	}
	run.Session = sessionDocument(&run, distributionFor(fmt.Sprintf("%s:%d:session", repository, in.runID)), complexity)
	return run
}
