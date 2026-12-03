package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// Native gh-aw-value import maps one `gh aw value` schema-1 report onto the
// existing Operational Value evidence packet. It never measures, acquires or
// approves a measure: the caller attests review with --reviewed-measure, and
// unavailable evidence is omitted or labelled instead of becoming zero.

const nativeImportMaxFacts = 20000

var (
	nativeImportDigest = regexp.MustCompile(`^sha256:([a-f0-9]{64})$`)
	nativeImportSHA    = regexp.MustCompile(`^[a-f0-9]{40}(?:[a-f0-9]{24})?$`)
)

type nativeImportReport struct {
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
		Coverage string `json:"coverage"`
		Records  []struct {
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
		} `json:"records"`
	} `json:"lifecycle"`
	Start      string `json:"start"`
	End        string `json:"end"`
	ObservedAt string `json:"observed_at"`
	Weekly     []struct {
		At    string       `json:"at"`
		SHA   string       `json:"sha"`
		Value *json.Number `json:"value"`
	} `json:"weekly"`
	Windows []struct {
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
	} `json:"windows"`
	Limitations []string `json:"limitations"`
}

type nativeImportFact = map[string]any

func nativeValueImport(cmd *cobra.Command, args []string) error {
	if len(args) != 2 || len(args[0]) > 200 || !repositoryPattern.MatchString(args[0]) || !slugPattern.MatchString(args[1]) {
		return errors.New("value import requires OWNER/REPO and an exact lowercase workflow slug")
	}
	content, err := nativeValueReadInput(nativeString(cmd, "report"))
	if err != nil {
		return errors.New(strings.ReplaceAll(err.Error(), "--input", "--report"))
	}
	envelope, err := nativeValueImportEnvelope(content, args[0], args[1], nativeBool(cmd, "reviewed-measure"))
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(envelope)
	if err != nil {
		return errors.New("unable to encode imported value evidence")
	}
	encoded = append(encoded, '\n')
	if len(encoded) > nativeValueMaxInput {
		return errors.New("imported value evidence exceeds the 8 MiB publication budget")
	}
	output := nativeString(cmd, "output")
	if output == "" || output == "-" {
		_, err = io.Writer(cmd.OutOrStdout()).Write(encoded)
		return err
	}
	return os.WriteFile(output, encoded, 0o600)
}

// nativeValueImportEnvelope converts one native report into a publishable
// schema-v2 operational_value_evidence envelope for the exact workflow.
func nativeValueImportEnvelope(content []byte, repository, workflow string, reviewed bool) (map[string]any, error) {
	var report nativeImportReport
	decoder := json.NewDecoder(strings.NewReader(string(content)))
	decoder.UseNumber()
	if len(content) > nativeValueMaxInput || decoder.Decode(&report) != nil || report.SchemaVersion != "1" {
		return nil, errors.New("--report must be one gh aw value schema-1 JSON report (maximum 8 MiB)")
	}
	measurement := report.Measurement
	if !strings.EqualFold(measurement.Repository, repository) || measurement.Workflow != workflow {
		return nil, errors.New("native report measurement does not match OWNER/REPO and WORKFLOW")
	}
	if report.MeasurementStatus != "configured" || strings.TrimSpace(measurement.ID) == "" {
		reason := report.Reason
		if reason == "" {
			reason = "measurement_not_configured"
		}
		return nil, fmt.Errorf("native outcome measure unavailable (%s); no Value evidence produced, so the workflow outcome stays unavailable rather than zero", reason)
	}
	if !reviewed {
		return nil, errors.New("--reviewed-measure is required: attest that a human reviewed this exact native measure; generated measure proposals are not approved")
	}
	digest := nativeImportDigest.FindStringSubmatch(measurement.Digest)
	direction := map[string]string{"higher_is_better": "increase", "lower_is_better": "decrease"}[measurement.Direction]
	if digest == nil || direction == "" || strings.TrimSpace(measurement.Name) == "" || strings.TrimSpace(measurement.Unit) == "" {
		return nil, errors.New("native report measure requires name, unit, direction, and a sha256 digest")
	}
	start, startErr := nativeImportInstant(report.Start)
	end, endErr := nativeImportInstant(report.End)
	observed, observedErr := nativeImportInstant(report.ObservedAt)
	if startErr != nil || endErr != nil || observedErr != nil || !start.Before(end) || end.After(observed) {
		return nil, errors.New("native report requires start < end <= observed_at RFC 3339 instants")
	}
	inWindow := func(at time.Time) bool { return !at.Before(start) && !at.After(end) }
	sign := 1.0
	if direction == "decrease" {
		sign = -1
	}
	formula := measurement.Evaluator
	if strings.TrimSpace(formula) == "" {
		formula = measurement.ID
	}
	acceptance := "Publisher attests human review of the frozen native measure"
	if report.AcceptancePolicy != "" {
		acceptance += "; adoption policy " + report.AcceptancePolicy
	}
	outputCoverage := report.Lifecycle.Coverage
	if outputCoverage == "" {
		outputCoverage = "unknown"
	}

	var facts []nativeImportFact
	limitations := map[string]int{}
	outputs := map[string]time.Time{}
	for _, record := range report.Lifecycle.Records {
		at, err := nativeImportInstant(record.Delivery.At)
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
		facts = append(facts, nativeImportFact{
			"fact-kind": "output", "fact-id": record.ID, "label": record.Type,
			"title": record.Type + " " + record.TargetURL, "url": record.TargetURL,
			"at": nativeImportFormat(at), "state": "unknown", "origin": origin,
			"status": nativeImportAdoptionTier(record.Adoption.State, record.Adoption.AcceptanceKind),
			"detail": nativeImportDefault(record.Adoption.Signal, "adoption signal unavailable"),
		})
	}

	snapshots := 0
	for _, week := range report.Weekly {
		at, err := nativeImportInstant(week.At)
		value, valueOK := nativeImportNumber(week.Value)
		if err != nil || !inWindow(at) || !valueOK || !nativeImportSHA.MatchString(week.SHA) {
			limitations["Weekly readings outside the window, without an immutable commit, or unavailable are omitted"]++
			continue
		}
		snapshots++
		facts = append(facts, nativeImportFact{
			"fact-kind": "snapshot", "fact-id": "weekly-" + nativeImportFormat(at), "at": nativeImportFormat(at),
			"ref": week.SHA, "value": value, "items-available": false,
		})
	}

	for _, window := range report.Windows {
		attributed, attributedOK := nativeImportNumber(window.AttributedValue)
		merged, err := nativeImportInstant(window.MergedAt)
		if window.Status != "attributed" || !attributedOK || err != nil || !inWindow(merged) || window.After == nil || !nativeImportSHA.MatchString(window.After.SHA) {
			reason := nativeImportDefault(window.Reason, "unavailable")
			limitations["Measured pull request windows without credit ("+reason+")"]++
			continue
		}
		id := "pr-" + window.PR.String()
		fact := nativeImportFact{
			"fact-kind": "implementation", "fact-id": id, "label": "#" + window.PR.String(),
			"title": "Attributed pull request #" + window.PR.String(),
			"url":   "https://github.com/" + repository + "/pull/" + window.PR.String(),
			"at":    nativeImportFormat(merged), "accepted-at": nativeImportFormat(merged), "ref": window.After.SHA,
			"value": attributed * sign, "origin": "corroborated",
			"detail": "Native signed change d(a-b) = " + strconv.FormatFloat(attributed, 'f', -1, 64) + " " + measurement.Unit + "; " + nativeImportDefault(window.Reason, "attributed"),
		}
		facts = append(facts, fact)
		if window.Adoption != nil {
			if outputAt, ok := outputs[window.Adoption.ID]; ok && !merged.Before(outputAt) {
				facts = append(facts, nativeImportFact{"fact-kind": "output-implementation", "fact-id": id, "parent-id": window.Adoption.ID, "related-id": id})
			}
		}
	}

	coverage := "partial"
	if outputCoverage == "complete" {
		coverage = "complete"
	}
	facts = append(facts, nativeImportFact{"fact-kind": "coverage", "fact-id": "report-window", "at": nativeImportFormat(start), "end-at": nativeImportFormat(end), "coverage-status": coverage})
	for index, text := range report.Limitations {
		if strings.TrimSpace(text) != "" {
			facts = append(facts, nativeImportFact{"fact-kind": "limitation", "fact-id": "native-" + strconv.Itoa(index+1), "label": "Native report limitation", "detail": text})
		}
	}
	labels := make([]string, 0, len(limitations))
	for label := range limitations {
		labels = append(labels, label)
	}
	sort.Strings(labels)
	for index, label := range labels {
		facts = append(facts, nativeImportFact{"fact-kind": "limitation", "fact-id": "import-" + strconv.Itoa(index+1), "label": label, "detail": strconv.Itoa(limitations[label]) + " omitted; they remain unavailable, not zero"})
	}

	contract := nativeImportFact{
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
	facts = append([]nativeImportFact{contract}, facts...)
	if len(facts) > nativeImportMaxFacts {
		return nil, fmt.Errorf("native report produces %d facts; the evidence packet limit is %d", len(facts), nativeImportMaxFacts)
	}
	packet := map[string]any{
		"schemaVersion": 1,
		"id":            "operational-value-evidence:" + ncEncode(strings.ToLower(repository)+":"+workflow+":"+measurement.ID+":"+measurement.Digest),
		"repository":    repository, "workflow": workflow, "sourcePath": ".github/workflows/" + workflow + ".md",
		"observedAt": nativeImportFormat(observed), "windowStart": nativeImportFormat(start), "windowEnd": nativeImportFormat(end),
		"contractDigest": digest[1], "facts": facts,
	}
	return map[string]any{"schema_version": 2, "kind": "operational_value_evidence", "operational_value_evidence": packet}, nil
}

// nativeImportAdoptionTier keeps gh-aw-value adoption tiers separate rather than pooling acceptance.
func nativeImportAdoptionTier(state, kind string) string {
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

func nativeImportInstant(value string) (time.Time, error) {
	instant, err := time.Parse(time.RFC3339Nano, value)
	if err != nil || !strings.HasSuffix(value, "Z") {
		return time.Time{}, errors.New("invalid instant")
	}
	return instant.UTC(), nil
}

func nativeImportFormat(value time.Time) string {
	return value.UTC().Format(time.RFC3339Nano)
}

func nativeImportNumber(value *json.Number) (float64, bool) {
	if value == nil {
		return 0, false
	}
	number, err := value.Float64()
	return number, err == nil && !math.IsInf(number, 0) && !math.IsNaN(number)
}

func nativeImportDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
