package collect

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/githubnext/gh-cao/internal/valueprocedure"

	"github.com/githubnext/gh-cao/server/internal/mining"
	"github.com/githubnext/gh-cao/server/internal/model"
	"github.com/githubnext/gh-cao/server/internal/operationalvalue"
	"github.com/githubnext/gh-cao/server/internal/postgresx"
)

const (
	valueMeasureDirectory = ".github/value-measures/"
	// valueMeasureBudget bounds newly measured commits per run; long histories
	// converge across runs because earlier readings are reused.
	valueMeasureBudget    = 32
	valueMeasureMaxBytes  = 64 << 10
	valueMeasureTimeout   = 8 * time.Minute
	valueMeasureCadenceAt = 12 * time.Hour
)

// valueMeasureRequirements are the only reads the gh-aw-value procedure makes:
// immutable first-parent history plus commit trees and selected blobs.
var valueMeasureRequirements = []remoteValueRequirement{
	{"git", "git", "git.first-parent-history.v1", "value-measure", "immutable"},
	{"git", "git", "git.commit-inventory.v1", "value-measure", "immutable"},
	{"git", "git", "git.blob-measurement.v1", "value-measure", "immutable"},
}

func valueMeasureCollector(collector string) bool {
	return strings.HasPrefix(collector, valueMeasureDirectory)
}

// reviewedValueProcedure admits a reviewed gh-aw-value declaration registered
// for exactly its workflow, an allowlisted repository and the frozen reads.
func reviewedValueProcedure(entry remoteValueEntry) error {
	if entry.Repository != dailyFileDietRepository || entry.APIRequests != 0 ||
		entry.Collector != valueMeasureDirectory+entry.Workflow+".json" {
		return errors.New("unsupported reviewed value-measure registration")
	}
	if _, err := valueMeasureStart(entry.Start); err != nil {
		return err
	}
	if entry.Acquisition == nil || len(entry.Acquisition.Requirements) != len(valueMeasureRequirements) {
		return errors.New("unsupported reviewed value-measure acquisition manifest")
	}
	required := make(map[string]bool, len(valueMeasureRequirements))
	for _, requirement := range valueMeasureRequirements {
		required[remoteValueRequirementKey(requirement)] = true
	}
	for _, requirement := range entry.Acquisition.Requirements {
		key := remoteValueRequirementKey(requirement)
		if !required[key] {
			return errors.New("unreviewed or duplicate value-measure acquisition requirement")
		}
		delete(required, key)
	}
	return nil
}

func valueMeasureStart(text string) (time.Time, error) {
	day, err := time.Parse(time.DateOnly, text)
	if err != nil {
		return time.Time{}, errors.New("reviewed value-measure registration requires a YYYY-MM-DD start")
	}
	return day.Add(valueMeasureCadenceAt), nil
}

// valueMeasureEnd is the latest elapsed noon UTC, gh aw value's default cutoff.
func valueMeasureEnd(now time.Time) time.Time {
	end := now.UTC().Truncate(24 * time.Hour).Add(valueMeasureCadenceAt)
	if end.After(now) {
		end = end.Add(-24 * time.Hour)
	}
	return end
}

// readValueMeasure reads the reviewed declaration from the control checkout
// without following symlinks, so the committed bytes are the attested measure.
func readValueMeasure(ctx context.Context, root, collector string) ([]byte, error) {
	if root == "" || !valueMeasureCollector(collector) {
		return nil, errors.New("reviewed value-measure declaration is unavailable")
	}
	current := root
	for _, part := range strings.Split(collector, "/") {
		if part == "" || part == "." || part == ".." {
			return nil, errors.New("value-measure declaration path is not confined")
		}
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return nil, errors.New("reviewed value-measure declaration must exist without symlinks")
		}
	}
	return readLocalValueFile(ctx, current, valueMeasureMaxBytes)
}

// previousValueReadings restores the weekly readings already accepted for this
// exact measure so unchanged cutoffs are not measured again.
func previousValueReadings(previous model.Row, id string) ([]valueprocedure.WeeklyReading, error) {
	if previous == nil {
		return nil, nil
	}
	if previous["id"] != id {
		return nil, errors.New("reviewed value measure changed; the accepted series is retained and a new measure needs its own workflow registration")
	}
	facts, _ := previous["facts"].([]any)
	readings := make([]valueprocedure.WeeklyReading, 0, len(facts))
	for _, value := range facts {
		fact, _ := value.(map[string]any)
		if fact == nil || fact["fact-kind"] != "snapshot" {
			continue
		}
		at, _ := fact["at"].(string)
		sha, _ := fact["ref"].(string)
		var number json.Number
		switch v := fact["value"].(type) {
		case float64:
			number = json.Number(strconv.FormatFloat(v, 'f', -1, 64))
		case json.Number:
			number = v
		default:
			continue
		}
		readings = append(readings, valueprocedure.WeeklyReading{At: at, SHA: sha, Value: &number})
	}
	return readings, nil
}

func (p NativeValueService) collectValueProcedure(
	ctx context.Context, repository string, installation int64, entry remoteValueEntry, policyDigest [sha256.Size]byte,
) (resultErr error) {
	ctx, cancel := context.WithTimeout(ctx, valueMeasureTimeout)
	defer cancel()
	if err := reviewedValueProcedure(entry); err != nil {
		return err
	}
	if p.nativeValueScope == nil {
		return errors.New("value-measure collection requires a hosted enrollment scope")
	}
	if err := p.remoteValueRegistrationCurrent(ctx, repository, installation, entry, policyDigest); err != nil {
		return err
	}
	previous, _, err := p.Data.Acquisition().ReadValue(ctx, *p.nativeValueScope, entry.Workflow)
	switch {
	case errors.Is(err, postgresx.ErrValueParentMissing):
		return fmt.Errorf("%w: canonical workflow parent has not been projected", ErrRemoteValueDeferred)
	case errors.Is(err, postgresx.ErrValueNotFound):
		previous = nil
	case err != nil:
		return err
	}
	started := time.Now()
	failureReason, outputBytes := "", int64(0)
	defer func() {
		if resultErr != nil && failureReason == "" {
			failureReason = nativeRemoteValueFailure(ctx, resultErr)
		}
		costCtx, stopCost := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer stopCost()
		if costErr := p.Data.AppendValueCollectionCost(costCtx, postgresx.ValueCollectionCost{
			At: started.UTC(), Installation: installation, Repository: repository, Workflow: entry.Workflow,
			Collector: entry.Collector, WallMS: time.Since(started).Milliseconds(), OutputBytes: outputBytes,
			Succeeded: resultErr == nil, FailureReason: failureReason,
		}); costErr != nil {
			resultErr = errors.Join(resultErr, costErr)
		}
		state, reason := "available", "captured"
		if resultErr != nil {
			state, reason = "failed", failureReason
		} else if outputBytes == 0 {
			reason = "not-due"
		}
		if healthErr := p.RecordNativeValueAttempt(costCtx, repository, entry.Workflow, started, state, reason); healthErr != nil {
			resultErr = errors.Join(resultErr, healthErr)
		}
	}()

	declaration, err := readValueMeasure(ctx, p.CatalogRoot, entry.Collector)
	if err != nil {
		return err
	}
	def, digest, err := valueprocedure.ParseDefinition(declaration)
	if err != nil {
		return err
	}
	evaluator, evaluatorErr := valueprocedure.New(def)
	if evaluatorErr != nil && !errors.Is(evaluatorErr, valueprocedure.ErrExternalScan) {
		return evaluatorErr
	}
	if errors.Is(evaluatorErr, valueprocedure.ErrExternalScan) {
		evaluator = nil
	}
	readings, err := previousValueReadings(previous, valueprocedure.EvidenceID(entry.Repository, entry.Workflow, def.ID, digest))
	if err != nil {
		return err
	}
	start, _ := valueMeasureStart(entry.Start)
	observed := time.Now().UTC().Truncate(time.Millisecond)
	end := valueMeasureEnd(observed)
	if !start.Before(end) {
		return nil
	}
	outputRows, err := p.Data.ReadValueProcedureOutputs(ctx, entry.Repository, entry.Workflow, start)
	if err != nil {
		return err
	}
	lifecycle, err := valueProcedureLifecycleRecords(outputRows)
	if err != nil {
		return err
	}
	var weekly []valueprocedure.WeeklyReading
	windows := []valueprocedure.Window{}
	complete := true
	limitations := []string{}
	if evaluator == nil {
		limitations = append(limitations,
			"Native evaluator requires an external scanner; outcome measurements remain unavailable, not zero")
	} else {
		workspace, err := valueProcedureGitWorkspace(p.CatalogRoot)
		if err != nil {
			return err
		}
		defer func() { _ = os.RemoveAll(workspace) }()
		source, err := newValueProcedureGit(ctx, workspace, entry.Repository)
		if err != nil {
			return err
		}
		tip, err := source.Tip(ctx)
		if err != nil {
			return err
		}
		if err := source.LoadHistory(ctx, tip, start); err != nil {
			return err
		}
		weekly, complete, err = valueprocedure.Backfill(ctx, source, source, evaluator, tip, start, end, readings, valueMeasureBudget)
		if err != nil {
			return err
		}
		windows, limitations, err = valueProcedureWindows(ctx, source, evaluator, lifecycle, entry.Repository, start, end, observed)
		if err != nil {
			return err
		}
	}
	report := valueprocedure.MeasuredReport(def, digest, entry.Repository, entry.Workflow, start, end, observed, weekly, complete)
	report.AcceptancePolicy = "explicit-decision-v1"
	report.Lifecycle.Coverage = "retained_subset"
	report.Lifecycle.Records = lifecycle
	report.Windows = windows
	report.Limitations = append(report.Limitations, limitations...)
	campaign, campaignID, err := p.Data.ReadValueProcedureCampaign(ctx, entry.Repository, entry.Workflow)
	if err != nil {
		return err
	}
	valueID := entry.Workflow + "." + def.ID
	priorMeasurements, err := p.Data.ReadValueProcedureMeasurements(
		ctx, entry.Repository, entry.Workflow, valueID, strings.TrimPrefix(digest, "sha256:"))
	if err != nil {
		return err
	}
	measurements, err := valueProcedureMeasurements(def, digest, entry.Repository, entry.Workflow,
		campaign, campaignID, start, end, weekly, evaluator, priorMeasurements)
	if err != nil {
		return err
	}
	envelope, err := valueprocedure.Envelope(report, entry.Repository, entry.Workflow)
	if err != nil {
		return err
	}
	output, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("encode value-measure evidence: %w", err)
	}
	outputBytes = int64(len(output))
	if outputBytes > 8<<20 {
		return errors.New("value-measure output exceeds its evidence byte budget")
	}
	var decoded struct {
		Packet model.Row `json:"operational_value_evidence"`
	}
	if err := json.Unmarshal(output, &decoded); err != nil {
		return err
	}
	if err := p.remoteValueRegistrationCurrent(ctx, repository, installation, entry, policyDigest); err != nil {
		return err
	}
	_, err = p.Data.Acquisition().PublishValueWithMeasurements(
		ctx, *p.nativeValueScope, previous, decoded.Packet, nil, measurements, time.Now().UTC())
	return err
}

func valueProcedureMeasurements(
	def valueprocedure.Definition,
	digest, repository, workflow string,
	campaign, campaignID string,
	start, end time.Time,
	weekly []valueprocedure.WeeklyReading,
	evaluator valueprocedure.Evaluator,
	previous []model.Row,
) ([]model.Row, error) {
	if !start.Before(end) || repository == "" || workflow == "" || def.ID == "" ||
		!strings.HasPrefix(digest, "sha256:") || len(strings.TrimPrefix(digest, "sha256:")) != 64 {
		return nil, errors.New("invalid frozen value-measure identity or period")
	}
	if (campaign == "") != (campaignID == "") {
		return nil, errors.New("workflow campaign metadata is incomplete")
	}
	var direction string
	switch def.Direction {
	case "higher_is_better":
		direction = "increase"
	case "lower_is_better":
		direction = "decrease"
	default:
		return nil, errors.New("reviewed value measure has an unsupported direction")
	}
	cutoffs := []time.Time{end}
	if evaluator != nil {
		cutoffs = evaluator.Cutoffs(start, end)
	}
	if len(cutoffs) == 0 || len(cutoffs) > 20000 {
		return nil, errors.New("value measure produced no bounded snapshot cutoffs")
	}
	readings := make(map[string]valueprocedure.WeeklyReading, len(weekly))
	for _, reading := range weekly {
		at, err := time.Parse(time.RFC3339Nano, reading.At)
		if err != nil || reading.SHA == "" {
			return nil, errors.New("value measure contains an invalid snapshot cutoff")
		}
		key := at.UTC().Format(time.RFC3339Nano)
		if _, exists := readings[key]; exists {
			return nil, errors.New("value measure contains duplicate snapshot cutoffs")
		}
		readings[key] = reading
	}
	evaluatorDigest := strings.TrimPrefix(digest, "sha256:")
	content := make([]byte, 0, len(cutoffs)*512)
	reusedRows := make([]model.Row, 0)
	cutoffKeys := make(map[string]bool, len(cutoffs))
	for _, cutoff := range cutoffs {
		cutoff = cutoff.UTC()
		if cutoff.Before(start) || cutoff.After(end) {
			return nil, errors.New("value measure cutoff is outside its reviewed period")
		}
		key := cutoff.Format(time.RFC3339Nano)
		if cutoffKeys[key] {
			return nil, errors.New("value measure produced duplicate snapshot cutoffs")
		}
		cutoffKeys[key] = true
		reading, found := readings[key]
		if !found || reading.Value == nil {
			if prior, ok := reusableValueMeasurement(previous, def, repository, workflow,
				strings.TrimPrefix(digest, "sha256:"), direction, cutoff); ok {
				reused, err := retagValueMeasurement(prior, repository, campaign, campaignID)
				if err != nil {
					return nil, err
				}
				reusedRows = append(reusedRows, reused)
				continue
			}
		}
		value := any(nil)
		coverage, maturity, missingReason := "missing", "unavailable", "snapshot-not-retained"
		reference := ""
		if found {
			reference = reading.SHA
			if reading.Value != nil {
				value = *reading.Value
				coverage, maturity = "complete", "matured"
				missingReason = ""
			} else {
				missingReason = "native-measure-unavailable-at-cutoff"
			}
		}
		evidence, err := json.Marshal(struct {
			Contract string `json:"contract"`
			Cutoff   string `json:"cutoff"`
			Ref      string `json:"ref"`
			Value    any    `json:"value"`
		}{digest, key, reference, value})
		if err != nil {
			return nil, err
		}
		evidenceDigest := fmt.Sprintf("%x", sha256.Sum256(evidence))
		record := map[string]any{
			"timestamp": cutoff.Format(time.RFC3339Nano), "repository": repository,
			"value_id": workflow + "." + def.ID, "value": value,
			"metric_role": "primary", "metric_name": def.Name, "metric_unit": def.Unit,
			"metric_direction": direction, "maturity_status": maturity,
			"workflow_slug": workflow, "workflow_name": workflow,
			"evaluator_digest": evaluatorDigest, "cadence_days": 7,
			"window_start": cutoff.Add(-7 * 24 * time.Hour).Format(time.RFC3339Nano),
			"window_end":   cutoff.Format(time.RFC3339Nano), "measurement_kind": "snapshot",
			"coverage_status": coverage, "evidence_digest": evidenceDigest,
		}
		if campaign != "" {
			record["campaign"] = campaign
			record["campaign_id"] = campaignID
		}
		if missingReason != "" {
			record["missing_reason"] = missingReason
		}
		line, err := json.Marshal(map[string]any{
			"schema_version": 2, "kind": "operational_value", "operational_value": record,
		})
		if err != nil {
			return nil, err
		}
		content = append(content, line...)
		content = append(content, '\n')
	}
	for key := range readings {
		if !cutoffKeys[key] {
			return nil, errors.New("value measure reading is outside its reviewed cutoffs")
		}
	}
	rows, err := operationalvalue.DecodeMeasurements(content)
	if err != nil {
		return nil, err
	}
	rows = append(rows, reusedRows...)
	retainedEnds := make(map[string]bool, len(rows))
	for _, row := range rows {
		if end, ok := valueProcedureTime(row["window-end"]); ok {
			retainedEnds[end.Format(time.RFC3339Nano)] = true
		}
	}
	for _, prior := range previous {
		end, ok := valueProcedureTime(prior["window-end"])
		if !ok || retainedEnds[end.Format(time.RFC3339Nano)] ||
			valueProcedureString(prior["repositoryId"]) != "repository:"+model.EncodeCoordinate(strings.ToLower(repository)) ||
			valueProcedureString(prior["workflow-slug"]) != workflow ||
			valueProcedureString(prior["valueId"]) != workflow+"."+def.ID ||
			valueProcedureString(prior["evaluator-digest"]) != evaluatorDigest ||
			valueProcedureString(prior["operational-value-direction"]) != direction ||
			valueProcedureString(prior["operational-value-unit"]) != def.Unit ||
			valueProcedureString(prior["measurement-kind"]) != "snapshot" {
			continue
		}
		if len(rows) >= 20000 {
			return nil, errors.New("retained value-measure history exceeds its publication budget")
		}
		retained, err := retagValueMeasurement(prior, repository, campaign, campaignID)
		if err != nil {
			return nil, err
		}
		rows = append(rows, retained)
		retainedEnds[end.Format(time.RFC3339Nano)] = true
	}
	return rows, nil
}

func retagValueMeasurement(row model.Row, repository, campaign, campaignID string) (model.Row, error) {
	record := maps.Clone(row)
	if campaign == "" {
		delete(record, "campaign")
		delete(record, "campaignId")
	} else {
		record["campaign"] = campaign
		record["campaignId"] = campaignID
	}
	record["repository"] = repository
	timestamp, ok := valueProcedureTime(record["timestamp"])
	if !ok {
		return nil, errors.New("retained value measure has an invalid timestamp")
	}
	identity := strings.ToLower(campaign) + ":" + strings.ToLower(repository) + ":" +
		strings.ToLower(valueProcedureString(record["valueId"])) + ":" +
		timestamp.UTC().Truncate(time.Millisecond).Format("2006-01-02T15:04:05.000Z")
	record["id"] = "operational-value:" + model.EncodeCoordinate(identity)
	return record, nil
}

func reusableValueMeasurement(
	previous []model.Row,
	def valueprocedure.Definition,
	repository, workflow, evaluatorDigest, direction string,
	cutoff time.Time,
) (model.Row, bool) {
	valueID := workflow + "." + def.ID
	for _, row := range previous {
		end, ok := valueProcedureTime(row["window-end"])
		if !ok || !end.Equal(cutoff) || row["value"] == nil ||
			valueProcedureString(row["repositoryId"]) != "repository:"+model.EncodeCoordinate(strings.ToLower(repository)) ||
			valueProcedureString(row["workflow-slug"]) != workflow ||
			valueProcedureString(row["valueId"]) != valueID ||
			valueProcedureString(row["evaluator-digest"]) != evaluatorDigest ||
			valueProcedureString(row["operational-value-direction"]) != direction ||
			valueProcedureString(row["operational-value-unit"]) != def.Unit ||
			valueProcedureString(row["measurement-kind"]) != "snapshot" ||
			valueProcedureString(row["coverage-status"]) != "complete" ||
			valueProcedureString(row["maturity-status"]) != "matured" {
			continue
		}
		return maps.Clone(row), true
	}
	return nil, false
}

func valueProcedureLifecycleRecords(rows []model.Row) ([]valueprocedure.LifecycleEntry, error) {
	records := make([]valueprocedure.LifecycleEntry, 0, len(rows))
	for _, row := range rows {
		id := valueProcedureString(row["id"])
		outputType := valueProcedureString(row["safeOutputType"])
		deliveryAt, ok := valueProcedureInstant(row["deliveredAt"])
		if id == "" || outputType == "" || !ok {
			return nil, errors.New("canonical output lifecycle is missing its identity, type, or delivery time")
		}
		record := valueprocedure.LifecycleEntry{
			ID: id, Type: outputType, TargetURL: valueProcedureString(row["targetUrl"]),
		}
		record.Delivery = valueprocedure.LifecycleDelivery{
			State: valueProcedureString(row["deliveryState"]), At: deliveryAt,
			Source: valueProcedureString(row["deliverySource"]),
		}
		record.Adoption = valueprocedure.LifecycleAdoption{
			State: valueProcedureString(row["adoptionState"]), Signal: valueProcedureString(row["adoptionSignal"]),
			At:         valueProcedureOptionalInstant(row["adoptionAt"]),
			ObservedAt: valueProcedureOptionalInstant(row["adoptionObservedAt"]),
			Source:     valueProcedureString(row["adoptionSource"]),
		}
		switch {
		case record.Adoption.State == "accepted" && record.Adoption.Source == "delivery-rule" &&
			record.Adoption.Signal == "delivered":
			record.Adoption.AcceptanceKind = "fallback_delivery"
		case record.Adoption.State == "accepted" &&
			(record.Adoption.Source == "github-api" || record.Adoption.Source == "github-webhook") &&
			(record.Adoption.Signal == "merged" || record.Adoption.Signal == "completed"):
			record.Adoption.AcceptanceKind = "explicit_human"
		case record.Adoption.State == "accepted" &&
			(record.Adoption.Source == "github-api" || record.Adoption.Source == "github-webhook") &&
			(record.Adoption.Signal == "merged_by_automation" || record.Adoption.Signal == "completed_by_automation"):
			record.Adoption.AcceptanceKind = "automation"
		case record.Adoption.State == "accepted":
			record.Adoption.AcceptanceKind = "provider_recorded"
		}
		records = append(records, record)
	}
	return records, nil
}

func valueProcedureWindows(
	ctx context.Context,
	source *valueProcedureGit,
	evaluator valueprocedure.Evaluator,
	records []valueprocedure.LifecycleEntry,
	repository string,
	start, end, observed time.Time,
) ([]valueprocedure.Window, []string, error) {
	var windows []valueprocedure.Window
	var limitations []string
	for _, record := range records {
		if record.Type != "create_pull_request" {
			continue
		}
		target, err := mining.ParseTarget(record.TargetURL)
		if err != nil || !target.PullRequest || !strings.EqualFold(target.Repository, repository) {
			limitations = append(limitations, "Pull request output lacks a valid same-repository target; attribution is unavailable")
			continue
		}
		commit, ok := source.PullRequestMerge(target.Number)
		if !ok {
			limitations = append(limitations, fmt.Sprintf(
				"No unique first-parent merge commit was found for pull request #%d; attribution is unavailable", target.Number))
			continue
		}
		if commit.at > observed.Unix() {
			limitations = append(limitations, fmt.Sprintf(
				"First-parent merge commit for pull request #%d is after the evidence capture; attribution is unavailable", target.Number))
			continue
		}
		mergedAt := time.Unix(commit.at, 0).UTC()
		if acceptedAt, accepted := valueProcedureTime(record.Adoption.At); accepted &&
			record.Adoption.AcceptanceKind == "explicit_human" &&
			!acceptedAt.Before(start) && !acceptedAt.After(end) && !acceptedAt.After(observed) {
			mergedAt = acceptedAt
		}
		if mergedAt.Before(start) || mergedAt.After(end) {
			continue
		}
		window := valueprocedure.Window{
			PR: json.Number(strconv.FormatInt(target.Number, 10)), MergedAt: mergedAt.Format(time.RFC3339Nano),
			Status: "measured", Reason: "explicit_human_acceptance_not_verified",
			Before: &valueprocedure.WindowSnapshot{SHA: commit.parent},
			After:  &valueprocedure.WindowSnapshot{SHA: commit.sha},
			Adoption: &struct {
				ID string `json:"id"`
			}{ID: record.ID},
		}
		before, err := evaluator.Measure(ctx, source, commit.parent)
		if err != nil {
			return nil, nil, fmt.Errorf("measure pull request #%d first parent: %w", target.Number, err)
		}
		after, err := evaluator.Measure(ctx, source, commit.sha)
		if err != nil {
			return nil, nil, fmt.Errorf("measure pull request #%d merge: %w", target.Number, err)
		}
		window.Before.Value = valueProcedureJSONNumber(before.Value)
		window.After.Value = valueProcedureJSONNumber(after.Value)
		if before.Value == nil || after.Value == nil {
			window.Status = "unavailable"
			window.Reason = "native_measurement_unavailable"
		} else if record.Adoption.State == "accepted" &&
			record.Adoption.AcceptanceKind == "explicit_human" {
			acceptedAt, acceptedAtOK := valueProcedureTime(record.Adoption.At)
			observedAt, observedAtOK := valueProcedureTime(record.Adoption.ObservedAt)
			deliveryAt, deliveryAtOK := valueProcedureTime(record.Delivery.At)
			directionSign := 1.0
			switch evaluator.Definition().Direction {
			case "higher_is_better":
			case "lower_is_better":
				directionSign = -1
			default:
				return nil, nil, errors.New("reviewed value measure has an unsupported direction")
			}
			if acceptedAtOK && observedAtOK && deliveryAtOK && acceptedAt.Equal(mergedAt) &&
				!acceptedAt.Before(deliveryAt) && !observedAt.After(observed) {
				window.Status = "attributed"
				window.Reason = "linked_output_explicitly_accepted_at_merge"
				change := *after.Value - *before.Value
				attributed := json.Number(strconv.FormatFloat(change*directionSign, 'f', -1, 64))
				window.AttributedValue = &attributed
			} else {
				window.Reason = "accepted_output_lacks_time_aligned_observation"
			}
		}
		windows = append(windows, window)
	}
	return windows, limitations, nil
}

func valueProcedureString(value any) string {
	text, _ := value.(string)
	return text
}

func valueProcedureOptionalInstant(value any) string {
	at, _ := valueProcedureInstant(value)
	return at
}

func valueProcedureInstant(value any) (string, bool) {
	at, ok := valueProcedureTime(value)
	if !ok {
		return "", false
	}
	return at.Format(time.RFC3339Nano), true
}

func valueProcedureTime(value any) (time.Time, bool) {
	switch instant := value.(type) {
	case time.Time:
		return instant.UTC(), !instant.IsZero()
	case string:
		at, err := time.Parse(time.RFC3339Nano, instant)
		return at.UTC(), err == nil && !at.IsZero()
	default:
		return time.Time{}, false
	}
}

func valueProcedureJSONNumber(value *float64) *json.Number {
	if value == nil {
		return nil
	}
	number := json.Number(strconv.FormatFloat(*value, 'f', -1, 64))
	return &number
}
