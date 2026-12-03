package valueprocedure

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Report is the gh-aw-value `gh aw value` schema-1 report subset that maps onto
// a CAO Operational Value evidence packet. Imported reports and natively
// collected procedures share this shape so both produce identical packets.
type Report struct {
	SchemaVersion     json.Number `json:"schema_version"`
	AcceptancePolicy  string      `json:"acceptance_policy"`
	MeasurementStatus string      `json:"measurement_status"`
	Reason            string      `json:"reason"`
	Measurement       struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Unit       string `json:"unit"`
		Repository string `json:"repository"`
		Workflow   string `json:"workflow"`
		Direction  string `json:"direction"`
		Digest     string `json:"digest"`
		Evaluator  string `json:"evaluator"`
	} `json:"measurement"`
	Lifecycle struct {
		Coverage string           `json:"coverage"`
		Records  []LifecycleEntry `json:"records"`
	} `json:"lifecycle"`
	Start       string          `json:"start"`
	End         string          `json:"end"`
	ObservedAt  string          `json:"observed_at"`
	Weekly      []WeeklyReading `json:"weekly"`
	Windows     []Window        `json:"windows"`
	Limitations []string        `json:"limitations"`
}

type LifecycleEntry struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	TargetURL string `json:"target_url"`
	Delivery  struct {
		State  string `json:"state"`
		At     string `json:"at"`
		Source string `json:"source"`
	} `json:"delivery"`
	Adoption struct {
		State          string `json:"state"`
		Signal         string `json:"signal"`
		AcceptanceKind string `json:"acceptance_kind"`
	} `json:"adoption"`
}

type WeeklyReading struct {
	At    string       `json:"at"`
	SHA   string       `json:"sha"`
	Value *json.Number `json:"value"`
}

type Window struct {
	PR       json.Number `json:"pr"`
	MergedAt string      `json:"merged_at"`
	Status   string      `json:"status"`
	Reason   string      `json:"reason"`
	After    *struct {
		SHA string `json:"sha"`
	} `json:"after"`
	Adoption *struct {
		ID string `json:"id"`
	} `json:"adoption"`
	AttributedValue *json.Number `json:"attributed_value"`
}

// Fact is one Operational Value evidence fact.
type Fact = map[string]any

const (
	MaxReportBytes = 8 << 20
	maxFacts       = 20000
)

var (
	ErrMeasureUnavailable = errors.New("native outcome measure unavailable")
	reportDigest          = regexp.MustCompile(`^sha256:([a-f0-9]{64})$`)
	reportSHA             = regexp.MustCompile(`^[a-f0-9]{40}(?:[a-f0-9]{24})?$`)
)

// DecodeReport strictly reads one schema-1 report.
func DecodeReport(content []byte) (Report, error) {
	var report Report
	decoder := json.NewDecoder(strings.NewReader(string(content)))
	decoder.UseNumber()
	if len(content) > MaxReportBytes || decoder.Decode(&report) != nil || report.SchemaVersion != "1" {
		return Report{}, errors.New("report must be one gh aw value schema-1 JSON report (maximum 8 MiB)")
	}
	return report, nil
}

// EvidenceID is the stable packet identity for one reviewed measure, so later
// readings of the same frozen measure extend one series.
func EvidenceID(repository, workflow, metric, digest string) string {
	return "operational-value-evidence:" + encodeID(strings.ToLower(repository)+":"+workflow+":"+metric+":"+digest)
}

func encodeID(value string) string {
	var encoded strings.Builder
	for _, char := range []byte(value) {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || strings.ContainsRune("-_.!~*'()", rune(char)) {
			encoded.WriteByte(char)
		} else {
			fmt.Fprintf(&encoded, "%%%02X", char)
		}
	}
	return encoded.String()
}

// Envelope maps one report onto a publishable schema-v2
// operational_value_evidence envelope for the exact workflow. The caller must
// already hold review authority for the measure; unavailable evidence is
// omitted or labelled instead of becoming zero.
func Envelope(report Report, repository, workflow string) (map[string]any, error) {
	measurement := report.Measurement
	if !strings.EqualFold(measurement.Repository, repository) || measurement.Workflow != workflow {
		return nil, errors.New("native report measurement does not match OWNER/REPO and WORKFLOW")
	}
	if report.MeasurementStatus != "configured" || strings.TrimSpace(measurement.ID) == "" {
		return nil, fmt.Errorf("%w (%s); no Value evidence produced, so the workflow outcome stays unavailable rather than zero",
			ErrMeasureUnavailable, defaultString(report.Reason, "measurement_not_configured"))
	}
	digest := reportDigest.FindStringSubmatch(measurement.Digest)
	direction := map[string]string{"higher_is_better": "increase", "lower_is_better": "decrease"}[measurement.Direction]
	if digest == nil || direction == "" || strings.TrimSpace(measurement.Name) == "" || strings.TrimSpace(measurement.Unit) == "" {
		return nil, errors.New("native report measure requires name, unit, direction, and a sha256 digest")
	}
	start, startErr := parseInstant(report.Start)
	end, endErr := parseInstant(report.End)
	observed, observedErr := parseInstant(report.ObservedAt)
	if startErr != nil || endErr != nil || observedErr != nil || !start.Before(end) || end.After(observed) {
		return nil, errors.New("native report requires start < end <= observed_at RFC 3339 instants")
	}
	inWindow := func(at time.Time) bool { return !at.Before(start) && !at.After(end) }
	sign := 1.0
	if direction == "decrease" {
		sign = -1
	}
	formula := defaultString(measurement.Evaluator, measurement.ID)
	acceptance := "Publisher attests human review of the frozen native measure"
	if report.AcceptancePolicy != "" {
		acceptance += "; adoption policy " + report.AcceptancePolicy
	}
	outputCoverage := defaultString(report.Lifecycle.Coverage, "unknown")

	var facts []Fact
	limitations := map[string]int{}
	outputs := map[string]time.Time{}
	for _, record := range report.Lifecycle.Records {
		at, err := parseInstant(record.Delivery.At)
		if record.Delivery.State != "delivered" || err != nil || !inWindow(at) || !strings.HasPrefix(record.TargetURL, "https://") || record.ID == "" || record.Type == "" {
			limitations["Delivered outputs outside the report window or without an HTTPS target are omitted"]++
			continue
		}
		if _, duplicate := outputs[record.ID]; duplicate {
			return nil, errors.New("native report repeats a lifecycle record identity")
		}
		outputs[record.ID] = at
		origin := "corroborated"
		if record.Delivery.Source == "safe-output-manifest" {
			origin = "receipt-verified"
		}
		facts = append(facts, Fact{
			"fact-kind": "output", "fact-id": record.ID, "label": record.Type,
			"title": record.Type + " " + record.TargetURL, "url": record.TargetURL,
			"at": formatInstant(at), "state": "unknown", "origin": origin,
			"status": AdoptionTier(record.Adoption.State, record.Adoption.AcceptanceKind),
			"detail": defaultString(record.Adoption.Signal, "adoption signal unavailable"),
		})
	}

	snapshots := 0
	for _, week := range report.Weekly {
		at, err := parseInstant(week.At)
		value, valueOK := finiteNumber(week.Value)
		if err != nil || !inWindow(at) || !valueOK || !reportSHA.MatchString(week.SHA) {
			limitations["Weekly readings outside the window, without an immutable commit, or unavailable are omitted"]++
			continue
		}
		snapshots++
		facts = append(facts, Fact{
			"fact-kind": "snapshot", "fact-id": "weekly-" + formatInstant(at), "at": formatInstant(at),
			"ref": week.SHA, "value": value, "items-available": false,
		})
	}

	for _, window := range report.Windows {
		attributed, attributedOK := finiteNumber(window.AttributedValue)
		merged, err := parseInstant(window.MergedAt)
		if window.Status != "attributed" || !attributedOK || err != nil || !inWindow(merged) || window.After == nil || !reportSHA.MatchString(window.After.SHA) {
			limitations["Measured pull request windows without credit ("+defaultString(window.Reason, "unavailable")+")"]++
			continue
		}
		id := "pr-" + window.PR.String()
		facts = append(facts, Fact{
			"fact-kind": "implementation", "fact-id": id, "label": "#" + window.PR.String(),
			"title": "Attributed pull request #" + window.PR.String(),
			"url":   "https://github.com/" + repository + "/pull/" + window.PR.String(),
			"at":    formatInstant(merged), "accepted-at": formatInstant(merged), "ref": window.After.SHA,
			"value": attributed * sign, "origin": "corroborated",
			"detail": "Native signed change d(a-b) = " + strconv.FormatFloat(attributed, 'f', -1, 64) + " " + measurement.Unit + "; " + defaultString(window.Reason, "attributed"),
		})
		if window.Adoption != nil {
			if outputAt, ok := outputs[window.Adoption.ID]; ok && !merged.Before(outputAt) {
				facts = append(facts, Fact{"fact-kind": "output-implementation", "fact-id": id, "parent-id": window.Adoption.ID, "related-id": id})
			}
		}
	}

	coverage := "partial"
	if outputCoverage == "complete" {
		coverage = "complete"
	}
	facts = append(facts, Fact{"fact-kind": "coverage", "fact-id": "report-window", "at": formatInstant(start), "end-at": formatInstant(end), "coverage-status": coverage})
	for index, text := range report.Limitations {
		if strings.TrimSpace(text) != "" {
			facts = append(facts, Fact{"fact-kind": "limitation", "fact-id": "native-" + strconv.Itoa(index+1), "label": "Native report limitation", "detail": text})
		}
	}
	labels := make([]string, 0, len(limitations))
	for label := range limitations {
		labels = append(labels, label)
	}
	sort.Strings(labels)
	for index, label := range labels {
		facts = append(facts, Fact{"fact-kind": "limitation", "fact-id": "import-" + strconv.Itoa(index+1), "label": label, "detail": strconv.Itoa(limitations[label]) + " omitted; they remain unavailable, not zero"})
	}

	contract := Fact{
		"fact-kind": "contract", "fact-id": "contract", "goal": measurement.Name, "acceptance": acceptance,
		"workflow-name": workflow, "metric-id": measurement.ID, "metric-name": measurement.Name, "metric-unit": measurement.Unit,
		"metric-direction": direction, "metric-version": measurement.Digest, "metric-formula": formula,
		"measurement-basis": "repository-outcome", "cadence-days": 7.0,
		"outputs-available": true, "repository-state-available": snapshots > 0, "checks-available": false,
		"output-unit": "safe outputs", "implementation-unit": "attributed pull requests",
		"output-scope": "gh aw value lifecycle records", "output-coverage": outputCoverage,
	}
	if snapshots > 0 {
		for field, value := range map[string]string{"snapshot-id": measurement.ID, "snapshot-name": measurement.Name, "snapshot-unit": measurement.Unit,
			"snapshot-direction": direction, "snapshot-version": measurement.Digest, "snapshot-formula": formula} {
			contract[field] = value
		}
	}
	facts = append([]Fact{contract}, facts...)
	if len(facts) > maxFacts {
		return nil, fmt.Errorf("native report produces %d facts; the evidence packet limit is %d", len(facts), maxFacts)
	}
	packet := map[string]any{
		"schemaVersion": 1,
		"id":            EvidenceID(repository, workflow, measurement.ID, measurement.Digest),
		"repository":    repository, "workflow": workflow, "sourcePath": ".github/workflows/" + workflow + ".md",
		"observedAt": formatInstant(observed), "windowStart": formatInstant(start), "windowEnd": formatInstant(end),
		"contractDigest": digest[1], "facts": facts,
	}
	return map[string]any{"schema_version": 2, "kind": "operational_value_evidence", "operational_value_evidence": packet}, nil
}

// AdoptionTier keeps gh-aw-value adoption tiers separate rather than pooling acceptance.
func AdoptionTier(state, kind string) string {
	switch {
	case state == "accepted" && kind == "explicit_human":
		return "accepted-human"
	case state == "accepted" && kind == "automation":
		return "accepted-automation"
	case state == "accepted" && kind == "fallback_delivery":
		return "accepted-delivery-fallback"
	case state == "rejected", state == "pending", state == "not_applicable":
		return strings.ReplaceAll(state, "_", "-")
	default:
		return "unknown"
	}
}

func parseInstant(value string) (time.Time, error) {
	instant, err := time.Parse(time.RFC3339Nano, value)
	if err != nil || !strings.HasSuffix(value, "Z") {
		return time.Time{}, errors.New("invalid instant")
	}
	return instant.UTC(), nil
}

func formatInstant(value time.Time) string {
	return value.UTC().Format(time.RFC3339Nano)
}

func finiteNumber(value *json.Number) (float64, bool) {
	if value == nil {
		return 0, false
	}
	number, err := value.Float64()
	return number, err == nil && !math.IsInf(number, 0) && !math.IsNaN(number)
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
