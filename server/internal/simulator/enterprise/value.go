package enterprise

import (
	"encoding/json"
	"fmt"
	"math"
)

type orderedFact [][2]any

// MarshalJSON keeps fact keys in authoring order so contract digests are stable.
func (fact orderedFact) MarshalJSON() ([]byte, error) {
	buffer := []byte{'{'}
	for index, entry := range fact {
		if index > 0 {
			buffer = append(buffer, ',')
		}
		key, err := json.Marshal(entry[0])
		if err != nil {
			return nil, err
		}
		buffer = append(buffer, key...)
		buffer = append(buffer, ':')
		buffer = append(buffer, marshal(entry[1])...)
	}
	return append(buffer, '}'), nil
}

// valueSample returns the workflow's operational value evidence records.
// Callers derive production evidence and collection identifiers.
func valueSample(repository string, definition workflow, now float64, profile profile) []map[string]any {
	sample := distributionFor(repository + ":" + definition.ID + ":value")
	instant := func(days float64) string { return isoTime(now - days*dayMs) }
	const cadenceDays = 7
	today := int(math.Floor(now / dayMs))
	cutoffAge := today % cadenceDays
	windowBoundary := func(day int) string { return isoTime(float64(today-day) * dayMs) }
	header := orderedFact{
		{"fact-kind", "contract"}, {"fact-id", "contract"}, {"goal", definition.Goal},
		{"acceptance", "Synthetic change accepted with independent behavior checks."},
		{"workflow-name", definition.Name}, {"metric-id", "accepted-repairs"}, {"metric-name", definition.Metric},
		{"metric-unit", "repairs"}, {"metric-direction", "increase"}, {"metric-version", "v1"},
		{"metric-formula", "Count accepted, independently verified synthetic repairs once."},
		{"measurement-basis", "workflow-contribution"}, {"result-label", "accepted repairs"},
		{"snapshot-id", "backlog"}, {"snapshot-name", "Actionable backlog"}, {"snapshot-unit", "items"},
		{"snapshot-direction", "decrease"}, {"snapshot-version", "v1"}, {"snapshot-formula", "Count unresolved synthetic findings."},
		{"outputs-available", true}, {"repository-state-available", true}, {"checks-available", true},
		{"cadence-days", 1}, {"maturation-days", 0}, {"output-unit", "proposals"}, {"implementation-unit", "merged changes"},
		{"output-scope", "Synthetic enterprise maintenance"}, {"output-coverage", "complete"},
	}
	facts := []any{header,
		map[string]any{"fact-kind": "coverage", "fact-id": "coverage", "at": instant(14), "end-at": instant(0), "coverage-status": "complete"},
		map[string]any{"fact-kind": "intent-source", "fact-id": "intent", "label": "Synthetic workflow intent",
			"url": fmt.Sprintf("https://contoso.invalid/%s/blob/%s/%s.md", repository, revision, definition.ID)},
		map[string]any{"fact-kind": "quality-check", "fact-id": "behavior", "label": "Behavior preserved", "status": "verified",
			"detail": "Synthetic checks passed at each accepted change."},
	}
	backlog := float64(sample.poisson(18 * profile.complexity))
	type snapshot struct {
		day   int
		value float64
	}
	var snapshots []snapshot
	acceptedRepairs := map[int]float64{}
	for day := 13; day >= 0; day-- {
		proposals := 0
		if sample.random() < profile.outputRate {
			proposals = sample.poisson(profile.activity * (1 + profile.batchSize))
		}
		for proposal := range proposals {
			output := fmt.Sprintf("proposal-%d-%d", day, proposal)
			implementation := fmt.Sprintf("repair-%d-%d", day, proposal)
			acceptanceDelay := sample.lognormal(profile.resolutionDays, 0.8)
			accepted := acceptanceDelay < float64(day) && sample.random() < profile.acceptanceRate
			units := float64(1 + sample.poisson(1.5))
			state := "open"
			if accepted {
				state = "closed"
			}
			facts = append(facts, map[string]any{"fact-kind": "output", "fact-id": output, "label": "Maintenance proposal",
				"title": definition.Metric + ": " + output, "at": instant(float64(day)), "state": state, "origin": "corroborated",
				"url": fmt.Sprintf("https://contoso.invalid/%s/issues/%s-%d-%d", repository, definition.ID, day, proposal)})
			if !accepted {
				continue
			}
			acceptanceDay := int(math.Floor(float64(day) - acceptanceDelay))
			acceptedRepairs[acceptanceDay] += units
			acceptedAt := instant(float64(day) - acceptanceDelay)
			facts = append(facts,
				map[string]any{"fact-kind": "implementation", "fact-id": implementation, "label": definition.Metric + " accepted",
					"at": acceptedAt, "accepted-at": acceptedAt, "value": units,
					"ref":    digest(fmt.Sprintf("%s:%s:%d:%d", repository, definition.ID, day, proposal)),
					"origin": "corroborated", "url": fmt.Sprintf("https://contoso.invalid/%s/pull/%s-%d-%d", repository, definition.ID, day, proposal)},
				map[string]any{"fact-kind": "output-implementation", "fact-id": implementation, "parent-id": output, "related-id": implementation},
				map[string]any{"fact-kind": "implementation-lineage", "fact-id": output, "parent-id": implementation, "related-id": output, "label": "connected"},
			)
		}
		backlog = math.Max(0, backlog+float64(sample.poisson(profile.activity*1.5))-acceptedRepairs[day])
		facts = append(facts, map[string]any{"fact-kind": "snapshot", "fact-id": fmt.Sprintf("backlog-%d", day), "at": instant(float64(day)),
			"value": backlog, "ref": digest(fmt.Sprintf("%s:%s:backlog-%d", repository, definition.ID, day)), "items-available": true})
		if day%cadenceDays == cutoffAge {
			snapshots = append(snapshots, snapshot{day, backlog})
		}
	}
	sourcePath := ".github/workflows/" + definition.ID + ".md"
	packet := map[string]any{
		"schemaVersion": 1, "repository": repository, "workflow": definition.ID, "sourcePath": sourcePath,
		"observedAt": instant(0), "windowStart": instant(14), "windowEnd": instant(0),
		"contractDigest": digest(string(marshal(header))), "facts": facts,
	}
	deferred := sample.random() < 0.2
	reasonCode, lastAttempt := "captured", 0.0
	state := "available"
	if deferred {
		reasonCode, lastAttempt, state = "api-budget", 1, "deferred"
	}
	collection := map[string]any{
		"schemaVersion": 1, "repository": repository, "workflow": definition.ID, "sourcePath": sourcePath, "observedAt": instant(0),
		"registration": "enabled", "collector": "sample/collect-value.mjs", "state": state, "reasonCode": reasonCode,
		"policyDigest": digest("synthetic-value-policy"), "lastAttemptAt": instant(lastAttempt), "lastAttemptOutcome": "available",
	}
	records := make([]map[string]any, 0, 2+len(snapshots))
	records = append(records,
		map[string]any{"schema_version": 2, "kind": "operational_value_evidence", "operational_value_evidence": packet},
		map[string]any{"schema_version": 2, "kind": "workflow_value_collection", "workflow_value_collection": collection},
	)
	for _, point := range snapshots {
		records = append(records, map[string]any{"schema_version": 2, "kind": "operational_value", "operational_value": map[string]any{
			"repository": repository, "campaign": definition.Campaign, "value_id": definition.ID + ".backlog",
			"timestamp": windowBoundary(point.day), "window_start": windowBoundary(point.day + cadenceDays), "window_end": windowBoundary(point.day),
			"value": point.value, "metric_name": "Actionable backlog", "metric_unit": "items", "metric_direction": "decrease",
			"workflow_slug": definition.ID, "workflow_path": sourcePath, "workflow_name": definition.Name,
			"cadence_days": cadenceDays, "evaluator_digest": digest("synthetic-weekly-backlog-v1"), "maturity_status": "matured",
			"measurement_kind": "snapshot", "coverage_status": "complete", "evaluation_mode": "observed",
		}})
	}
	return records
}
