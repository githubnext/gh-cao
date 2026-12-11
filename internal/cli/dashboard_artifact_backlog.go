package cli

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// dashboardArtifactBacklogLimit bounds agentic runs waiting for artifacts.
const dashboardArtifactBacklogLimit = 5000

const (
	dashboardArtifactLookupPageSize = 100
	dashboardArtifactLookupMaxPages = 20
)

type dashboardAttemptOutcome struct {
	RunID             string `json:"run_id"`
	Attempt           int    `json:"run_attempt"`
	CreatedAt         string `json:"created_at"`
	WorkflowID        string `json:"workflow_id,omitempty"`
	TerminalNoUsage   bool   `json:"terminal_no_usage,omitempty"`
	NeedsAbsenceCheck bool   `json:"needs_absence_check,omitempty"`
	NextRetryAt       string `json:"next_retry_at,omitempty"`
	Failures          int    `json:"failures,omitempty"`
}

func dashboardAttemptKey(id string, attempt int) string {
	return id + ":" + strconv.Itoa(attempt)
}

func dashboardRetryBackoff(failures int) time.Duration {
	if failures <= 0 {
		return 0
	}
	shift := min(failures-1, 6)
	return min(30*time.Minute, 30*time.Second<<shift)
}

func dashboardArtifactBacklogPath(cache, repository string) string {
	return filepath.Join(cache, dashboardCoordinate(repository)+".artifact-backlog.json")
}

func dashboardArtifactStatePath(cache, repository string) string {
	return filepath.Join(cache, dashboardCoordinate(repository)+".artifact-state.json")
}

func readDashboardArtifactBacklog(cache, repository string) ([]map[string]any, error) {
	content, err := os.ReadFile(dashboardArtifactBacklogPath(cache, repository))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	runs := []map[string]any{}
	if err := json.Unmarshal(content, &runs); err != nil {
		return nil, errors.New("dashboard artifact backlog is not a valid run list")
	}
	return runs, nil
}

func writeDashboardJSONFile(dir, tempPattern, target string, value any) (err error) {
	content, err := json.Marshal(value)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, tempPattern)
	if err != nil {
		return err
	}
	name := file.Name()
	defer func() {
		if removeErr := os.Remove(name); !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, removeErr)
		}
	}()
	_, writeErr := file.Write(content)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(name, target)
}

func writeDashboardArtifactBacklog(cache, repository string, runs []map[string]any) error {
	return writeDashboardJSONFile(cache, ".artifact-backlog-", dashboardArtifactBacklogPath(cache, repository), runs)
}

func readDashboardArtifactState(cache, repository string, cutoff time.Time) (map[string]dashboardAttemptOutcome, error) {
	content, err := os.ReadFile(dashboardArtifactStatePath(cache, repository))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]dashboardAttemptOutcome{}, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []dashboardAttemptOutcome
	if err := json.Unmarshal(content, &entries); err != nil {
		return nil, errors.New("dashboard artifact state is not valid JSON")
	}
	result := make(map[string]dashboardAttemptOutcome, len(entries))
	for _, entry := range entries {
		if !dashboardRunID.MatchString(entry.RunID) || entry.Attempt < 1 {
			continue
		}
		if !cutoff.IsZero() && entry.CreatedAt != "" {
			if created, parseErr := time.Parse(time.RFC3339Nano, entry.CreatedAt); parseErr == nil && created.Before(cutoff) {
				continue
			}
		}
		result[dashboardAttemptKey(entry.RunID, entry.Attempt)] = entry
	}
	return result, nil
}

func writeDashboardArtifactState(cache, repository string, state map[string]dashboardAttemptOutcome, cutoff time.Time) error {
	entries := make([]dashboardAttemptOutcome, 0, len(state))
	for _, entry := range state {
		if !dashboardRunID.MatchString(entry.RunID) || entry.Attempt < 1 {
			continue
		}
		if !cutoff.IsZero() && entry.CreatedAt != "" {
			if created, parseErr := time.Parse(time.RFC3339Nano, entry.CreatedAt); parseErr == nil && created.Before(cutoff) {
				continue
			}
		}
		if !entry.TerminalNoUsage && !entry.NeedsAbsenceCheck && entry.NextRetryAt == "" && entry.Failures == 0 {
			continue
		}
		entries = append(entries, entry)
	}
	slices.SortFunc(entries, func(left, right dashboardAttemptOutcome) int {
		a, _ := strconv.ParseInt(left.RunID, 10, 64)
		b, _ := strconv.ParseInt(right.RunID, 10, 64)
		if a != b {
			if a > b {
				return -1
			}
			return 1
		}
		return right.Attempt - left.Attempt
	})
	// GitHub discovery exposes only the latest attempt for a run.
	entries = slices.CompactFunc(entries, func(left, right dashboardAttemptOutcome) bool {
		return left.RunID == right.RunID
	})
	if len(entries) > dashboardRetainedRunBudget {
		entries = entries[:dashboardRetainedRunBudget]
	}
	return writeDashboardJSONFile(cache, ".artifact-state-", dashboardArtifactStatePath(cache, repository), entries)
}

func dashboardAttemptInBackoff(outcome dashboardAttemptOutcome, now time.Time) bool {
	if outcome.NextRetryAt == "" {
		return false
	}
	retryAt, err := time.Parse(time.RFC3339Nano, outcome.NextRetryAt)
	return err == nil && now.Before(retryAt)
}

func dashboardBacklogHasEligibleCompleted(backlog []map[string]any, attempts map[string]dashboardAttemptOutcome, cutoff, now time.Time) bool {
	for _, run := range backlog {
		created, err := time.Parse(time.RFC3339Nano, nativeText(run["createdAt"]))
		if err != nil || created.Before(cutoff) {
			continue
		}
		if !strings.EqualFold(nativeText(run["status"]), "completed") {
			continue
		}
		id := nativeScalar(run["databaseId"])
		attempt, err := strconv.Atoi(nativeScalar(run["attempt"]))
		if err != nil || attempt < 1 {
			continue
		}
		outcome := attempts[dashboardAttemptKey(id, attempt)]
		if outcome.TerminalNoUsage || dashboardAttemptInBackoff(outcome, now) {
			continue
		}
		return true
	}
	return false
}

func dashboardRepositoriesHaveEligibleBacklog(cache string, repositories []string, cutoff, now time.Time) bool {
	for _, repository := range repositories {
		backlog, err := readDashboardArtifactBacklog(cache, repository)
		if err != nil || len(backlog) == 0 {
			continue
		}
		attempts, err := readDashboardArtifactState(cache, repository, cutoff)
		if err != nil {
			continue
		}
		if dashboardBacklogHasEligibleCompleted(backlog, attempts, cutoff, now) {
			return true
		}
	}
	return false
}

func dashboardArtifactMatchesUsageName(name string) bool {
	return name == "usage" || strings.HasSuffix(name, "-usage")
}

// confirmDashboardUsageAbsent checks a complete, quota-budgeted Actions
// artifact listing for a completed run attempt. Because Actions artifact
// listings are run-scoped rather than attempt-scoped, rerun attempts exclude
// artifacts whose creation time provably predates the attempt's start time.
// Incomplete, capped, or malformed listings never produce a terminal decision.
func confirmDashboardUsageAbsent(ctx context.Context, budget *dashboardAcquisition, repository string, run map[string]any, attempt int) (absent bool, quotaLimited bool, err error) {
	id := nativeScalar(run["databaseId"])
	if !dashboardRunID.MatchString(id) || attempt < 1 {
		return false, false, errors.New("invalid run identity for artifact lookup")
	}
	var attemptStarted time.Time
	hasAttemptStart := false
	if attempt > 1 {
		if parsed, parseErr := time.Parse(time.RFC3339Nano, nativeText(run["startedAt"])); parseErr == nil {
			attemptStarted = parsed
			hasAttemptStart = true
		}
	}
	firstTotal := -1
	for page := 1; page <= dashboardArtifactLookupMaxPages; page++ {
		pageCtx := ctx
		var cancel context.CancelFunc
		if !budget.acquireDeadline.IsZero() {
			remaining := time.Until(budget.acquireDeadline)
			if remaining <= 0 {
				return false, true, nil
			}
			pageCtx, cancel = context.WithTimeout(ctx, remaining)
		}
		query := url.Values{
			"per_page": {strconv.Itoa(dashboardArtifactLookupPageSize)},
			"page":     {strconv.Itoa(page)},
		}
		raw, _, execErr := budget.exec(pageCtx, "api", "--hostname", "github.com",
			"repos/"+repository+"/actions/runs/"+id+"/artifacts?"+query.Encode())
		pageTimedOut := !budget.acquireDeadline.IsZero() && ctx.Err() == nil && errors.Is(pageCtx.Err(), context.DeadlineExceeded)
		if cancel != nil {
			cancel()
		}
		if execErr != nil {
			if errors.Is(execErr, errDashboardQuota) || pageTimedOut ||
				(!budget.acquireDeadline.IsZero() && ctx.Err() == nil && errors.Is(execErr, context.DeadlineExceeded)) {
				return false, true, nil
			}
			return false, false, execErr
		}
		var response struct {
			Total     *int `json:"total_count"`
			Artifacts []struct {
				Name      string `json:"name"`
				Expired   bool   `json:"expired"`
				CreatedAt string `json:"created_at"`
			} `json:"artifacts"`
		}
		if json.Unmarshal([]byte(raw), &response) != nil || response.Total == nil || *response.Total < 0 || response.Artifacts == nil {
			return false, false, errors.New("invalid Actions artifact listing")
		}
		if firstTotal < 0 {
			firstTotal = *response.Total
		} else if *response.Total != firstTotal {
			return false, false, errors.New("artifact listing total changed during pagination")
		}
		if *response.Total > dashboardArtifactLookupPageSize*dashboardArtifactLookupMaxPages {
			return false, false, errors.New("artifact listing exceeded bounded confirmation limit")
		}
		expected := min(dashboardArtifactLookupPageSize, max(0, *response.Total-(page-1)*dashboardArtifactLookupPageSize))
		if len(response.Artifacts) != expected {
			return false, false, errors.New("artifact listing page is incomplete")
		}
		for _, artifact := range response.Artifacts {
			if artifact.Expired || !dashboardArtifactMatchesUsageName(artifact.Name) {
				continue
			}
			if attempt > 1 && hasAttemptStart {
				if createdAt, parseErr := time.Parse(time.RFC3339Nano, artifact.CreatedAt); parseErr == nil && createdAt.Before(attemptStarted) {
					continue
				}
			}
			// An unexpired usage artifact could belong to this attempt.
			return false, false, nil
		}
		if len(response.Artifacts) < dashboardArtifactLookupPageSize || page*dashboardArtifactLookupPageSize >= *response.Total {
			return true, false, nil
		}
	}
	return false, false, errors.New("artifact listing exceeded page limit")
}

// dashboardArtifactQueue merges discovered agentic runs into the pending
// backlog, drops runs whose current attempt already has artifacts or that left
// the window, and orders the rest newest first.
func dashboardArtifactQueue(backlog, discovered []map[string]any, enriched map[string]map[string]any, cutoff time.Time) []map[string]any {
	byID := map[string]map[string]any{}
	for _, run := range slices.Concat(backlog, discovered) {
		byID[nativeScalar(run["databaseId"])] = run
	}
	queue := make([]map[string]any, 0, len(byID))
	for id, run := range byID {
		created, err := time.Parse(time.RFC3339, nativeText(run["createdAt"]))
		if err != nil || created.Before(cutoff) {
			continue
		}
		if record := enriched[id]; record != nil && nativeScalar(record["run_attempt"]) == nativeScalar(run["attempt"]) {
			continue
		}
		queue = append(queue, run)
	}
	slices.SortFunc(queue, func(left, right map[string]any) int {
		a, _ := strconv.ParseInt(nativeScalar(left["databaseId"]), 10, 64)
		b, _ := strconv.ParseInt(nativeScalar(right["databaseId"]), 10, 64)
		switch {
		case a > b:
			return -1
		case a < b:
			return 1
		}
		return 0
	})
	if len(queue) > dashboardArtifactBacklogLimit {
		queue = queue[:dashboardArtifactBacklogLimit]
	}
	return queue
}
