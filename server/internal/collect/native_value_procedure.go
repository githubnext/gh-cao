package collect

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/githubnext/gh-cao/internal/valueprocedure"

	"github.com/githubnext/gh-cao/server/internal/model"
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
	evaluator, err := valueprocedure.New(def)
	if err != nil {
		return err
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
	weekly, complete, err := valueprocedure.Backfill(ctx, source, source, evaluator, tip, start, end, readings, valueMeasureBudget)
	if err != nil {
		return err
	}
	report := valueprocedure.MeasuredReport(def, digest, entry.Repository, entry.Workflow, start, end, observed, weekly, complete)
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
	_, err = p.Data.Acquisition().PublishValue(ctx, *p.nativeValueScope, previous, decoded.Packet, nil, time.Now().UTC())
	return err
}
