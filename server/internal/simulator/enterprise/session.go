package enterprise

import (
	"encoding/json"
	"math"
	"sort"
	"strings"
	"time"
)

type provenance struct {
	Phase     string `json:"phase"`
	Component string `json:"component"`
}

type sessionEvent struct {
	Type       string         `json:"type"`
	Data       map[string]any `json:"data"`
	Timestamp  string         `json:"timestamp,omitempty"`
	Provenance provenance     `json:"provenance"`
	at         float64
}

var usageFields = []struct{ event, total string }{
	{"inputTokens", "total_input_tokens"},
	{"outputTokens", "total_output_tokens"},
	{"cacheReadInputTokens", "total_cache_read_tokens"},
	{"cacheCreationInputTokens", "total_cache_write_tokens"},
	{"reasoningOutputTokens", "total_reasoning_tokens"},
}

func (usage tokenUsage) field(name string) float64 {
	switch name {
	case "total_input_tokens":
		return usage.Input
	case "total_output_tokens":
		return usage.Output
	case "total_cache_read_tokens":
		return usage.CacheRead
	case "total_cache_write_tokens":
		return usage.CacheWrite
	default:
		return usage.Reasoning
	}
}

func parseISO(value string) float64 {
	parsed, _ := time.Parse(time.RFC3339Nano, value)
	return float64(parsed.UnixMilli())
}

// split apportions an integer total by weights without losing remainder.
func split(total float64, index int, weights []float64) float64 {
	sum, before := 0.0, 0.0
	for position, weight := range weights {
		sum += weight
		if position < index {
			before += weight
		}
	}
	upper := math.Floor(total * (before + weights[index]) / sum)
	if index == len(weights)-1 {
		upper = total
	}
	return upper - math.Floor(total*before/sum)
}

// sessionDocument renders the aw_session.jsonl document for run. Shapes are
// calibrated against bounded gh-cao usage artifacts; all values are generated.
func sessionDocument(run *Run, sample *distribution, complexity float64) string {
	start := parseISO(run.StartedAt)
	elapsed := parseISO(run.UpdatedAt) - start
	conclusion := ""
	if run.Conclusion != nil {
		conclusion = *run.Conclusion
	}
	pending := run.Status != "completed"
	approval := conclusion == "action_required"
	cancelled := conclusion == "cancelled"
	failed := conclusion == "failure" || conclusion == "timed_out"
	interrupted := pending || cancelled || conclusion == "timed_out"
	runID := formatNumber(float64(run.ID))
	sessionID := "synthetic-session-" + runID
	routed := sample.random() < 0.7
	var events []sessionEvent
	const untimed = -1.0
	emit := func(kind string, data map[string]any, position float64, phase, component string) {
		payload := map[string]any{"runId": runID, "runAttempt": 1}
		for key, value := range data {
			payload[key] = value
		}
		event := sessionEvent{Type: kind, Data: payload, Provenance: provenance{phase, component}, at: start}
		if position != untimed {
			event.at = math.Floor(start + round(elapsed*position))
			event.Timestamp = isoTime(event.at)
		}
		events = append(events, event)
	}
	requestedModel := "medium"
	if routed {
		requestedModel = "auto"
	}
	emit("session.format", map[string]any{"version": 1}, untimed, "conclusion", "collector")
	emit("workflow.info", map[string]any{
		"repository": run.Repository, "engineId": run.EngineID, "agentVersion": run.AgentVersion,
		"cliVersion": run.AgentVersion, "awfVersion": run.Firewall, "mcpgVersion": run.Gateway,
		"requestedModel": requestedModel, "model": run.Model, "modelSelection": map[string]any{"effectiveModel": run.Model},
		"triggerType": run.Event,
	}, 0, "agent", "agent")
	activation := "success"
	if approval {
		activation = "action_required"
	}
	emit("workflow.job_result", map[string]any{"jobId": "activation", "result": activation,
		"durationMs": round(elapsed * 0.08)}, 0.08, "activation", "workflow")
	if !approval {
		agentEnd := 0.7
		if interrupted {
			agentEnd = 1
		}
		turns := int(math.Min(20, math.Max(2, float64(2+sample.poisson(4*complexity)))))
		emit("model.config", map[string]any{"routing": map[string]any{"enabled": routed}}, untimed, "agent", "workflow")
		if !routed {
			emit("model.resolution", map[string]any{"engine": "copilot", "role": "main", "configured_model": "medium",
				"resolved_model": run.Model, "provider": "copilot", "status": "resolved"}, untimed, "agent", "workflow")
		}
		emit("session.start", map[string]any{"sessionId": sessionID, "sourceEngine": "copilot", "model": run.Model,
			"reasoningEffort": "high"}, 0.1, "agent", "agent")
		emit("user.message", map[string]any{}, 0.1, "agent", "agent")
		emit("experiment.assignment", map[string]any{"assignments": run.Experiments.Assignments}, 0.1, "agent", "experiment")
		calls := run.MCPToolUsage.ToolCalls
		var servers []string
		tools := map[string][]string{}
		for _, call := range calls {
			if call.Tool == "bash" {
				continue
			}
			if _, seen := tools[call.Server]; !seen {
				servers = append(servers, call.Server)
				tools[call.Server] = []string{}
			}
		}
		for _, call := range calls {
			if known, ok := tools[call.Server]; ok && !containsString(known, call.Tool) {
				tools[call.Server] = append(known, call.Tool)
			}
		}
		configured := make([]any, 0, len(servers))
		for _, server := range servers {
			configured = append(configured, map[string]any{"serverName": server, "transport": "stdio", "required": true, "tools": tools[server]})
		}
		emit("mcp.configuration", map[string]any{"servers": configured}, 0.1, "agent", "mcp")
		workflowSkill := strings.TrimSuffix(run.WorkflowPath[strings.LastIndex(run.WorkflowPath, "/")+1:], ".md")
		inventory := make([]any, 0, 2)
		for _, name := range []string{workflowSkill, "test-validation"} {
			inventory = append(inventory, map[string]any{"name": name, "source": "repository", "scope": "project"})
		}
		emit("skill.inventory", map[string]any{"skills": inventory}, untimed, "agent", "skills")
		if routed {
			taskComplexity := "medium"
			if complexity > 1.5 {
				taskComplexity = "high"
			}
			emit("firewall.model_routing", map[string]any{"stage": "selection", "selectedModel": run.Model, "selectedEffort": "high",
				"eligibleChoices": 3, "catalogueOverlap": 3, "mode": "balanced",
				"labels": map[string]any{"task_type": "coding", "scope": "repository", "task_complexity": taskComplexity},
			}, 0.11, "agent", "firewall")
		}
		totals := run.Tokens
		detectionShare := 0.12
		if interrupted {
			detectionShare = 0
		}
		detection, agent := map[string]any{}, map[string]any{}
		agentTotals := map[string]float64{}
		for _, field := range usageFields {
			total := totals.field(field.total)
			detection[field.event] = math.Floor(total * detectionShare)
			agentTotals[field.event] = total - math.Floor(total*detectionShare)
			agent[field.event] = agentTotals[field.event]
		}
		detectionAic := round(totals.AIC * detectionShare * 10_000)
		agentAic := round(totals.AIC*10_000) - detectionAic
		// Prompt tokens concentrate in the first request; cached context grows over later turns.
		promptWeights := make([]float64, turns)
		cacheWeights := make([]float64, turns)
		outputWeights := make([]float64, turns)
		for index := range turns {
			promptWeights[index] = 1
			if index == 0 {
				promptWeights[index] = float64(turns * 20)
			}
			cacheWeights[index] = float64(index)
			outputWeights[index] = sample.lognormal(1, 0.5)
		}
		measured := sample.random() < 0.25
		cumulativeAic := 0.0
		for turn := range turns {
			position := 0.12 + (agentEnd-0.14)*float64(turn+1)/float64(turns)
			requestID := "synthetic-request-" + runID + "-" + formatNumber(float64(turn))
			usage := map[string]any{}
			for _, field := range usageFields {
				weights := outputWeights
				switch field.event {
				case "inputTokens":
					weights = promptWeights
				case "cacheReadInputTokens":
					weights = cacheWeights
				}
				usage[field.event] = split(agentTotals[field.event], turn, weights)
			}
			requestAic := split(agentAic, turn, outputWeights)
			cumulativeAic += requestAic
			emit("assistant.reasoning", map[string]any{}, position-0.005, "agent", "agent")
			emit("assistant.message", map[string]any{}, position, "agent", "agent")
			if routed {
				emit("firewall.model_routing", map[string]any{"stage": "request", "requestId": requestID, "requestedModel": run.Model,
					"selectedModel": run.Model, "selectedEffort": "high", "appliedEffort": "high", "purpose": "main",
					"routed": "as_selected", "outcome": "success"}, position, "agent", "firewall")
			}
			data := map[string]any{"requestId": requestID, "provider": "copilot", "model": run.Model, "purpose": "main",
				"usage": usage, "aic": requestAic / 10_000, "totalAic": cumulativeAic / 10_000}
			emit("firewall.token_usage", data, position, "agent", "firewall")
			if measured {
				emit("usage.report", data, position, "agent", "usage")
			}
		}
		for index, call := range calls {
			position := 0.14 + (agentEnd-0.18)*float64(index)/math.Max(1, float64(len(calls)))
			duration := math.Min(elapsed*0.01, sample.lognormal(600*complexity, 0.8))
			offset := 0.0
			if elapsed != 0 {
				offset = duration / elapsed
			}
			if call.Tool == "bash" {
				tool := map[string]any{"sessionId": sessionID, "toolCallId": call.ID, "toolName": call.Tool}
				emit("tool.execution_start", tool, position, "agent", "agent")
				emit("tool.execution_complete", map[string]any{"sessionId": sessionID, "toolCallId": call.ID, "toolName": call.Tool,
					"success": call.Status == "success", "durationMs": round(duration)}, position+offset, "agent", "agent")
				continue
			}
			status := "error"
			if call.Status == "success" {
				status = "success"
			}
			emit("mcp.tool_call", map[string]any{"serverName": call.Server, "toolName": call.Tool, "toolCallId": call.ID,
				"status": status, "inputSize": call.InputSize, "outputSize": call.OutputSize, "durationMs": round(duration)},
				position+offset, "agent", "mcp")
		}
		for _, skill := range run.Skills {
			for index := 0; float64(index) < skill.Invocations; index++ {
				emit("skill.invoked", map[string]any{"name": skill.Name, "source": skill.Source,
					"success": skill.Failed == 0 || index != 0}, 0.12+0.01*float64(index), "agent", "skills")
			}
		}
		for _, entry := range run.FirewallAnalysis.Requests {
			for _, decision := range []struct {
				blocked bool
				count   float64
			}{{false, entry.Allowed}, {true, entry.Blocked}} {
				for index := 0; float64(index) < decision.count; index++ {
					status, verdict, bytes := 200, "allowed", 0.0
					if decision.blocked {
						status, verdict = 403, "denied"
					} else {
						bytes = round(sample.lognormal(1200, 0.8))
					}
					emit("firewall.http_access", map[string]any{"host": entry.Host, "method": "GET", "status": status,
						"decision": verdict, "bytes": bytes, "durationMs": round(sample.lognormal(80, 0.5))},
						0.13+(agentEnd-0.15)*float64(index+1)/(decision.count+1), "agent", "firewall")
				}
			}
		}
		emit("github_api.rate_limit", map[string]any{"resource": "core", "operation": "metadata", "source": "github",
			"limit": 5000, "used": run.APICalls, "remaining": 5000 - run.APICalls, "status": "observed"},
			agentEnd-0.01, "workflow", "github")
		if failed {
			emit("session.error", map[string]any{"code": run.FailureKind, "model": run.Model}, agentEnd, "agent", "agent")
		}
		agentDuration := round(elapsed * (agentEnd - 0.1))
		if !pending {
			if !interrupted {
				result := "success"
				if failed {
					result = "error"
				}
				emit("session.result", map[string]any{"sessionId": sessionID, "sourceEngine": "copilot", "status": result,
					"numTurns": turns, "durationMs": agentDuration, "usage": agent}, agentEnd, "agent", "agent")
			}
			shutdown, exitCode := "completed", 0
			if cancelled {
				shutdown, exitCode = "cancelled", 130
			} else if failed {
				shutdown, exitCode = "error", 1
			}
			emit("session.shutdown", map[string]any{"shutdownType": shutdown, "currentModel": run.Model}, agentEnd, "agent", "agent")
			emit("execution.result", map[string]any{"outcome": conclusion, "exitCode": exitCode, "durationMs": agentDuration},
				agentEnd, "agent", "execution")
			emit("workflow.job_result", map[string]any{"jobId": "agent", "result": conclusion, "durationMs": agentDuration},
				agentEnd, "agent", "workflow")
		}
		if !interrupted {
			emit("firewall.token_usage", map[string]any{"requestId": "synthetic-detection-" + runID, "provider": "copilot",
				"model": "claude-haiku-5.5", "purpose": "detection", "usage": detection,
				"aic": detectionAic / 10_000, "totalAic": detectionAic / 10_000}, 0.9, "detection", "firewall")
			emit("detection.result", map[string]any{"jobResult": "success", "conclusion": "success", "promptInjection": false,
				"secretLeak": false, "maliciousPatch": false}, 0.92, "detection", "detection")
			emit("workflow.job_result", map[string]any{"jobId": "detection", "result": "success",
				"durationMs": round(elapsed * 0.22)}, 0.92, "detection", "workflow")
			manifest := make([]any, 0, len(run.Graders.Results))
			results := make([]any, 0, len(run.Graders.Results))
			for _, result := range run.Graders.Results {
				manifest = append(manifest, map[string]any{"id": result.ID, "name": result.Name, "unit": result.Unit,
					"direction": result.Direction, "threshold": result.Threshold})
				results = append(results, result)
			}
			emit("grader.manifest", map[string]any{"graders": manifest}, untimed, "conclusion", "graders")
			emit("grader.result", map[string]any{"results": results}, 0.93, "conclusion", "graders")
			for _, result := range run.Evals {
				emit("eval.result", map[string]any{"id": result.ID, "answer": result.Answer, "runId": result.RunID,
					"timestamp": result.Timestamp, "experimentId": result.ExperimentID, "variant": result.Variant},
					0.93, "conclusion", "evals")
			}
			for _, output := range run.SafeOutputs {
				emit("safe_output.request", map[string]any{"type": output.Type, "repo": output.Repo}, 0.95, "safe_outputs", "safe-outputs")
				emit("safe_output.result", map[string]any{"type": output.Type, "repo": output.Repo, "number": output.Number,
					"url": output.URL}, 1, "safe_outputs", "safe-outputs")
			}
			emit("workflow.job_result", map[string]any{"jobId": "safe_outputs", "result": "success",
				"durationMs": round(elapsed * 0.08)}, 1, "safe_outputs", "workflow")
		}
	}
	if !pending {
		var order []string
		counts := map[string]int{}
		untimedEvents := 0
		for _, event := range events {
			key := event.Provenance.Phase + ":" + event.Provenance.Component
			if _, seen := counts[key]; !seen {
				order = append(order, key)
			}
			counts[key]++
			if event.Timestamp == "" {
				untimedEvents++
			}
		}
		sources := make([]any, 0, len(order))
		for _, key := range order {
			phase, component, _ := strings.Cut(key, ":")
			sources = append(sources, map[string]any{"phase": phase, "component": component, "events": counts[key]})
		}
		emit("session.collection", map[string]any{"sources": sources, "warnings": 0, "untimedEvents": untimedEvents},
			1, "conclusion", "collector")
	}
	// Untimed metadata keeps source order; timed observations use the recorded clock.
	sort.SliceStable(events, func(left, right int) bool { return events[left].at < events[right].at })
	document := make([]byte, 0, 512*len(events))
	for index, event := range events {
		if index > 0 {
			document = append(document, '\n')
		}
		document = appendEvent(document, event)
	}
	return string(document)
}

func containsString(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func marshal(value any) []byte {
	var buffer strings.Builder
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		panic(err)
	}
	return []byte(strings.TrimSuffix(buffer.String(), "\n"))
}
